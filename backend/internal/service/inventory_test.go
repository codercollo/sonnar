package service_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/codercollo/sonnar/backend/internal/db"
	"github.com/codercollo/sonnar/backend/internal/domain"
	"github.com/codercollo/sonnar/backend/internal/service"
	"github.com/codercollo/sonnar/backend/internal/store"
	"github.com/google/uuid"
)

type noopInventoryRepo struct{}

func (noopInventoryRepo) CreateSite(context.Context, domain.Site) (domain.Site, error) {
	return domain.Site{}, nil
}
func (noopInventoryRepo) ListSites(context.Context, uuid.UUID, domain.SiteFilter) ([]domain.Site, error) {
	return nil, nil
}
func (noopInventoryRepo) GetSite(context.Context, uuid.UUID, uuid.UUID) (domain.Site, error) {
	return domain.Site{}, domain.ErrNotFound
}
func (noopInventoryRepo) UpdateSite(context.Context, uuid.UUID, uuid.UUID, int, string, float64, float64, *string) (domain.Site, error) {
	return domain.Site{}, domain.ErrNotFound
}
func (noopInventoryRepo) ArchiveSite(context.Context, uuid.UUID, uuid.UUID) error {
	return domain.ErrNotFound
}
func (noopInventoryRepo) CreateFace(context.Context, domain.Face) (domain.Face, error) {
	return domain.Face{}, nil
}
func (noopInventoryRepo) ListFacesBySite(context.Context, uuid.UUID, uuid.UUID) ([]domain.Face, error) {
	return nil, nil
}
func (noopInventoryRepo) GetFace(context.Context, uuid.UUID, uuid.UUID) (domain.Face, error) {
	return domain.Face{}, domain.ErrNotFound
}
func (noopInventoryRepo) UpdateFace(context.Context, uuid.UUID, uuid.UUID, int, string, domain.FaceType, *string, float64, float64, *string, int64, *int64, *string, *time.Time) (domain.Face, error) {
	return domain.Face{}, domain.ErrNotFound
}

func TestInventoryValidationAndCSVPreview(t *testing.T) {
	ctx := context.Background()
	svc := service.NewInventoryService(noopInventoryRepo{})
	orgID := uuid.New()

	// Out-of-range coordinates
	if _, err := svc.CreateSite(ctx, orgID, service.CreateSiteInput{
		Name:      "Mombasa Rd",
		Longitude: 200,
		Latitude:  -1.3,
	}); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("bad coords err = %v, want ErrValidation", err)
	}

	// Invalid face type
	if _, err := svc.CreateFace(ctx, orgID, service.CreateFaceInput{
		SiteID:  uuid.New(),
		Code:    "F1",
		Type:    domain.FaceType("led_screen"),
		WidthM:  12,
		HeightM: 6,
		RateKES: 150000,
	}); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("bad face type err = %v, want ErrValidation", err)
	}

	// Incomplete impressions triple (source without impressions/date)
	src := "geopath"
	if _, err := svc.CreateFace(ctx, orgID, service.CreateFaceInput{
		SiteID:            uuid.New(),
		Code:              "F2",
		Type:              domain.FaceTypeBillboard,
		WidthM:            12,
		HeightM:           6,
		RateKES:           150000,
		ImpressionsSource: &src,
	}); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("incomplete impressions err = %v, want ErrValidation", err)
	}

	// CSV dry-run preview with mixed valid/invalid rows
	csvPayload := []byte(
		"site_name,longitude,latitude,address,face_code,face_type,width_m,height_m,rate_kes\n" +
			"Uhuru Hwy,36.8219,-1.2921,Nairobi,UH-A,billboard,12,6,200000\n" +
			",999,-1.2921,Bad,BAD-1,invalid_type,0,6,-5\n",
	)
	res, err := svc.ImportSitesCSV(ctx, orgID, csvPayload, true)
	if err != nil {
		t.Fatalf("dry-run import err = %v", err)
	}
	if res.TotalRows != 2 || res.Imported != 0 || len(res.Errors) == 0 {
		t.Fatalf("unexpected dry-run result: %+v", res)
	}
}

func TestInventoryTenantIsolationAndOptimisticLock(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := db.Open(ctx, dsn, 8)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer pool.Close()

	seeds, err := db.SeedMockData(ctx, pool)
	if err != nil {
		t.Fatalf("seed mock data: %v", err)
	}

	svc := service.NewInventoryService(store.NewInventoryStore(pool))

	addr := "Ngong Rd"
	site, err := svc.CreateSite(ctx, seeds.OrgA, service.CreateSiteInput{
		Name:      "Junction Approach " + uuid.NewString()[:6],
		Longitude: 36.764,
		Latitude:  -1.299,
		Address:   &addr,
	})
	if err != nil {
		t.Fatalf("create site: %v", err)
	}

	// Cross-tenant read must return ErrNotFound under RLS
	if _, err := svc.GetSite(ctx, seeds.OrgB, site.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("cross-tenant GetSite err = %v, want ErrNotFound", err)
	}

	// Create face on org_a site
	face, err := svc.CreateFace(ctx, seeds.OrgA, service.CreateFaceInput{
		SiteID:  site.ID,
		Code:    "JA-N-" + uuid.NewString()[:4],
		Type:    domain.FaceTypeBillboard,
		WidthM:  12,
		HeightM: 6,
		RateKES: 250000,
	})
	if err != nil {
		t.Fatalf("create face: %v", err)
	}

	// Stale version update must return ErrVersionConflict (409)
	newCode := "JA-N-UPD-" + uuid.NewString()[:6]
	if _, err := svc.UpdateFace(ctx, seeds.OrgA, face.ID, service.UpdateFaceInput{
		Version: face.Version + 99,
		Code:    &newCode,
	}); !errors.Is(err, domain.ErrVersionConflict) {
		t.Fatalf("stale UpdateFace err = %v, want ErrVersionConflict", err)
	}

	// Valid update bumps version
	updated, err := svc.UpdateFace(ctx, seeds.OrgA, face.ID, service.UpdateFaceInput{
		Version: face.Version,
		Code:    &newCode,
	})
	if err != nil {
		t.Fatalf("UpdateFace err = %v", err)
	}
	if updated.Version != face.Version+1 {
		t.Fatalf("version = %d, want %d", updated.Version, face.Version+1)
	}

	// Soft-archive site and verify subsequent GetSite returns ErrNotFound
	if err := svc.DeleteSite(ctx, seeds.OrgA, site.ID); err != nil {
		t.Fatalf("DeleteSite err = %v", err)
	}
	if _, err := svc.GetSite(ctx, seeds.OrgA, site.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("archived GetSite err = %v, want ErrNotFound", err)
	}
}
