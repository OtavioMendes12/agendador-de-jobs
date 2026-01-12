package service

import (
	"errors"
	"testing"
	"time"

	"cron-service/internal/domain"
)

type mockJobRepository struct {
	jobs  map[int64]*domain.Job
	nextID int64
}

func newMockJobRepository() *mockJobRepository {
	return &mockJobRepository{
		jobs:   make(map[int64]*domain.Job),
		nextID: 1,
	}
}

func (m *mockJobRepository) Create(job *domain.Job) error {
	job.ID = m.nextID
	m.nextID++
	job.CreatedAt = time.Now()
	job.UpdatedAt = time.Now()
	m.jobs[job.ID] = job
	return nil
}

func (m *mockJobRepository) GetByID(id int64) (*domain.Job, error) {
	job, ok := m.jobs[id]
	if !ok {
		return nil, errors.New("job not found")
	}
	return job, nil
}

func (m *mockJobRepository) GetAll(enabled *bool, limit, offset int) ([]*domain.Job, error) {
	var jobs []*domain.Job
	for _, job := range m.jobs {
		if enabled == nil || job.Enabled == *enabled {
			jobs = append(jobs, job)
		}
	}
	if offset >= len(jobs) {
		return []*domain.Job{}, nil
	}
	end := offset + limit
	if end > len(jobs) {
		end = len(jobs)
	}
	return jobs[offset:end], nil
}

func (m *mockJobRepository) Update(job *domain.Job) error {
	if _, ok := m.jobs[job.ID]; !ok {
		return errors.New("job not found")
	}
	job.UpdatedAt = time.Now()
	m.jobs[job.ID] = job
	return nil
}

func (m *mockJobRepository) Delete(id int64) error {
	if _, ok := m.jobs[id]; !ok {
		return errors.New("job not found")
	}
	delete(m.jobs, id)
	return nil
}

func (m *mockJobRepository) GetEnabledJobs() ([]*domain.Job, error) {
	var jobs []*domain.Job
	for _, job := range m.jobs {
		if job.Enabled {
			jobs = append(jobs, job)
		}
	}
	return jobs, nil
}

type mockScheduler struct {
	jobs map[int64]*domain.Job
}

func newMockScheduler() *mockScheduler {
	return &mockScheduler{
		jobs: make(map[int64]*domain.Job),
	}
}

func (m *mockScheduler) AddJob(job *domain.Job) error {
	m.jobs[job.ID] = job
	return nil
}

func (m *mockScheduler) RemoveJob(jobID int64) {
	delete(m.jobs, jobID)
}

func (m *mockScheduler) IsRunning() bool {
	return true
}

func TestJobService_Create(t *testing.T) {
	repo := newMockJobRepository()
	sched := newMockScheduler()
	service := NewJobService(repo, sched)

	req := &CreateJobRequest{
		Name:                "Test Job",
		Schedule:            "0 * * * * *",
		Timezone:            "UTC",
		Payload:              HTTPJobPayload{Method: "GET", URL: "https://example.com"},
		Enabled:             true,
		MaxRetries:          3,
		RetryBackoffSeconds: 5,
		TimeoutSeconds:      30,
	}

	job, err := service.Create(req)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if job.ID == 0 {
		t.Error("expected job ID to be set")
	}
	if job.Name != req.Name {
		t.Errorf("expected name %s, got %s", req.Name, job.Name)
	}
	if len(sched.jobs) != 1 {
		t.Errorf("expected 1 job in scheduler, got %d", len(sched.jobs))
	}
}

func TestJobService_GetByID(t *testing.T) {
	repo := newMockJobRepository()
	sched := newMockScheduler()
	service := NewJobService(repo, sched)

	req := &CreateJobRequest{
		Name:     "Test Job",
		Schedule: "0 * * * * *",
		Timezone: "UTC",
		Payload:  HTTPJobPayload{Method: "GET", URL: "https://example.com"},
	}

	created, _ := service.Create(req)
	retrieved, err := service.GetByID(created.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if retrieved.ID != created.ID {
		t.Errorf("expected ID %d, got %d", created.ID, retrieved.ID)
	}

	_, err = service.GetByID(999)
	if err == nil {
		t.Error("expected error for non-existent job")
	}
}

func TestJobService_Update(t *testing.T) {
	repo := newMockJobRepository()
	sched := newMockScheduler()
	service := NewJobService(repo, sched)

	req := &CreateJobRequest{
		Name:     "Test Job",
		Schedule: "0 * * * * *",
		Timezone: "UTC",
		Payload:  HTTPJobPayload{Method: "GET", URL: "https://example.com"},
		Enabled:  true,
	}

	created, _ := service.Create(req)

	newName := "Updated Job"
	updateReq := &UpdateJobRequest{
		Name: &newName,
	}

	updated, err := service.Update(created.ID, updateReq)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if updated.Name != newName {
		t.Errorf("expected name %s, got %s", newName, updated.Name)
	}
}

func TestJobService_Delete(t *testing.T) {
	repo := newMockJobRepository()
	sched := newMockScheduler()
	service := NewJobService(repo, sched)

	req := &CreateJobRequest{
		Name:     "Test Job",
		Schedule: "0 * * * * *",
		Timezone: "UTC",
		Payload:  HTTPJobPayload{Method: "GET", URL: "https://example.com"},
	}

	created, _ := service.Create(req)

	err := service.Delete(created.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(sched.jobs) != 0 {
		t.Errorf("expected 0 jobs in scheduler, got %d", len(sched.jobs))
	}

	_, err = service.GetByID(created.ID)
	if err == nil {
		t.Error("expected error for deleted job")
	}
}
