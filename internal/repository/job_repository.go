package repository

import (
	"database/sql"
	"errors"
	"time"

	"cron-service/internal/domain"
)

type jobRepository struct {
	db     *sql.DB
	dbType string
}

func NewJobRepository(db *sql.DB, dbType string) domain.JobRepository {
	return &jobRepository{db: db, dbType: dbType}
}

func (r *jobRepository) Create(job *domain.Job) error {
	var id int64
	var err error

	if r.dbType == "postgres" {
		err = r.db.QueryRow(`
			INSERT INTO jobs (name, schedule, timezone, payload, enabled, max_retries, retry_backoff_seconds, timeout_seconds, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
			RETURNING id
		`, job.Name, job.Schedule, job.Timezone, job.Payload, job.Enabled, job.MaxRetries, job.RetryBackoffSeconds, job.TimeoutSeconds, time.Now(), time.Now()).Scan(&id)
	} else {
		result, err := r.db.Exec(`
			INSERT INTO jobs (name, schedule, timezone, payload, enabled, max_retries, retry_backoff_seconds, timeout_seconds, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, job.Name, job.Schedule, job.Timezone, job.Payload, job.Enabled, job.MaxRetries, job.RetryBackoffSeconds, job.TimeoutSeconds, time.Now(), time.Now())
		if err != nil {
			return err
		}
		id, err = result.LastInsertId()
	}

	if err != nil {
		return err
	}

	job.ID = id
	job.CreatedAt = time.Now()
	job.UpdatedAt = time.Now()
	return nil
}

func (r *jobRepository) GetByID(id int64) (*domain.Job, error) {
	job := &domain.Job{}
	var enabled int

	var err error
	if r.dbType == "postgres" {
		err = r.db.QueryRow(`
			SELECT id, name, schedule, timezone, payload, enabled, max_retries, retry_backoff_seconds, timeout_seconds, created_at, updated_at
			FROM jobs WHERE id = $1
		`, id).Scan(&job.ID, &job.Name, &job.Schedule, &job.Timezone, &job.Payload, &enabled, &job.MaxRetries, &job.RetryBackoffSeconds, &job.TimeoutSeconds, &job.CreatedAt, &job.UpdatedAt)
	} else {
		err = r.db.QueryRow(`
			SELECT id, name, schedule, timezone, payload, enabled, max_retries, retry_backoff_seconds, timeout_seconds, created_at, updated_at
			FROM jobs WHERE id = ?
		`, id).Scan(&job.ID, &job.Name, &job.Schedule, &job.Timezone, &job.Payload, &enabled, &job.MaxRetries, &job.RetryBackoffSeconds, &job.TimeoutSeconds, &job.CreatedAt, &job.UpdatedAt)
	}

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("job not found")
		}
		return nil, err
	}

	job.Enabled = enabled == 1 || enabled == true
	return job, nil
}

func (r *jobRepository) GetAll(enabled *bool, limit, offset int) ([]*domain.Job, error) {
	query := `
		SELECT id, name, schedule, timezone, payload, enabled, max_retries, retry_backoff_seconds, timeout_seconds, created_at, updated_at
		FROM jobs
	`
	args := []interface{}{}

	if enabled != nil {
		if r.dbType == "postgres" {
			query += " WHERE enabled = $1"
		} else {
			query += " WHERE enabled = ?"
		}
		enabledVal := 0
		if *enabled {
			enabledVal = 1
		}
		args = append(args, enabledVal)
	}

	if r.dbType == "postgres" {
		if enabled != nil {
			query += " ORDER BY id DESC LIMIT $2 OFFSET $3"
		} else {
			query += " ORDER BY id DESC LIMIT $1 OFFSET $2"
		}
	} else {
		if enabled != nil {
			query += " ORDER BY id DESC LIMIT ? OFFSET ?"
		} else {
			query += " ORDER BY id DESC LIMIT ? OFFSET ?"
		}
	}
	args = append(args, limit, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	jobs := []*domain.Job{}
	for rows.Next() {
		job := &domain.Job{}
		var enabled int
		err := rows.Scan(&job.ID, &job.Name, &job.Schedule, &job.Timezone, &job.Payload, &enabled, &job.MaxRetries, &job.RetryBackoffSeconds, &job.TimeoutSeconds, &job.CreatedAt, &job.UpdatedAt)
		if err != nil {
			return nil, err
		}
		job.Enabled = enabled == 1 || enabled == true
		jobs = append(jobs, job)
	}

	return jobs, nil
}

func (r *jobRepository) Update(job *domain.Job) error {
	job.UpdatedAt = time.Now()
	var enabled int
	if job.Enabled {
		enabled = 1
	}

	var err error
	if r.dbType == "postgres" {
		_, err = r.db.Exec(`
			UPDATE jobs SET name = $1, schedule = $2, timezone = $3, payload = $4, enabled = $5, 
				max_retries = $6, retry_backoff_seconds = $7, timeout_seconds = $8, updated_at = $9
			WHERE id = $10
		`, job.Name, job.Schedule, job.Timezone, job.Payload, enabled, job.MaxRetries, job.RetryBackoffSeconds, job.TimeoutSeconds, job.UpdatedAt, job.ID)
	} else {
		_, err = r.db.Exec(`
			UPDATE jobs SET name = ?, schedule = ?, timezone = ?, payload = ?, enabled = ?, 
				max_retries = ?, retry_backoff_seconds = ?, timeout_seconds = ?, updated_at = ?
			WHERE id = ?
		`, job.Name, job.Schedule, job.Timezone, job.Payload, enabled, job.MaxRetries, job.RetryBackoffSeconds, job.TimeoutSeconds, job.UpdatedAt, job.ID)
	}

	return err
}

func (r *jobRepository) Delete(id int64) error {
	var err error
	if r.dbType == "postgres" {
		_, err = r.db.Exec("DELETE FROM jobs WHERE id = $1", id)
	} else {
		_, err = r.db.Exec("DELETE FROM jobs WHERE id = ?", id)
	}
	return err
}

func (r *jobRepository) GetEnabledJobs() ([]*domain.Job, error) {
	rows, err := r.db.Query(`
		SELECT id, name, schedule, timezone, payload, enabled, max_retries, retry_backoff_seconds, timeout_seconds, created_at, updated_at
		FROM jobs WHERE enabled = 1
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	jobs := []*domain.Job{}
	for rows.Next() {
		job := &domain.Job{}
		var enabled int
		err := rows.Scan(&job.ID, &job.Name, &job.Schedule, &job.Timezone, &job.Payload, &enabled, &job.MaxRetries, &job.RetryBackoffSeconds, &job.TimeoutSeconds, &job.CreatedAt, &job.UpdatedAt)
		if err != nil {
			return nil, err
		}
		job.Enabled = enabled == 1 || enabled == true
		jobs = append(jobs, job)
	}

	return jobs, nil
}
