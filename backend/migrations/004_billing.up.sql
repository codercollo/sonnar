DO $$ BEGIN
    CREATE TYPE subscription_status AS ENUM ('trial', 'active', 'grace', 'read_only');
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    CREATE TYPE invoice_status AS ENUM ('open', 'paid', 'void');
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    CREATE TYPE price_tier AS ENUM ('small', 'mid', 'large');
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    CREATE TYPE attempt_status AS ENUM ('created', 'queued', 'success', 'failed', 'unknown');
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

CREATE TABLE subscriptions (
    org_id uuid PRIMARY KEY REFERENCES organizations(id),
    status subscription_status NOT NULL DEFAULT 'trial',
    trial_ends_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE invoices (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id uuid NOT NULL REFERENCES organizations(id),
    period_month date NOT NULL,
    tier price_tier NOT NULL,
    rate_kes bigint NOT NULL,
    floor_kes bigint NOT NULL,
    cap_kes bigint,
    face_count int NOT NULL,
    amount_kes bigint NOT NULL,
    status invoice_status NOT NULL DEFAULT 'open',
    due_date date NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    paid_at timestamptz,
    CONSTRAINT invoices_org_id_id_key UNIQUE (org_id, id)
);

CREATE UNIQUE INDEX one_invoice_per_month ON invoices (org_id, period_month)
    WHERE status <> 'void';

CREATE TABLE invoice_lines (
    org_id uuid NOT NULL,
    invoice_id uuid NOT NULL,
    face_id uuid NOT NULL,
    face_code text NOT NULL,
    active_days int NOT NULL,
    had_booking boolean NOT NULL,
    had_proof boolean NOT NULL,
    PRIMARY KEY (invoice_id, face_id),
    CONSTRAINT invoice_lines_org_invoice_fkey FOREIGN KEY (org_id, invoice_id) REFERENCES invoices(org_id, id),
    CONSTRAINT invoice_lines_org_face_fkey FOREIGN KEY (org_id, face_id) REFERENCES faces(org_id, id)
);

CREATE TABLE payment_attempts (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id uuid NOT NULL REFERENCES organizations(id),
    invoice_id uuid NOT NULL,
    idempotency_key text NOT NULL,
    phone text NOT NULL,
    amount_kes bigint NOT NULL,
    status attempt_status NOT NULL DEFAULT 'created',
    provider_reference text,
    created_at timestamptz NOT NULL DEFAULT now(),
    resolved_at timestamptz,
    CONSTRAINT payment_attempts_org_id_id_key UNIQUE (org_id, id),
    CONSTRAINT payment_attempts_org_idempotency_key UNIQUE (org_id, idempotency_key),
    CONSTRAINT payment_attempts_org_invoice_fkey FOREIGN KEY (org_id, invoice_id) REFERENCES invoices(org_id, id)
);

CREATE INDEX payment_attempts_org_invoice_created_idx ON payment_attempts (org_id, invoice_id, created_at);

CREATE UNIQUE INDEX one_unresolved_attempt ON payment_attempts (invoice_id)
    WHERE status IN ('created', 'queued', 'unknown');

CREATE UNIQUE INDEX one_successful_attempt ON payment_attempts (invoice_id)
    WHERE status = 'success';

CREATE TABLE payment_events (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id uuid,
    attempt_id uuid,
    body_hash bytea NOT NULL UNIQUE,
    payload jsonb NOT NULL,
    received_at timestamptz NOT NULL DEFAULT now()
);