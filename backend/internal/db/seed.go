package db

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type SeedResult struct {
	OrgA uuid.UUID
	OrgB uuid.UUID
}

func SeedMockData(ctx context.Context, pool *Pool) (SeedResult, error) {
	var res SeedResult
	err := pool.WithNoTenantTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		const q = `
			WITH org_a AS (
				INSERT INTO organizations (id, name, billing_email)
				VALUES ('11111111-1111-1111-1111-111111111111', 'Nairobi Outdoor Media', 'billing@nairobiooh.example')
				ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name
				RETURNING id
			),
			org_b AS (
				INSERT INTO organizations (id, name, billing_email)
				VALUES ('22222222-2222-2222-2222-222222222222', 'Rift Valley Billboards', 'billing@riftbillboards.example')
				ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name
				RETURNING id
			)
			SELECT (SELECT id FROM org_a), (SELECT id FROM org_b)
		`
		if err := tx.QueryRow(ctx, q).Scan(&res.OrgA, &res.OrgB); err != nil {
			return err
		}

		subs := `
			INSERT INTO subscriptions (org_id, status, trial_ends_at)
			VALUES
				($1, 'trial', now() + interval '30 days'),
				($2, 'trial', now() + interval '30 days')
			ON CONFLICT (org_id) DO NOTHING
		`
		if _, err := tx.Exec(ctx, subs, res.OrgA, res.OrgB); err != nil {
			return err
		}

		perms := `
			INSERT INTO permissions (role, permission) VALUES
				('director', 'users:manage'), ('director', 'sites:read'), ('director', 'sites:write'),
				('director', 'bookings:read'), ('director', 'bookings:write'), ('director', 'proposals:write'),
				('director', 'proofs:write'), ('director', 'proofs:approve'), ('director', 'billing:read'), ('director', 'billing:pay'),
				('sales', 'sites:read'), ('sales', 'bookings:read'), ('sales', 'bookings:write'), ('sales', 'proposals:write'),
				('operations', 'sites:read'), ('operations', 'sites:write'), ('operations', 'proofs:approve'),
				('field_crew', 'sites:read'), ('field_crew', 'proofs:write')
			ON CONFLICT (role, permission) DO NOTHING
		`
		_, err := tx.Exec(ctx, perms)
		return err
	})
	return res, err
}
