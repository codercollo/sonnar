package store

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/codercollo/sonnar/backend/internal/db"
	"github.com/codercollo/sonnar/backend/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type InventoryStore struct {
	db *db.Pool
}

func NewInventoryStore(database *db.Pool) *InventoryStore {
	return &InventoryStore{db: database}
}

func (s *InventoryStore) CreateSite(ctx context.Context, site domain.Site) (domain.Site, error) {
	err := s.db.WithTenantTx(ctx, site.OrgID, func(ctx context.Context, tx pgx.Tx) error {
		return tx.QueryRow(ctx,
			`INSERT INTO sites (id, org_id, name, location, address)
			 VALUES ($1, $2, $3, ST_SetSRID(ST_MakePoint($4, $5), 4326)::geography, $6)
			 RETURNING version, created_at`,
			site.ID, site.OrgID, site.Name, site.Longitude, site.Latitude, site.Address,
		).Scan(&site.Version, &site.CreatedAt)
	})
	if err != nil {
		return domain.Site{}, mapInventoryPGError(err)
	}
	return site, nil
}

func (s *InventoryStore) ListSites(ctx context.Context, orgID uuid.UUID, filter domain.SiteFilter) ([]domain.Site, error) {
	out := []domain.Site{}
	err := s.db.WithTenantTx(ctx, orgID, func(ctx context.Context, tx pgx.Tx) error {
		query := `SELECT id, org_id, name,
		                 ST_X(location::geometry) AS lon,
		                 ST_Y(location::geometry) AS lat,
		                 address, version, created_at, archived_at
		          FROM sites
		          WHERE archived_at IS NULL`
		var args []any
		argIdx := 1

		if filter.BBoxMinLon != nil {
			query += fmt.Sprintf(` AND ST_Intersects(location::geometry, ST_MakeEnvelope($%d, $%d, $%d, $%d, 4326))`, argIdx, argIdx+1, argIdx+2, argIdx+3)
			args = append(args, *filter.BBoxMinLon, *filter.BBoxMinLat, *filter.BBoxMaxLon, *filter.BBoxMaxLat)
			argIdx += 4
		}
		if filter.NearLon != nil {
			query += fmt.Sprintf(` AND ST_DWithin(location, ST_SetSRID(ST_MakePoint($%d, $%d), 4326)::geography, $%d)`, argIdx, argIdx+1, argIdx+2)
			args = append(args, *filter.NearLon, *filter.NearLat, *filter.RadiusM)
			argIdx += 3
		}

		query += ` ORDER BY created_at DESC, id ASC`

		rows, err := tx.Query(ctx, query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var site domain.Site
			if err := rows.Scan(
				&site.ID, &site.OrgID, &site.Name,
				&site.Longitude, &site.Latitude,
				&site.Address, &site.Version, &site.CreatedAt, &site.ArchivedAt,
			); err != nil {
				return err
			}
			out = append(out, site)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("list sites: %w", err)
	}
	return out, nil
}

func (s *InventoryStore) GetSite(ctx context.Context, orgID, siteID uuid.UUID) (domain.Site, error) {
	var site domain.Site
	err := s.db.WithTenantTx(ctx, orgID, func(ctx context.Context, tx pgx.Tx) error {
		return tx.QueryRow(ctx,
			`SELECT id, org_id, name,
			        ST_X(location::geometry) AS lon,
			        ST_Y(location::geometry) AS lat,
			        address, version, created_at, archived_at
			 FROM sites
			 WHERE id = $1 AND archived_at IS NULL`,
			siteID,
		).Scan(
			&site.ID, &site.OrgID, &site.Name,
			&site.Longitude, &site.Latitude,
			&site.Address, &site.Version, &site.CreatedAt, &site.ArchivedAt,
		)
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Site{}, domain.ErrNotFound
		}
		return domain.Site{}, fmt.Errorf("get site: %w", err)
	}
	return site, nil
}

func (s *InventoryStore) CreateFace(ctx context.Context, face domain.Face) (domain.Face, error) {
	err := s.db.WithTenantTx(ctx, face.OrgID, func(ctx context.Context, tx pgx.Tx) error {
		return tx.QueryRow(ctx,
			`INSERT INTO faces (
				id, org_id, site_id, code, type, facing, width_m, height_m,
				illumination, rate_kes, monthly_impressions, impressions_source, impressions_date
			 )
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
			 RETURNING version, created_at`,
			face.ID, face.OrgID, face.SiteID, strings.TrimSpace(face.Code), face.Type,
			face.Facing, face.WidthM, face.HeightM, face.Illumination, face.RateKES,
			face.MonthlyImpressions, face.ImpressionsSource, face.ImpressionsDate,
		).Scan(&face.Version, &face.CreatedAt)
	})
	if err != nil {
		return domain.Face{}, mapInventoryPGError(err)
	}
	return face, nil
}

func (s *InventoryStore) ListFacesBySite(ctx context.Context, orgID, siteID uuid.UUID) ([]domain.Face, error) {
	var out []domain.Face
	err := s.db.WithTenantTx(ctx, orgID, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx,
			`SELECT id, org_id, site_id, code, type, facing, width_m, height_m,
			        illumination, rate_kes, monthly_impressions, impressions_source,
			        impressions_date, version, created_at, archived_at
			 FROM faces
			 WHERE site_id = $1 AND archived_at IS NULL
			 ORDER BY code ASC`,
			siteID,
		)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var f domain.Face
			if err := rows.Scan(
				&f.ID, &f.OrgID, &f.SiteID, &f.Code, &f.Type, &f.Facing,
				&f.WidthM, &f.HeightM, &f.Illumination, &f.RateKES,
				&f.MonthlyImpressions, &f.ImpressionsSource, &f.ImpressionsDate,
				&f.Version, &f.CreatedAt, &f.ArchivedAt,
			); err != nil {
				return err
			}
			out = append(out, f)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("list faces: %w", err)
	}
	return out, nil
}

func mapInventoryPGError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return domain.ErrConflict
		case "23503":
			return domain.ErrNotFound
		case "22P02", "23514":
			return domain.ErrValidation
		}
	}
	return err
}

