-- Jobs table — persists every job and its lifecycle state
CREATE TABLE IF NOT EXISTS jobs (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    type          VARCHAR(100)  NOT NULL,   -- e.g. "send_email", "resize_image"
    payload       JSONB         NOT NULL,   -- arbitrary job data as JSON
    status        VARCHAR(20)   NOT NULL DEFAULT 'PENDING',
    priority      INT           NOT NULL DEFAULT 0,   -- higher = processed first
    attempts      INT           NOT NULL DEFAULT 0,   -- how many times tried
    max_attempts  INT           NOT NULL DEFAULT 3,
    error         TEXT,                     -- last error message if failed
    created_at    TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    scheduled_at  TIMESTAMPTZ   NOT NULL DEFAULT NOW()  -- for delayed jobs
);

-- Index for worker queries — fetch pending jobs ordered by priority + time
CREATE INDEX IF NOT EXISTS idx_jobs_status_priority
    ON jobs(status, priority DESC, scheduled_at ASC);

-- Job events table — full audit log of every status change
CREATE TABLE IF NOT EXISTS job_events (
    id         BIGSERIAL     PRIMARY KEY,
    job_id     UUID          NOT NULL REFERENCES jobs(id),
    event      VARCHAR(50)   NOT NULL,   -- ENQUEUED, STARTED, COMPLETED, FAILED, RETRYING
    message    TEXT,
    created_at TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);