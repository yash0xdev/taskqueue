package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/yash0xdev/taskqueue/internal/job"
)

const (
	KeyQueue   = "taskqueue:jobs"
	KeyJobData = "taskqueue:job"
	KeyRunning = "taskqueue:running"
	KeyDLQ     = "taskqueue:dlq"
)

type RedisStore struct {
	client *redis.Client
}

// NewRedisStore creates a new store
func NewRedisStore(client *redis.Client) *RedisStore {
	return &RedisStore{client: client}
}

func (s *RedisStore) Enqueue(ctx context.Context, j *job.Job) error {
	// json.Marshal converts a Go struct → JSON bytes
	data, err := json.Marshal(j)
	if err != nil {
		return fmt.Errorf("failed to marshal job : %w", err)
		// %w wraps the error — allows errors.Is() to unwrap it later
	}

	jobKey := KeyJobData + j.ID
	if err := s.client.Set(ctx, jobKey, data, 7*24*time.Hour).Err(); err != nil {
		return fmt.Errorf("failed to store job data: %w", err)
	}

	score := float64(j.Priority)*1e12 - float64(j.ScheduledAt.UnixNano())

	err = s.client.ZAdd(ctx, KeyQueue, redis.Z{
		Score:  score,
		Member: j.ID,
	}).Err()
	if err != nil {
		return fmt.Errorf("failed to enqueue job: %w", err)
	}

	return nil // explicit nil return = success
}

func (s *RedisStore) Dequeue(ctx context.Context) (*job.Job, error) {
	results, err := s.client.ZPopMax(ctx, KeyQueue, 1).Result()
	if err != nil {
		return nil, fmt.Errorf("dequeue failed: %w", err)
	}

	if len(results) == 0 {
		return nil, nil // nil, nil = "nothing available, not an error"
	}

	jobID := results[0].Member.(string)

	j, err := s.GetJob(ctx, jobID)
	if err != nil {
		return nil, err
	}

	s.client.SAdd(ctx, KeyRunning, jobID)

	return j, nil
}

func (s *RedisStore) GetJob(ctx context.Context, jobID string) (*job.Job, error) {
	data, err := s.client.Get(ctx, KeyJobData+jobID).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, fmt.Errorf("job not found: %s", jobID)
		}
		return nil, fmt.Errorf("failed to get job: %w", err)
	}

	var j job.Job
	if err := json.Unmarshal(data, &j); err != nil {
		return nil, fmt.Errorf("failed to unmarshal job: %w", err)
	}

	return &j, nil
}

func (s *RedisStore) UpdateJob(ctx context.Context, j *job.Job) error {
	j.UpdatedAt = time.Now()
	data, err := json.Marshal(j)
	if err != nil {
		return fmt.Errorf("failed to marshal job : %w", err)
	}

	return s.client.Set(ctx, KeyJobData+j.ID, data, 7*24*time.Hour).Err()
}

func (s *RedisStore) MarkCompleted(ctx context.Context, j *job.Job) error {
	j.Status = job.StatusCompleted
	s.client.SRem(ctx, KeyRunning, j.ID)
	return s.UpdateJob(ctx, j)
}

func (s *RedisStore) MarkFailed(ctx context.Context, j *job.Job, reason error) error {
	j.Error = reason.Error()
	j.Attempts++
	s.client.SRem(ctx, KeyRunning, j.ID)

	if j.Attempts < j.MaxAttempts {
		// Retry
		j.Status = job.StatusRetrying
		if err := s.UpdateJob(ctx, j); err != nil {
			return err
		}
		return s.Enqueue(ctx, j)
	}
	j.Status = job.StatusDead
	s.client.LPush(ctx, KeyDLQ, j.ID)
	return s.UpdateJob(ctx, j)
}

// QueueSize returns number of pending jobs
func (s *RedisStore) QueueSize(ctx context.Context) (int64, error) {
	return s.client.ZCard(ctx, KeyQueue).Result()
}

// RunningCount returns number of currently running jobs
func (s *RedisStore) RunningCount(ctx context.Context) (int64, error) {
	return s.client.SCard(ctx, KeyRunning).Result()
}

func (s *RedisStore) GetMaxPriority(ctx context.Context) (int64, error) {
	ids, err := s.client.ZRevRange(ctx, KeyQueue, 0, 0).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to get top queued job: %w", err)
	}

	if len(ids) == 0 {
		return 0, nil
	}

	j, err := s.GetJob(ctx, ids[0])
	if err != nil {
		return 0, fmt.Errorf("failed to get top job data: %w", err)
	}

	return int64(j.Priority), nil
}
