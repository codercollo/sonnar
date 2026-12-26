CREATE TABLE jobs (
    id bigserial PRIMARY KEY,
    org_id uuid,
    kind text NOT NULL,
    payload jsonb NOT NULL,
    unique_key text UNIQUE,
    run_at timestamptz NOT NULL DEFAULT now(),
    attempts int NOT NULL DEFAULT 0,
    max_attempts int NOT NULL DEFAULT 5,
    locked_at timestamptz,
    done_at timestamptz,
    failed_at timestamptz,
    last_error text
);

CREATE INDEX jobs_run_at_idx ON jobs (run_at);

CREATE TABLE audit_log (
    id bigserial PRIMARY KEY,
    org_id uuid NOT NULL REFERENCES organizations(id),
    user_id uuid,
    action text NOT NULL,
    entity text NOT NULL,
    entity_id uuid,
    detail jsonb,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX audit_log_org_created_idx ON audit_log (org_id, created_at);