package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"

	"github.com/yash0xdev/taskqueue/internal/job"
	"github.com/yash0xdev/taskqueue/internal/store"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file, using system env")
	}

	ctx := context.Background()

	// Connect to Redis
	opts, _ := redis.ParseURL(os.Getenv("REDIS_URL"))
	redisClient := redis.NewClient(opts)
	if err := redisClient.Ping(ctx).Err(); err != nil {
		log.Fatalf("Redis failed: %v", err)
	}
	fmt.Println("✅ Redis connected")

	// Create store
	redisStore := store.NewRedisStore(redisClient) // ── Create and enqueue some test jobs ────────────────────────────────
	fmt.Println("\n📤 Enqueueing test jobs...")

	// Job 1 — normal priority email
	emailJob := job.New("send_email", map[string]string{
		"to":      "yash@example.com",
		"subject": "Welcome to TaskQueue!",
		"body":    "Your account is ready.",
	})
	if err := redisStore.Enqueue(ctx, emailJob); err != nil {
		log.Fatalf("Failed to enqueue: %v", err)
	}
	fmt.Printf("  ✅ Enqueued email job | ID: %s | Priority: %d\n",
		emailJob.ID, emailJob.Priority)

	// Job 2 — high priority SMS
	smsJob := job.New("send_sms",
		map[string]string{
			"phone":   "+91-9876543210",
			"message": "Your OTP is 123456",
		},
		job.WithPriority(job.PriorityHigh), // functional option
	)
	if err := redisStore.Enqueue(ctx, smsJob); err != nil {
		log.Fatalf("Failed to enqueue: %v", err)
	}
	fmt.Printf("  ✅ Enqueued SMS job | ID: %s | Priority: %d\n",
		smsJob.ID, smsJob.Priority)

	// Job 3 — delayed job (runs after 10 seconds)
	delayedJob := job.New("send_email", map[string]string{
		"to":      "delayed@example.com",
		"subject": "Delayed email",
	}, job.WithDelay(10*time.Second))
	if err := redisStore.Enqueue(ctx, delayedJob); err != nil {
		log.Fatalf("Failed to enqueue: %v", err)
	}
	fmt.Printf("  ✅ Enqueued delayed job | Scheduled: %s\n",
		delayedJob.ScheduledAt.Format(time.RFC3339))

	// ── Check queue stats ─────────────────────────────────────────────────
	size, _ := redisStore.QueueSize(ctx)
	fmt.Printf("\n📊 Queue size: %d jobs pending\n", size)

	// ── Dequeue and inspect ───────────────────────────────────────────────
	fmt.Println("\n📥 Dequeuing highest priority job...")
	j, err := redisStore.Dequeue(ctx)
	if err != nil {
		log.Fatalf("Dequeue failed: %v", err)
	}
	if j != nil {
		fmt.Printf("  Got job | Type: %s | Priority: %d | ID: %s\n",
			j.Type, j.Priority, j.ID)
		// Should be the SMS job (priority 10) not the email job (priority 5)
	}

	size, _ = redisStore.QueueSize(ctx)
	fmt.Printf("📊 Queue size after dequeue: %d jobs\n", size)
}
