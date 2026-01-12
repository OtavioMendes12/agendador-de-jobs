package repository

import (
	"database/sql"
	"fmt"
)

func Migrate(db *sql.DB, dbType string) error {
	migrations := []string{
		createJobsTable(dbType),
		createExecutionsTable(dbType),
		createIndexes(dbType),
	}

	for i, migration := range migrations {
		if _, err := db.Exec(migration); err != nil {
			return fmt.Errorf("migration %d failed: %w", i+1, err)
		}
	}

	return nil
}

func createJobsTable(dbType string) string {
	if dbType == "postgres" {
		return `
			CREATE TABLE IF NOT EXISTS jobs (
				id BIGSERIAL PRIMARY KEY,
				name VARCHAR(255) NOT NULL,
				schedule VARCHAR(255) NOT NULL,
				timezone VARCHAR(100) NOT NULL,
				payload TEXT NOT NULL,
				enabled BOOLEAN NOT NULL DEFAULT true,
				max_retries INTEGER NOT NULL DEFAULT 3,
				retry_backoff_seconds INTEGER NOT NULL DEFAULT 5,
				timeout_seconds INTEGER NOT NULL DEFAULT 30,
				created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
				updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
			);
		`
	}
	return `
		CREATE TABLE IF NOT EXISTS jobs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			schedule TEXT NOT NULL,
			timezone TEXT NOT NULL,
			payload TEXT NOT NULL,
			enabled INTEGER NOT NULL DEFAULT 1,
			max_retries INTEGER NOT NULL DEFAULT 3,
			retry_backoff_seconds INTEGER NOT NULL DEFAULT 5,
			timeout_seconds INTEGER NOT NULL DEFAULT 30,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
	`
}

func createExecutionsTable(dbType string) string {
	if dbType == "postgres" {
		return `
			CREATE TABLE IF NOT EXISTS executions (
				id BIGSERIAL PRIMARY KEY,
				job_id BIGINT NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
				status VARCHAR(50) NOT NULL,
				attempt_number INTEGER NOT NULL DEFAULT 1,
				start_time TIMESTAMP NOT NULL,
				end_time TIMESTAMP,
				duration_ms BIGINT,
				error_message TEXT,
				response_body TEXT,
				status_code INTEGER,
				created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
			);
		`
	}
	return `
		CREATE TABLE IF NOT EXISTS executions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			job_id INTEGER NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
			status TEXT NOT NULL,
			attempt_number INTEGER NOT NULL DEFAULT 1,
			start_time DATETIME NOT NULL,
			end_time DATETIME,
			duration_ms INTEGER,
			error_message TEXT,
			response_body TEXT,
			status_code INTEGER,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
	`
}

func createIndexes(dbType string) string {
	if dbType == "postgres" {
		return `
			CREATE INDEX IF NOT EXISTS idx_executions_job_id ON executions(job_id);
			CREATE INDEX IF NOT EXISTS idx_executions_start_time ON executions(start_time DESC);
			CREATE INDEX IF NOT EXISTS idx_jobs_enabled ON jobs(enabled);
		`
	}
	return `
		CREATE INDEX IF NOT EXISTS idx_executions_job_id ON executions(job_id);
		CREATE INDEX IF NOT EXISTS idx_executions_start_time ON executions(start_time DESC);
		CREATE INDEX IF NOT EXISTS idx_jobs_enabled ON jobs(enabled);
	`
}
