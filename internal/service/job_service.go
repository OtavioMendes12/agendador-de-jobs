package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/robfig/cron/v3"
	"cron-service/internal/domain"
	"cron-service/internal/logger"
)

type JobService struct {
	jobRepo   domain.JobRepository
	scheduler SchedulerInterface
}

type SchedulerInterface interface {
	AddJob(job *domain.Job) error
	RemoveJob(jobID int64)
	IsRunning() bool
}

func NewJobService(jobRepo domain.JobRepository, scheduler SchedulerInterface) *JobService {
	return &JobService{
		jobRepo:   jobRepo,
		scheduler: scheduler,
	}
}

type CreateJobRequest struct {
	Name                 string            `json:"name" binding:"required"`
	Schedule             string            `json:"schedule" binding:"required"`
	Timezone             string            `json:"timezone" binding:"required"`
	Payload              HTTPJobPayload    `json:"payload" binding:"required"`
	Enabled              bool              `json:"enabled"`
	MaxRetries           int               `json:"max_retries"`
	RetryBackoffSeconds  int               `json:"retry_backoff_seconds"`
	TimeoutSeconds       int               `json:"timeout_seconds"`
}

type UpdateJobRequest struct {
	Name                 *string           `json:"name"`
	Schedule             *string            `json:"schedule"`
	Timezone             *string            `json:"timezone"`
	Payload              *HTTPJobPayload   `json:"payload"`
	Enabled              *bool             `json:"enabled"`
	MaxRetries           *int              `json:"max_retries"`
	RetryBackoffSeconds  *int              `json:"retry_backoff_seconds"`
	TimeoutSeconds       *int              `json:"timeout_seconds"`
}

type HTTPJobPayload struct {
	Method  string            `json:"method" binding:"required"`
	URL     string            `json:"url" binding:"required"`
	Headers map[string]string `json:"headers,omitempty"`
	Body    string            `json:"body,omitempty"`
}

func (s *JobService) Create(req *CreateJobRequest) (*domain.Job, error) {
	parser := cron.NewParser(cron.Second | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor)
	if _, err := parser.Parse(req.Schedule); err != nil {
		return nil, fmt.Errorf("invalid cron expression: %w", err)
	}

	if _, err := time.LoadLocation(req.Timezone); err != nil {
		return nil, fmt.Errorf("invalid timezone: %w", err)
	}

	payloadBytes, err := json.Marshal(req.Payload)
	if err != nil {
		return nil, fmt.Errorf("invalid payload: %w", err)
	}

	maxRetries := req.MaxRetries
	if maxRetries == 0 {
		maxRetries = 3
	}
	retryBackoff := req.RetryBackoffSeconds
	if retryBackoff == 0 {
		retryBackoff = 5
	}
	timeout := req.TimeoutSeconds
	if timeout == 0 {
		timeout = 30
	}

	job := &domain.Job{
		Name:                req.Name,
		Schedule:            req.Schedule,
		Timezone:            req.Timezone,
		Payload:             string(payloadBytes),
		Enabled:             req.Enabled,
		MaxRetries:          maxRetries,
		RetryBackoffSeconds: retryBackoff,
		TimeoutSeconds:      timeout,
	}

	if err := s.jobRepo.Create(job); err != nil {
		return nil, err
	}

	if job.Enabled {
		if err := s.scheduler.AddJob(job); err != nil {
			logger.Error("failed to add job to scheduler", "error", err, "job_id", job.ID)
		}
	}

	return job, nil
}

func (s *JobService) GetByID(id int64) (*domain.Job, error) {
	return s.jobRepo.GetByID(id)
}

func (s *JobService) GetAll(enabled *bool, limit, offset int) ([]*domain.Job, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}
	return s.jobRepo.GetAll(enabled, limit, offset)
}

func (s *JobService) Update(id int64, req *UpdateJobRequest) (*domain.Job, error) {
	job, err := s.jobRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if req.Name != nil {
		job.Name = *req.Name
	}
	if req.Schedule != nil {
		parser := cron.NewParser(cron.Second | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor)
		if _, err := parser.Parse(*req.Schedule); err != nil {
			return nil, fmt.Errorf("invalid cron expression: %w", err)
		}
		job.Schedule = *req.Schedule
	}
	if req.Timezone != nil {
		if _, err := time.LoadLocation(*req.Timezone); err != nil {
			return nil, fmt.Errorf("invalid timezone: %w", err)
		}
		job.Timezone = *req.Timezone
	}
	if req.Payload != nil {
		payloadBytes, err := json.Marshal(req.Payload)
		if err != nil {
			return nil, fmt.Errorf("invalid payload: %w", err)
		}
		job.Payload = string(payloadBytes)
	}
	if req.Enabled != nil {
		job.Enabled = *req.Enabled
	}
	if req.MaxRetries != nil {
		job.MaxRetries = *req.MaxRetries
	}
	if req.RetryBackoffSeconds != nil {
		job.RetryBackoffSeconds = *req.RetryBackoffSeconds
	}
	if req.TimeoutSeconds != nil {
		job.TimeoutSeconds = *req.TimeoutSeconds
	}

	if err := s.jobRepo.Update(job); err != nil {
		return nil, err
	}

	if job.Enabled {
		if err := s.scheduler.AddJob(job); err != nil {
			logger.Error("failed to update job in scheduler", "error", err, "job_id", job.ID)
		}
	} else {
		s.scheduler.RemoveJob(job.ID)
	}

	return job, nil
}

func (s *JobService) Delete(id int64) error {
	_, err := s.jobRepo.GetByID(id)
	if err != nil {
		return errors.New("job not found")
	}

	s.scheduler.RemoveJob(id)
	return s.jobRepo.Delete(id)
}
