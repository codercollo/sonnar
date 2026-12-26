CREATE EXTENSION IF NOT EXISTS postgis;

DO $$ BEGIN
    CREATE TYPE face_type AS ENUM ('billboard', 'wall_wrap');
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

CREATE TABLE sites (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id uuid NOT NULL REFERENCES organizations(id),
    name text NOT NULL,
    location geography(Point,4326) NOT NULL,
    address text,
    version int NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL DEFAULT now(),
    archived_at timestamptz,
    CONSTRAINT sites_org_id_id_key UNIQUE (org_id, id)
);

CREATE INDEX sites_location_gist ON sites USING gist (location);

CREATE TABLE faces (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id uuid NOT NULL,
    site_id uuid NOT NULL,
    code text NOT NULL,
    type face_type NOT NULL,
    facing text,
    width_m numeric(6,2) NOT NULL,
    height_m numeric(6,2) NOT NULL,
    illumination text,
    rate_kes bigint NOT NULL,
    monthly_impressions bigint,
    impressions_source text,
    impressions_date date,
    version int NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL DEFAULT now(),
    archived_at timestamptz,
    CONSTRAINT faces_org_id_id_key UNIQUE (org_id, id),
    CONSTRAINT faces_org_code_key UNIQUE (org_id, code),
    CONSTRAINT faces_org_site_fkey FOREIGN KEY (org_id, site_id) REFERENCES sites(org_id, id),
    CONSTRAINT impressions_complete CHECK (
        num_nulls(monthly_impressions, impressions_source, impressions_date) IN (0, 3)
        AND (monthly_impressions IS NULL OR monthly_impressions > 0)
    )
);

CREATE INDEX faces_org_site_idx ON faces (org_id, site_id);