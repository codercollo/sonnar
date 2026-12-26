DO $$
DECLARE
    tbl text;
    tenant_tables text[] := ARRAY[
        'users', 'invitations', 'tokens', 'sessions',
        'sites', 'faces', 'clients', 'proposals', 'proposal_items',
        'bookings', 'proofs', 'subscriptions', 'invoices',
        'invoice_lines', 'payment_attempts', 'audit_log'
    ];
BEGIN
    ALTER TABLE organizations ENABLE ROW LEVEL SECURITY;
    ALTER TABLE organizations FORCE ROW LEVEL SECURITY;
    DROP POLICY IF EXISTS tenant ON organizations;
    CREATE POLICY tenant ON organizations
        USING (id = nullif(current_setting('app.org_id', true), '')::uuid)
        WITH CHECK (id = nullif(current_setting('app.org_id', true), '')::uuid);

    FOREACH tbl IN ARRAY tenant_tables LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', tbl);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', tbl);
        EXECUTE format('DROP POLICY IF EXISTS tenant ON %I', tbl);
        EXECUTE format(
            'CREATE POLICY tenant ON %I USING (org_id = nullif(current_setting(''app.org_id'', true), '''')::uuid) WITH CHECK (org_id = nullif(current_setting(''app.org_id'', true), '''')::uuid)',
            tbl
        );
    END LOOP;
END $$;

DO $$ BEGIN
    CREATE ROLE sonnar_app NOLOGIN NOBYPASSRLS;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

GRANT USAGE ON SCHEMA public TO sonnar_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO sonnar_app;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO sonnar_app;