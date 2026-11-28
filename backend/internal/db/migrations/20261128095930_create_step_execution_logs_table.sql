-- +goose Up
CREATE TYPE step_execution_type AS ENUM (
    'ACTION',
    'COMPENSATION'
);

CREATE TYPE step_execution_status AS ENUM (
    'SUCCESS',
    'FAILED',
    'TIMEOUT'
);

CREATE TABLE step_execution_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workflow_run_id UUID NOT NULL REFERENCES workflow_runs(id) ON DELETE CASCADE,
    step_name VARCHAR(150) NOT NULL,
    attempt_number INT NOT NULL DEFAULT 1,
    execution_type step_execution_type NOT NULL,
    status step_execution_status NOT NULL,
    request_payload JSONB,
    response_payload JSONB,
    error_message TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_step_logs_run_id ON step_execution_logs(workflow_run_id);

-- +goose Down
DROP TABLE IF EXISTS step_execution_logs;
DROP TYPE IF EXISTS step_execution_status;
DROP TYPE IF EXISTS step_execution_type;
