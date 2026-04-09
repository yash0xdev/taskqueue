package job

import "context"

// Handler is the interface every job processor must implement
// Any type that has a Process method with this signature IS a Handler
// No "implements" keyword needed — this is Go's implicit interfaces
type Handler interface {
	Process(ctx context.Context, job *Job) error

	JobType() string
}

type Registry struct {
	handlers map[string]Handler
}

func NewRegistry() *Registry {
	return &Registry{
		handlers: make(map[string]Handler),
	}
}

func (r *Registry) Register(h Handler) {
	r.handlers[h.JobType()] = h
}

func (r *Registry) Get(jobType string) (Handler, bool) {
	h, ok := r.handlers[jobType]
	return h, ok
}

type EmailHandler struct{}

func (h *EmailHandler) JobType() string { return "send_email" }

func (h *EmailHandler) Process(ctx context.Context, j *Job) error {
	to := j.Payload["to"]
	subject := j.Payload["subject"]

	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	_ = to
	_ = subject
	// Simulate: time.Sleep(100 * time.Millisecond)
	return nil // nil = success in Go
}

type SMSHandler struct{}

func (h *SMSHandler) JobType() string { return "send_sms" }

func (h *SMSHandler) Process(ctx context.Context, j *Job) error {
	phone := j.Payload["phone"]
	message := j.Payload["message"]
	_ = phone
	_ = message
	return nil
}
