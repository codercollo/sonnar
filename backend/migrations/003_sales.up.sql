CREATE EXTENSION IF NOT EXISTS btree_gist;

DO $$ BEGIN
    CREATE TYPE booking_status AS ENUM ('held', 'confirmed', 'cancelled', 'expired');
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    CREATE TYPE proof_status AS ENUM ('pending', 'approved', 'rejected');
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

CREATE TABLE clients (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id uuid NOT NULL REFERENCES organizations(id),
    name text NOT NULL,
    phone text,
    email text,
    CONSTRAINT clients_org_id_id_key UNIQUE (org_id, id),
    CONSTRAINT clients_org_name_key UNIQUE (org_id, name)
);

CREATE TABLE proposals (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id uuid NOT NULL,
    client_id uuid NOT NULL,
    slug text NOT NULL UNIQUE,
    period daterange NOT NULL,
    created_by uuid NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    revoked_at timestamptz,
    CONSTRAINT proposals_org_id_id_key UNIQUE (org_id, id),
    CONSTRAINT proposals_org_client_fkey FOREIGN KEY (org_id, client_id) REFERENCES clients(org_id, id),
    CONSTRAINT proposals_org_creator_fkey FOREIGN KEY (org_id, created_by) REFERENCES users(org_id, id)
);

CREATE TABLE proposal_items (
    org_id uuid NOT NULL REFERENCES organizations(id),
    proposal_id uuid NOT NULL,
    face_id uuid NOT NULL,
    media_kes bigint NOT NULL,
    production_kes bigint NOT NULL DEFAULT 0,
    other_kes bigint NOT NULL DEFAULT 0,
    snapshot jsonb NOT NULL,
    PRIMARY KEY (proposal_id, face_id),
    CONSTRAINT proposal_items_org_proposal_fkey FOREIGN KEY (org_id, proposal_id) REFERENCES proposals(org_id, id),
    CONSTRAINT proposal_items_org_face_fkey FOREIGN KEY (org_id, face_id) REFERENCES faces(org_id, id)
);

CREATE TABLE bookings (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id uuid NOT NULL,
    face_id uuid NOT NULL,
    client_id uuid NOT NULL,
    proposal_id uuid,
    status booking_status NOT NULL,
    period daterange NOT NULL,
    hold_expires_at timestamptz,
    amount_kes bigint NOT NULL,
    created_by uuid NOT NULL,
    version int NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT bookings_org_id_id_key UNIQUE (org_id, id),
    CONSTRAINT bookings_org_face_fkey FOREIGN KEY (org_id, face_id) REFERENCES faces(org_id, id),
    CONSTRAINT bookings_org_client_fkey FOREIGN KEY (org_id, client_id) REFERENCES clients(org_id, id),
    CONSTRAINT bookings_org_proposal_fkey FOREIGN KEY (org_id, proposal_id) REFERENCES proposals(org_id, id),
    CONSTRAINT bookings_org_creator_fkey FOREIGN KEY (org_id, created_by) REFERENCES users(org_id, id),
    CONSTRAINT period_valid CHECK (NOT isempty(period) AND NOT lower_inf(period) AND NOT upper_inf(period)),
    CONSTRAINT hold_has_expiry CHECK (status <> 'held' OR hold_expires_at IS NOT NULL),
    CONSTRAINT no_double_booking EXCLUDE USING gist (face_id WITH =, period WITH &&)
        WHERE (status IN ('held', 'confirmed'))
);

CREATE INDEX bookings_org_face_idx ON bookings (org_id, face_id);
CREATE INDEX bookings_org_status_expiry_idx ON bookings (org_id, status, hold_expires_at);

CREATE TABLE proofs (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id uuid NOT NULL,
    booking_id uuid NOT NULL,
    face_id uuid NOT NULL,
    client_uuid uuid NOT NULL,
    object_key text NOT NULL,
    captured_at timestamptz NOT NULL,
    uploaded_at timestamptz NOT NULL DEFAULT now(),
    position geography(Point,4326) NOT NULL,
    accuracy_m numeric(8,2) NOT NULL,
    distance_m numeric(10,2) NOT NULL,
    flagged boolean NOT NULL DEFAULT false,
    status proof_status NOT NULL DEFAULT 'pending',
    submitted_by uuid NOT NULL,
    reviewed_by uuid,
    reviewed_at timestamptz,
    version int NOT NULL DEFAULT 1,
    CONSTRAINT proofs_org_id_id_key UNIQUE (org_id, id),
    CONSTRAINT proofs_org_client_uuid_key UNIQUE (org_id, client_uuid),
    CONSTRAINT proofs_org_booking_fkey FOREIGN KEY (org_id, booking_id) REFERENCES bookings(org_id, id),
    CONSTRAINT proofs_org_face_fkey FOREIGN KEY (org_id, face_id) REFERENCES faces(org_id, id),
    CONSTRAINT proofs_org_submitter_fkey FOREIGN KEY (org_id, submitted_by) REFERENCES users(org_id, id),
    CONSTRAINT proofs_org_reviewer_fkey FOREIGN KEY (org_id, reviewed_by) REFERENCES users(org_id, id)
);

CREATE INDEX proofs_org_status_idx ON proofs (org_id, status);
CREATE INDEX proofs_org_face_captured_idx ON proofs (org_id, face_id, captured_at);