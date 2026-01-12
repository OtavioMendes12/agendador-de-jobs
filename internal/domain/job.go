package domain

import "time"

type JobStatus string

const (
	JobStatusEnabled  JobStatus = "enabled"
	JobStatusDisabled JobStatus = "disabled"
)

type ExecutionStatus string

const (
	ExecutionStatusRunning ExecutionStatus = "RUNNING"
	ExecutionStatusSuccess ExecutionStatus = "SUCCESS"
	ExecutionStatusFailed  ExecutionStatus = "FAILED"
	ExecutionStatusTimeout ExecutionStatus = "TIMEOUT"
)

type HTTPJobPayload struct {
	Method  string            `json:"method"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers,omitempty"`
	Body    string            `json:"body,omitempty"`
}

type Job struct {
	ID                   int64     `json:"id"`
	Name                 string    `json:"name"`
	Schedule             string    `json:"schedule"`
	Timezone             string    `json:"timezone"`
	Payload              string    `json:"payload"`
	Enabled              bool      `json:"enabled"`
	MaxRetries           int       `json:"max_retries"`
	RetryBackoffSeconds  int       `json:"retry_backoff_seconds"`
	TimeoutSeconds       int       `json:"timeout_seconds"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

type Execution struct {
	ID            int64           `json:"id"`
	JobID         int64           `json:"job_id"`
	Status        ExecutionStatus `json:"status"`
	AttemptNumber int             `json:"attempt_number"`
	StartTime     time.Time       `json:"start_time"`
	EndTime       *time.Time      `json:"end_time,omitempty"`
	DurationMs    *int64           `json:"duration_ms,omitempty"`
	ErrorMessage  *string          `json:"error_message,omitempty"`
	ResponseBody  *string          `json:"response_body,omitempty"`
	StatusCode    *int            `json:"status_code,omitempty"`
	CreatedAt     time.Time       `json:"created_at"`
}

type JobRepository interface {
	Create(job *Job) error
	GetByID(id int64) (*Job, error)
	GetAll(enabled *bool, limit, offset int) ([]*Job, error)
	Update(job *Job) error
	Delete(id int64) error
	GetEnabledJobs() ([]*Job, error)
}

type ExecutionRepository interface {
	Create(execution *Execution) error
	Update(execution *Execution) error
	GetByJobID(jobID int64, limit, offset int) ([]*Execution, error)
	GetRecent(limit int) ([]*Execution, error)
	GetByID(id int64) (*Execution, error)
}
