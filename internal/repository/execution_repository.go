package repository

import (
	"database/sql"
	"errors"
	"time"

	"cron-service/internal/domain"
)

type executionRepository struct {
	db     *sql.DB
	dbType string
}

func NewExecutionRepository(db *sql.DB, dbType string) domain.ExecutionRepository {
	return &executionRepository{db: db, dbType: dbType}
}

func (r *executionRepository) Create(execution *domain.Execution) error {
	var id int64
	var err error

	if r.dbType == "postgres" {
		err = r.db.QueryRow(`
			INSERT INTO executions (job_id, status, attempt_number, start_time, end_time, duration_ms, error_message, response_body, status_code, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
			RETURNING id
		`, execution.JobID, execution.Status, execution.AttemptNumber, execution.StartTime, execution.EndTime, execution.DurationMs, execution.ErrorMessage, execution.ResponseBody, execution.StatusCode, time.Now()).Scan(&id)
	} else {
		result, err := r.db.Exec(`
			INSERT INTO executions (job_id, status, attempt_number, start_time, end_time, duration_ms, error_message, response_body, status_code, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, execution.JobID, execution.Status, execution.AttemptNumber, execution.StartTime, execution.EndTime, execution.DurationMs, execution.ErrorMessage, execution.ResponseBody, execution.StatusCode, time.Now())
		if err != nil {
			return err
		}
		id, err = result.LastInsertId()
	}

	if err != nil {
		return err
	}

	execution.ID = id
	execution.CreatedAt = time.Now()
	return nil
}

func (r *executionRepository) Update(execution *domain.Execution) error {
	var err error
	if r.dbType == "postgres" {
		_, err = r.db.Exec(`
			UPDATE executions SET status = $1, end_time = $2, duration_ms = $3, error_message = $4, response_body = $5, status_code = $6
			WHERE id = $7
		`, execution.Status, execution.EndTime, execution.DurationMs, execution.ErrorMessage, execution.ResponseBody, execution.StatusCode, execution.ID)
	} else {
		_, err = r.db.Exec(`
			UPDATE executions SET status = $1, end_time = $2, duration_ms = $3, error_message = $4, response_body = $5, status_code = $6
			WHERE id = ?
		`, execution.Status, execution.EndTime, execution.DurationMs, execution.ErrorMessage, execution.ResponseBody, execution.StatusCode, execution.ID)
	}
	return err
}

func (r *executionRepository) GetByJobID(jobID int64, limit, offset int) ([]*domain.Execution, error) {
	var rows *sql.Rows
	var err error

	if r.dbType == "postgres" {
		rows, err = r.db.Query(`
			SELECT id, job_id, status, attempt_number, start_time, end_time, duration_ms, error_message, response_body, status_code, created_at
			FROM executions WHERE job_id = $1 ORDER BY start_time DESC LIMIT $2 OFFSET $3
		`, jobID, limit, offset)
	} else {
		rows, err = r.db.Query(`
			SELECT id, job_id, status, attempt_number, start_time, end_time, duration_ms, error_message, response_body, status_code, created_at
			FROM executions WHERE job_id = ? ORDER BY start_time DESC LIMIT ? OFFSET ?
		`, jobID, limit, offset)
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	executions := []*domain.Execution{}
	for rows.Next() {
		execution := &domain.Execution{}
		err := rows.Scan(&execution.ID, &execution.JobID, &execution.Status, &execution.AttemptNumber, &execution.StartTime, &execution.EndTime, &execution.DurationMs, &execution.ErrorMessage, &execution.ResponseBody, &execution.StatusCode, &execution.CreatedAt)
		if err != nil {
			return nil, err
		}
		executions = append(executions, execution)
	}

	return executions, nil
}

func (r *executionRepository) GetRecent(limit int) ([]*domain.Execution, error) {
	var rows *sql.Rows
	var err error

	if r.dbType == "postgres" {
		rows, err = r.db.Query(`
			SELECT id, job_id, status, attempt_number, start_time, end_time, duration_ms, error_message, response_body, status_code, created_at
			FROM executions ORDER BY start_time DESC LIMIT $1
		`, limit)
	} else {
		rows, err = r.db.Query(`
			SELECT id, job_id, status, attempt_number, start_time, end_time, duration_ms, error_message, response_body, status_code, created_at
			FROM executions ORDER BY start_time DESC LIMIT ?
		`, limit)
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	executions := []*domain.Execution{}
	for rows.Next() {
		execution := &domain.Execution{}
		err := rows.Scan(&execution.ID, &execution.JobID, &execution.Status, &execution.AttemptNumber, &execution.StartTime, &execution.EndTime, &execution.DurationMs, &execution.ErrorMessage, &execution.ResponseBody, &execution.StatusCode, &execution.CreatedAt)
		if err != nil {
			return nil, err
		}
		executions = append(executions, execution)
	}

	return executions, nil
}

func (r *executionRepository) GetByID(id int64) (*domain.Execution, error) {
	execution := &domain.Execution{}

	var err error
	if r.dbType == "postgres" {
		err = r.db.QueryRow(`
			SELECT id, job_id, status, attempt_number, start_time, end_time, duration_ms, error_message, response_body, status_code, created_at
			FROM executions WHERE id = $1
		`, id).Scan(&execution.ID, &execution.JobID, &execution.Status, &execution.AttemptNumber, &execution.StartTime, &execution.EndTime, &execution.DurationMs, &execution.ErrorMessage, &execution.ResponseBody, &execution.StatusCode, &execution.CreatedAt)
	} else {
		err = r.db.QueryRow(`
			SELECT id, job_id, status, attempt_number, start_time, end_time, duration_ms, error_message, response_body, status_code, created_at
			FROM executions WHERE id = ?
		`, id).Scan(&execution.ID, &execution.JobID, &execution.Status, &execution.AttemptNumber, &execution.StartTime, &execution.EndTime, &execution.DurationMs, &execution.ErrorMessage, &execution.ResponseBody, &execution.StatusCode, &execution.CreatedAt)
	}

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("execution not found")
		}
		return nil, err
	}

	return execution, nil
}