func DatePtr(t time.Time) *time.Time {
	u := t.UTC()
	return &u
}

func (s *InventoryStore) UpdateSite(ctx context.Context, orgID, siteID uuid.UUID, version int, name string, lon, lat float64, address *string) (domain.Site, error) {
	var site domain.Site
	err := s.db.WithTenantTx(ctx, orgID, func(ctx context.Context, tx pgx.Tx) error {
		err := tx.QueryRow(ctx,
			`UPDATE sites
			 SET name = $2,
			     location = ST_SetSRID(ST_MakePoint($3, $4), 4326)::geography,
			     address = $5,
			     version = version + 1
			 WHERE id = $1 AND archived_at IS NULL AND version = $6
			 RETURNING id, org_id, name,
			           ST_X(location::geometry) AS lon,
			           ST_Y(location::geometry) AS lat,
			           address, version, created_at, archived_at`,
			siteID, name, lon, lat, address, version,
		).Scan(
			&site.ID, &site.OrgID, &site.Name,
			&site.Longitude, &site.Latitude,
			&site.Address, &site.Version, &site.CreatedAt, &site.ArchivedAt,
		)
		if errors.Is(err, pgx.ErrNoRows) {
			var exists bool
			if qErr := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM sites WHERE id = $1 AND archived_at IS NULL)`, siteID).Scan(&exists); qErr != nil {
				return qErr
			}
			if exists {
				return domain.ErrVersionConflict
			}
			return domain.ErrNotFound
		}
		return err
	})
	if err != nil {
		return domain.Site{}, mapInventoryPGError(err)
	}
	return site, nil
}

func (s *InventoryStore) ArchiveSite(ctx context.Context, orgID, siteID uuid.UUID) error {
	err := s.db.WithTenantTx(ctx, orgID, func(ctx context.Context, tx pgx.Tx) error {
		tag, err := tx.Exec(ctx,
			`UPDATE sites SET archived_at = NOW() WHERE id = $1 AND archived_at IS NULL`,
			siteID,
		)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return domain.ErrNotFound
		}
		return nil
	})
	if err != nil {
		return mapInventoryPGError(err)
	}
	return nil
}

func (s *InventoryStore) GetFace(ctx context.Context, orgID, faceID uuid.UUID) (domain.Face, error) {
	var f domain.Face
	err := s.db.WithTenantTx(ctx, orgID, func(ctx context.Context, tx pgx.Tx) error {
		return tx.QueryRow(ctx,
			`SELECT id, org_id, site_id, code, type, facing, width_m, height_m,
			        illumination, rate_kes, monthly_impressions, impressions_source,
			        impressions_date, version, created_at, archived_at
			 FROM faces
			 WHERE id = $1 AND archived_at IS NULL`,
			faceID,
		).Scan(
			&f.ID, &f.OrgID, &f.SiteID, &f.Code, &f.Type, &f.Facing,
			&f.WidthM, &f.HeightM, &f.Illumination, &f.RateKES,
			&f.MonthlyImpressions, &f.ImpressionsSource, &f.ImpressionsDate,
			&f.Version, &f.CreatedAt, &f.ArchivedAt,
		)
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Face{}, domain.ErrNotFound
		}
		return domain.Face{}, fmt.Errorf("get face: %w", err)
	}
	return f, nil
}

func (s *InventoryStore) UpdateFace(ctx context.Context, orgID, faceID uuid.UUID, version int, code string, faceType domain.FaceType, facing *string, widthM, heightM float64, illumination *string, rateKES int64, monthlyImp *int64, impSource *string, impDate *time.Time) (domain.Face, error) {
	var f domain.Face
	err := s.db.WithTenantTx(ctx, orgID, func(ctx context.Context, tx pgx.Tx) error {
		err := tx.QueryRow(ctx,
			`UPDATE faces
			 SET code = $2, type = $3, facing = $4, width_m = $5, height_m = $6,
			     illumination = $7, rate_kes = $8, monthly_impressions = $9,
			     impressions_source = $10, impressions_date = $11, version = version + 1
			 WHERE id = $1 AND archived_at IS NULL AND version = $12
			 RETURNING id, org_id, site_id, code, type, facing, width_m, height_m,
			           illumination, rate_kes, monthly_impressions, impressions_source,
			           impressions_date, version, created_at, archived_at`,
			faceID, code, faceType, facing, widthM, heightM, illumination, rateKES, monthlyImp, impSource, impDate, version,
		).Scan(
			&f.ID, &f.OrgID, &f.SiteID, &f.Code, &f.Type, &f.Facing,
			&f.WidthM, &f.HeightM, &f.Illumination, &f.RateKES,
			&f.MonthlyImpressions, &f.ImpressionsSource, &f.ImpressionsDate,
			&f.Version, &f.CreatedAt, &f.ArchivedAt,
		)
		if errors.Is(err, pgx.ErrNoRows) {
			var exists bool
			if qErr := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM faces WHERE id = $1 AND archived_at IS NULL)`, faceID).Scan(&exists); qErr != nil {
				return qErr
			}
			if exists {
				return domain.ErrVersionConflict
			}
			return domain.ErrNotFound
		}
		return err
	})
	if err != nil {
		return domain.Face{}, mapInventoryPGError(err)
	}
	return f, nil
}
