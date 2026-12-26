CREATE EXTENSION IF NOT EXISTS pgcrypto;

DO $$ BEGIN
    CREATE TYPE user_role AS ENUM ('director', 'sales', 'operations', 'field_crew');
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    CREATE TYPE token_purpose AS ENUM ('activation', 'password_reset');
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

CREATE TABLE organizations (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name text NOT NULL,
    billing_email text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE users (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id uuid NOT NULL REFERENCES organizations(id),
    email text NOT NULL UNIQUE,
    name text NOT NULL,
    password_hash text NOT NULL,
    role user_role NOT NULL,
    activated_at timestamptz,
    disabled_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT users_org_id_id_key UNIQUE (org_id, id)
);

CREATE TABLE permissions (
    role user_role NOT NULL,
    permission text NOT NULL,
    PRIMARY KEY (role, permission)
);

CREATE TABLE invitations (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id uuid NOT NULL REFERENCES organizations(id),
    email text NOT NULL,
    role user_role NOT NULL,
    token_hash bytea NOT NULL UNIQUE,
    expires_at timestamptz NOT NULL,
    accepted_at timestamptz
);

CREATE TABLE tokens (
    hash bytea PRIMARY KEY,
    org_id uuid NOT NULL,
    user_id uuid NOT NULL,
    purpose token_purpose NOT NULL,
    expires_at timestamptz NOT NULL,
    used_at timestamptz,
    CONSTRAINT tokens_org_user_fkey FOREIGN KEY (org_id, user_id) REFERENCES users(org_id, id)
);

CREATE TABLE sessions (
    hash bytea PRIMARY KEY,
    org_id uuid NOT NULL,
    user_id uuid NOT NULL,
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT sessions_org_user_fkey FOREIGN KEY (org_id, user_id) REFERENCES users(org_id, id)
);