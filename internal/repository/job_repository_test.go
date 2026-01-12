package repository

import (
	"database/sql"
	"os"
	"testing"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"cron-service/internal/domain"
)

func setupTestDB(t *testing.T) *sql.DB {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("failed to open test database: %v", err)
	}

	if err := Migrate(db, "sqlite"); err != nil {
		t.Fatalf("failed to run migrations: %v", err)
	}

	return db
}

func TestJobRepository_Create(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewJobRepository(db, "sqlite")

	job := &domain.Job{
		Name:                "Test Job",
		Schedule:            "0 * * * * *",
		Timezone:            "UTC",
		Payload:             `{"method":"GET","url":"https://example.com"}`,
		Enabled:             true,
		MaxRetries:          3,
		RetryBackoffSeconds: 5,
		TimeoutSeconds:      30,
	}

	err := repo.Create(job)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if job.ID == 0 {
		t.Error("expected job ID to be set")
	}
	if job.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be set")
	}
}

func TestJobRepository_GetByID(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewJobRepository(db, "sqlite")

	job := &domain.Job{
		Name:     "Test Job",
		Schedule: "0 * * * * *",
		Timezone: "UTC",
		Payload:  `{"method":"GET","url":"https://example.com"}`,
		Enabled:  true,
	}

	err := repo.Create(job)
	if err != nil {
		t.Fatalf("failed to create job: %v", err)
	}

	retrieved, err := repo.GetByID(job.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if retrieved.ID != job.ID {
		t.Errorf("expected ID %d, got %d", job.ID, retrieved.ID)
	}
	if retrieved.Name != job.Name {
		t.Errorf("expected name %s, got %s", job.Name, retrieved.Name)
	}

	_, err = repo.GetByID(999)
	if err == nil {
		t.Error("expected error for non-existent job")
	}
}

func TestJobRepository_Update(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewJobRepository(db, "sqlite")

	job := &domain.Job{
		Name:     "Test Job",
		Schedule: "0 * * * * *",
		Timezone: "UTC",
		Payload:  `{"method":"GET","url":"https://example.com"}`,
		Enabled:  true,
	}

	err := repo.Create(job)
	if err != nil {
		t.Fatalf("failed to create job: %v", err)
	}

	job.Name = "Updated Job"
	job.Enabled = false

	err = repo.Update(job)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	retrieved, err := repo.GetByID(job.ID)
	if err != nil {
		t.Fatalf("failed to retrieve job: %v", err)
	}

	if retrieved.Name != "Updated Job" {
		t.Errorf("expected name Updated Job, got %s", retrieved.Name)
	}
	if retrieved.Enabled {
		t.Error("expected job to be disabled")
	}
}

func TestJobRepository_Delete(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewJobRepository(db, "sqlite")

	job := &domain.Job{
		Name:     "Test Job",
		Schedule: "0 * * * * *",
		Timezone: "UTC",
		Payload:  `{"method":"GET","url":"https://example.com"}`,
		Enabled:  true,
	}

	err := repo.Create(job)
	if err != nil {
		t.Fatalf("failed to create job: %v", err)
	}

	err = repo.Delete(job.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	_, err = repo.GetByID(job.ID)
	if err == nil {
		t.Error("expected error for deleted job")
	}
}

func TestJobRepository_GetEnabledJobs(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewJobRepository(db, "sqlite")

	job1 := &domain.Job{
		Name:     "Enabled Job",
		Schedule: "0 * * * * *",
		Timezone: "UTC",
		Payload:  `{"method":"GET","url":"https://example.com"}`,
		Enabled:  true,
	}

	job2 := &domain.Job{
		Name:     "Disabled Job",
		Schedule: "0 * * * * *",
		Timezone: "UTC",
		Payload:  `{"method":"GET","url":"https://example.com"}`,
		Enabled:  false,
	}

	repo.Create(job1)
	repo.Create(job2)

	enabled, err := repo.GetEnabledJobs()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(enabled) != 1 {
		t.Errorf("expected 1 enabled job, got %d", len(enabled))
	}

	if enabled[0].ID != job1.ID {
		t.Errorf("expected job ID %d, got %d", job1.ID, enabled[0].ID)
	}
}

func TestJobRepository_Integration(t *testing.T) {
	// Teste de integração com arquivo temporário
	tmpfile, err := os.CreateTemp("", "test-*.db")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpfile.Name())
	tmpfile.Close()

	db, err := sql.Open("sqlite3", tmpfile.Name())
	if err != nil {
		t.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	if err := Migrate(db, "sqlite"); err != nil {
		t.Fatalf("failed to run migrations: %v", err)
	}

	repo := NewJobRepository(db, "sqlite")

	// Criar múltiplos jobs
	for i := 0; i < 5; i++ {
		job := &domain.Job{
			Name:     "Test Job",
			Schedule: "0 * * * * *",
			Timezone: "UTC",
			Payload:  `{"method":"GET","url":"https://example.com"}`,
			Enabled:  i%2 == 0,
		}
		if err := repo.Create(job); err != nil {
			t.Fatalf("failed to create job: %v", err)
		}
	}

	// Testar GetAll
	allJobs, err := repo.GetAll(nil, 10, 0)
	if err != nil {
		t.Fatalf("failed to get all jobs: %v", err)
	}
	if len(allJobs) != 5 {
		t.Errorf("expected 5 jobs, got %d", len(allJobs))
	}

	// Testar filtro enabled
	enabled := true
	enabledJobs, err := repo.GetAll(&enabled, 10, 0)
	if err != nil {
		t.Fatalf("failed to get enabled jobs: %v", err)
	}
	if len(enabledJobs) != 3 {
		t.Errorf("expected 3 enabled jobs, got %d", len(enabledJobs))
	}
}
