package job

import (
	"time"

	"github.com/google/uuid"
)

type Status string

const (
	StatusPending   Status = "PENDING"
	StatusRunning   Status = "RUNNING"
	StatusCompleted Status = "COMPLETED"
	StatusFailed    Status = "FAILED"
	StatusRetrying  Status = "RETRYING"
	StatusDead      Status = "DEAD"
)

type Priority int

const (
	PriorityLow      Priority = 0
	PriorityNormal   Priority = 5
	PriorityHigh     Priority = 10
	PriorityCritical Priority = 100
)

type Job struct {
	ID          string            `json:"id"`
	Type        string            `json:"type"`
	Payload     map[string]string `json:"payload"`
	Status      Status            `json:"status"`
	Priority    Priority          `json:"priority"`
	Attempts    int               `json:"attempts"`
	MaxAttempts int               `json:"max_attempts"`
	Error       string            `json:"error,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	ScheduledAt time.Time         `json:"scheduled_at"`
}

// New creates a new Job with sensible defaults
// This is Go's constructor pattern — a function that returns a struct
func New(jobType string, payload map[string]string, opts ...Option) *Job {
	j := &Job{
		ID:          uuid.New().String(),
		Type:        jobType,
		Payload:     payload,
		Status:      StatusPending,
		Priority:    PriorityNormal,
		Attempts:    0,
		MaxAttempts: 3,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		ScheduledAt: time.Now(),
	}

	for _, opt := range opts {
		opt(j)
	}

	return j
}

// Option is a function that modifies a Job
// This is the "functional options" pattern — very common in Go libraries
type Option func(*Job)

func WithPriority(p Priority) Option {
	return func(j *Job) {
		j.Priority = p
	}
}

func WithMaxAttempts(attempts int) Option {
	return func(j *Job) {
		j.MaxAttempts = attempts
	}
}

func WithDelay(d time.Duration) Option {
	return func(j *Job) {
		j.ScheduledAt = time.Now().Add(d)
	}
}
