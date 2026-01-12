package scheduler

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
	"cron-service/internal/domain"
	"cron-service/internal/logger"
)

type Scheduler struct {
	cron        *cron.Cron
	jobs        map[int64]*scheduledJob
	mu          sync.RWMutex
	execRepo    domain.ExecutionRepository
	runningJobs map[int64]context.CancelFunc
	runningMu   sync.Mutex
	httpClient  *http.Client
}

type scheduledJob struct {
	job      *domain.Job
	entryID  cron.EntryID
	timezone *time.Location
}

func New(execRepo domain.ExecutionRepository) *Scheduler {
	c := cron.New(cron.WithSeconds())
	s := &Scheduler{
		cron:        c,
		jobs:        make(map[int64]*scheduledJob),
		execRepo:    execRepo,
		runningJobs: make(map[int64]context.CancelFunc),
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
	c.Start()
	return s
}

func (s *Scheduler) AddJob(job *domain.Job) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if existing, ok := s.jobs[job.ID]; ok {
		s.cron.Remove(existing.entryID)
		delete(s.jobs, job.ID)
	}

	if !job.Enabled {
		return nil
	}

	loc, err := time.LoadLocation(job.Timezone)
	if err != nil {
		return fmt.Errorf("invalid timezone: %w", err)
	}

	parser := cron.NewParser(cron.Second | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor)
	schedule, err := parser.Parse(job.Schedule)
	if err != nil {
		return fmt.Errorf("invalid cron expression: %w", err)
	}

	wrappedSchedule := &timezoneSchedule{
		schedule: schedule,
		location: loc,
	}

	entryID, err := s.cron.AddJob(wrappedSchedule, &jobRunner{
		scheduler: s,
		job:       job,
	})
	if err != nil {
		return err
	}

	s.jobs[job.ID] = &scheduledJob{
		job:      job,
		entryID:  entryID,
		timezone: loc,
	}

	logger.Info("job scheduled", "job_id", job.ID, "name", job.Name, "schedule", job.Schedule)
	return nil
}

func (s *Scheduler) RemoveJob(jobID int64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if scheduled, ok := s.jobs[jobID]; ok {
		s.cron.Remove(scheduled.entryID)
		delete(s.jobs, jobID)
		logger.Info("job removed from scheduler", "job_id", jobID)
	}
}

func (s *Scheduler) Stop() {
	s.cron.Stop()
	logger.Info("scheduler stopped")
}

func (s *Scheduler) IsRunning() bool {
	return s.cron != nil
}

type timezoneSchedule struct {
	schedule cron.Schedule
	location *time.Location
}

func (ts *timezoneSchedule) Next(t time.Time) time.Time {
	localTime := t.In(ts.location)
	next := ts.schedule.Next(localTime)
	return next.UTC()
}

type jobRunner struct {
	scheduler *Scheduler
	job       *domain.Job
}

func (jr *jobRunner) Run() {
	jr.scheduler.runningMu.Lock()
	if _, running := jr.scheduler.runningJobs[jr.job.ID]; running {
		jr.scheduler.runningMu.Unlock()
		logger.Warn("job already running, skipping", "job_id", jr.job.ID)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(jr.job.TimeoutSeconds)*time.Second)
	jr.scheduler.runningJobs[jr.job.ID] = cancel
	jr.scheduler.runningMu.Unlock()

	defer func() {
		jr.scheduler.runningMu.Lock()
		delete(jr.scheduler.runningJobs, jr.job.ID)
		jr.scheduler.runningMu.Unlock()
		cancel()
	}()

	jr.executeWithRetry(ctx)
}

func (jr *jobRunner) executeWithRetry(ctx context.Context) {
	var lastErr error
	var execution *domain.Execution

	for attempt := 1; attempt <= jr.job.MaxRetries+1; attempt++ {
		execution = &domain.Execution{
			JobID:         jr.job.ID,
			Status:        domain.ExecutionStatusRunning,
			AttemptNumber: attempt,
			StartTime:     time.Now(),
		}

		if err := jr.scheduler.execRepo.Create(execution); err != nil {
			logger.Error("failed to create execution", "error", err, "job_id", jr.job.ID)
			return
		}

		startTime := time.Now()
		err := jr.executeJob(ctx, execution)
		endTime := time.Now()
		duration := endTime.Sub(startTime).Milliseconds()

		execution.EndTime = &endTime
		execution.DurationMs = &duration

		if err != nil {
			execution.Status = domain.ExecutionStatusFailed
			errMsg := err.Error()
			execution.ErrorMessage = &errMsg
			lastErr = err
			logger.Error("job execution failed", "job_id", jr.job.ID, "attempt", attempt, "error", err, "duration_ms", duration)

			if attempt <= jr.job.MaxRetries {
				backoff := time.Duration(jr.job.RetryBackoffSeconds) * time.Second
				logger.Info("retrying job after backoff", "job_id", jr.job.ID, "attempt", attempt, "backoff_seconds", jr.job.RetryBackoffSeconds)
				time.Sleep(backoff)
			}
		} else {
			execution.Status = domain.ExecutionStatusSuccess
			logger.Info("job execution succeeded", "job_id", jr.job.ID, "attempt", attempt, "duration_ms", duration)
			lastErr = nil
			break
		}

		if ctx.Err() == context.DeadlineExceeded {
			execution.Status = domain.ExecutionStatusTimeout
			timeoutMsg := "execution timeout"
			execution.ErrorMessage = &timeoutMsg
			logger.Warn("job execution timeout", "job_id", jr.job.ID, "attempt", attempt)
			break
		}

		if err := jr.scheduler.execRepo.Update(execution); err != nil {
			logger.Error("failed to update execution", "error", err, "execution_id", execution.ID)
		}
	}

	if err := jr.scheduler.execRepo.Update(execution); err != nil {
		logger.Error("failed to update execution", "error", err, "execution_id", execution.ID)
	}
}

func (jr *jobRunner) executeJob(ctx context.Context, execution *domain.Execution) error {
	var payload domain.HTTPJobPayload
	if err := json.Unmarshal([]byte(jr.job.Payload), &payload); err != nil {
		return fmt.Errorf("invalid payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, payload.Method, payload.URL, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	for k, v := range payload.Headers {
		req.Header.Set(k, v)
	}

	if payload.Body != "" {
		req.Body = io.NopCloser(strings.NewReader(payload.Body))
		req.ContentLength = int64(len(payload.Body))
	}

	resp, err := jr.scheduler.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes := make([]byte, 10240)
	n, _ := resp.Body.Read(bodyBytes)
	bodyStr := string(bodyBytes[:n])
	if len(bodyStr) > 0 {
		execution.ResponseBody = &bodyStr
	}

	statusCode := resp.StatusCode
	execution.StatusCode = &statusCode

	if resp.StatusCode >= 400 {
		return fmt.Errorf("HTTP error: %d", resp.StatusCode)
	}

	return nil
}
