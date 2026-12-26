DO $$
DECLARE
    tbl text;
    all_rls_tables text[] := ARRAY[
        'organizations', 'users', 'invitations', 'tokens', 'sessions',
        'sites', 'faces', 'clients', 'proposals', 'proposal_items',
        'bookings', 'proofs', 'subscriptions', 'invoices',
        'invoice_lines', 'payment_attempts', 'audit_log'
    ];
BEGIN
    FOREACH tbl IN ARRAY all_rls_tables LOOP
        EXECUTE format('DROP POLICY IF EXISTS tenant ON %I', tbl);
        EXECUTE format('ALTER TABLE %I NO FORCE ROW LEVEL SECURITY', tbl);
        EXECUTE format('ALTER TABLE %I DISABLE ROW LEVEL SECURITY', tbl);
    END LOOP;
END $$;