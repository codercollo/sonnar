package service

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/codercollo/sonnar/backend/internal/domain"
	"github.com/google/uuid"
)

type InventoryRepo interface {
	CreateSite(ctx context.Context, site domain.Site) (domain.Site, error)
	ListSites(ctx context.Context, orgID uuid.UUID, filter domain.SiteFilter) ([]domain.Site, error)
	GetSite(ctx context.Context, orgID, siteID uuid.UUID) (domain.Site, error)
	UpdateSite(ctx context.Context, orgID, siteID uuid.UUID, version int, name string, lon, lat float64, address *string) (domain.Site, error)
	ArchiveSite(ctx context.Context, orgID, siteID uuid.UUID) error
	CreateFace(ctx context.Context, face domain.Face) (domain.Face, error)
	ListFacesBySite(ctx context.Context, orgID, siteID uuid.UUID) ([]domain.Face, error)
	GetFace(ctx context.Context, orgID, faceID uuid.UUID) (domain.Face, error)
	UpdateFace(ctx context.Context, orgID, faceID uuid.UUID, version int, code string, faceType domain.FaceType, facing *string, widthM, heightM float64, illumination *string, rateKES int64, monthlyImp *int64, impSource *string, impDate *time.Time) (domain.Face, error)
}

type InventoryService struct {
	repo InventoryRepo
}

func NewInventoryService(repo InventoryRepo) *InventoryService {
	return &InventoryService{repo: repo}
}

type CreateSiteInput struct {
	Name      string
	Longitude float64
	Latitude  float64
	Address   *string
}

func (s *InventoryService) CreateSite(ctx context.Context, orgID uuid.UUID, in CreateSiteInput) (domain.Site, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" || !validCoords(in.Longitude, in.Latitude) {
		return domain.Site{}, domain.ErrValidation
	}
	return s.repo.CreateSite(ctx, domain.Site{
		ID:        uuid.New(),
		OrgID:     orgID,
		Name:      name,
		Longitude: in.Longitude,
		Latitude:  in.Latitude,
		Address:   in.Address,
	})
}

type SiteFilter struct {
	BBoxMinLon *float64
	BBoxMinLat *float64
	BBoxMaxLon *float64
	BBoxMaxLat *float64
	NearLon    *float64
	NearLat    *float64
	RadiusM    *float64
}

func (s *InventoryService) ListSites(ctx context.Context, orgID uuid.UUID, filter domain.SiteFilter) ([]domain.Site, error) {
	return s.repo.ListSites(ctx, orgID, filter)
}

type UpdateSiteInput struct {
	Version   int
	Name      *string
	Longitude *float64
	Latitude  *float64
	Address   *string
}

func (s *InventoryService) GetSite(ctx context.Context, orgID, siteID uuid.UUID) (domain.Site, error) {
	if orgID == uuid.Nil || siteID == uuid.Nil {
		return domain.Site{}, domain.ErrValidation
	}
	return s.repo.GetSite(ctx, orgID, siteID)
}

func (s *InventoryService) UpdateSite(ctx context.Context, orgID, siteID uuid.UUID, in UpdateSiteInput) (domain.Site, error) {
	if in.Version <= 0 {
		return domain.Site{}, domain.ErrValidation
	}
	cur, err := s.repo.GetSite(ctx, orgID, siteID)
	if err != nil {
		return domain.Site{}, err
	}

	name := cur.Name
	if in.Name != nil {
		name = strings.TrimSpace(*in.Name)
		if name == "" {
			return domain.Site{}, domain.ErrValidation
		}
	}
	lon := cur.Longitude
	if in.Longitude != nil {
		lon = *in.Longitude
	}
	lat := cur.Latitude
	if in.Latitude != nil {
		lat = *in.Latitude
	}
	if !validCoords(lon, lat) {
		return domain.Site{}, domain.ErrValidation
	}
	addr := cur.Address
	if in.Address != nil {
		addr = in.Address
	}

	return s.repo.UpdateSite(ctx, orgID, siteID, in.Version, name, lon, lat, addr)
}

func (s *InventoryService) DeleteSite(ctx context.Context, orgID, siteID uuid.UUID) error {
	return s.repo.ArchiveSite(ctx, orgID, siteID)
}

type CreateFaceInput struct {
	SiteID             uuid.UUID
	Code               string
	Type               domain.FaceType
	Facing             *string
	WidthM             float64
	HeightM            float64
	Illumination       *string
	RateKES            int64
	MonthlyImpressions *int64
	ImpressionsSource  *string
	ImpressionsDate    *time.Time
}

func (s *InventoryService) CreateFace(ctx context.Context, orgID uuid.UUID, in CreateFaceInput) (domain.Face, error) {
	code := strings.TrimSpace(in.Code)
	if in.SiteID == uuid.Nil || code == "" || !in.Type.Valid() || in.WidthM <= 0 || in.HeightM <= 0 || in.RateKES < 0 {
		return domain.Face{}, domain.ErrValidation
	}
	if !validImpressionsTriple(in.MonthlyImpressions, in.ImpressionsSource, in.ImpressionsDate) {
		return domain.Face{}, domain.ErrValidation
	}
	return s.repo.CreateFace(ctx, domain.Face{
		ID:                 uuid.New(),
		OrgID:              orgID,
		SiteID:             in.SiteID,
		Code:               code,
		Type:               in.Type,
		Facing:             in.Facing,
		WidthM:             in.WidthM,
		HeightM:            in.HeightM,
		Illumination:       in.Illumination,
		RateKES:            in.RateKES,
		MonthlyImpressions: in.MonthlyImpressions,
		ImpressionsSource:  in.ImpressionsSource,
		ImpressionsDate:    in.ImpressionsDate,
	})
}

func (s *InventoryService) ListFacesBySite(ctx context.Context, orgID, siteID uuid.UUID) ([]domain.Face, error) {
	return s.repo.ListFacesBySite(ctx, orgID, siteID)
}

type UpdateFaceInput struct {
	Version            int
	Code               *string
	Type               *domain.FaceType
	Facing             *string
	WidthM             *float64
	HeightM            *float64
	Illumination       *string
	RateKES            *int64
	MonthlyImpressions *int64
	ImpressionsSource  *string
	ImpressionsDate    *time.Time
}

func (s *InventoryService) UpdateFace(ctx context.Context, orgID, faceID uuid.UUID, in UpdateFaceInput) (domain.Face, error) {
	if in.Version <= 0 {
		return domain.Face{}, domain.ErrValidation
	}
	cur, err := s.repo.GetFace(ctx, orgID, faceID)
	if err != nil {
		return domain.Face{}, err
	}

	code := cur.Code
	if in.Code != nil {
		code = strings.TrimSpace(*in.Code)
		if code == "" {
			return domain.Face{}, domain.ErrValidation
		}
	}
	faceType := cur.Type
	if in.Type != nil {
		faceType = *in.Type
		if !faceType.Valid() {
			return domain.Face{}, domain.ErrValidation
		}
	}
	widthM := cur.WidthM
	if in.WidthM != nil {
		widthM = *in.WidthM
	}
	heightM := cur.HeightM
	if in.HeightM != nil {
		heightM = *in.HeightM
	}
	rateKES := cur.RateKES
	if in.RateKES != nil {
		rateKES = *in.RateKES
	}
	if widthM <= 0 || heightM <= 0 || rateKES < 0 {
		return domain.Face{}, domain.ErrValidation
	}

	facing := cur.Facing
	if in.Facing != nil {
		facing = in.Facing
	}
	illum := cur.Illumination
	if in.Illumination != nil {
		illum = in.Illumination
	}
	monthlyImp := cur.MonthlyImpressions
	if in.MonthlyImpressions != nil {
		monthlyImp = in.MonthlyImpressions
	}
	impSource := cur.ImpressionsSource
	if in.ImpressionsSource != nil {
		impSource = in.ImpressionsSource
	}
	impDate := cur.ImpressionsDate
	if in.ImpressionsDate != nil {
		impDate = in.ImpressionsDate
	}
	if !validImpressionsTriple(monthlyImp, impSource, impDate) {
		return domain.Face{}, domain.ErrValidation
	}

	return s.repo.UpdateFace(ctx, orgID, faceID, in.Version, code, faceType, facing, widthM, heightM, illum, rateKES, monthlyImp, impSource, impDate)
}

type ImportRowError struct {
	Row     int    `json:"row"`
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ImportSitesResult struct {
	TotalRows int              `json:"total_rows"`
	Imported  int              `json:"imported"`
	Errors    []ImportRowError `json:"errors"`
}

// Expected CSV columns:
// site_name,longitude,latitude,address,face_code,face_type,width_m,height_m,rate_kes
func (s *InventoryService) ImportSitesCSV(ctx context.Context, orgID uuid.UUID, raw []byte, dryRun bool) (ImportSitesResult, error) {
	reader := csv.NewReader(bytes.NewReader(raw))
	reader.TrimLeadingSpace = true

	header, err := reader.Read()
	if err != nil {
		return ImportSitesResult{}, domain.ErrValidation
	}
	colIdx := make(map[string]int, len(header))
	for i, h := range header {
		colIdx[strings.ToLower(strings.TrimSpace(h))] = i
	}
	for _, reqCol := range []string{"site_name", "longitude", "latitude"} {
		if _, ok := colIdx[reqCol]; !ok {
			return ImportSitesResult{}, domain.ErrValidation
		}
	}

	type parsedRow struct {
		rowNum int
		site   CreateSiteInput
		face   *CreateFaceInput
	}

	var (
		res    ImportSitesResult
		parsed []parsedRow
		rowNum = 1
	)

	for {
		rec, err := reader.Read()
		if err == io.EOF {
			break
		}
		rowNum++
		if err != nil {
			res.Errors = append(res.Errors, ImportRowError{Row: rowNum, Field: "csv", Message: err.Error()})
			continue
		}
		res.TotalRows++

		siteName := strings.TrimSpace(cell(rec, colIdx, "site_name"))
		lonStr := strings.TrimSpace(cell(rec, colIdx, "longitude"))
		latStr := strings.TrimSpace(cell(rec, colIdx, "latitude"))
		addrStr := strings.TrimSpace(cell(rec, colIdx, "address"))

		var rowErrs []ImportRowError
		if siteName == "" {
			rowErrs = append(rowErrs, ImportRowError{Row: rowNum, Field: "site_name", Message: "required"})
		}
		lon, lonErr := strconv.ParseFloat(lonStr, 64)
		lat, latErr := strconv.ParseFloat(latStr, 64)
		if lonErr != nil || latErr != nil || !validCoords(lon, lat) {
			rowErrs = append(rowErrs, ImportRowError{Row: rowNum, Field: "coordinates", Message: "invalid longitude/latitude"})
		}

		var addr *string
		if addrStr != "" {
			addr = &addrStr
		}

		var faceIn *CreateFaceInput
		faceCode := strings.TrimSpace(cell(rec, colIdx, "face_code"))
		faceTypeStr := strings.TrimSpace(cell(rec, colIdx, "face_type"))
		if faceCode != "" || faceTypeStr != "" {
			ft := domain.FaceType(faceTypeStr)
			if faceCode == "" || !ft.Valid() {
				rowErrs = append(rowErrs, ImportRowError{Row: rowNum, Field: "face_type", Message: "code and valid type (billboard|wall_wrap) required"})
			}
			w, wErr := strconv.ParseFloat(strings.TrimSpace(cell(rec, colIdx, "width_m")), 64)
			h, hErr := strconv.ParseFloat(strings.TrimSpace(cell(rec, colIdx, "height_m")), 64)
			if wErr != nil || hErr != nil || w <= 0 || h <= 0 {
				rowErrs = append(rowErrs, ImportRowError{Row: rowNum, Field: "dimensions", Message: "width_m and height_m must be > 0"})
			}
			rate, rErr := strconv.ParseInt(strings.TrimSpace(cell(rec, colIdx, "rate_kes")), 10, 64)
			if rErr != nil || rate < 0 {
				rowErrs = append(rowErrs, ImportRowError{Row: rowNum, Field: "rate_kes", Message: "must be integer >= 0"})
			}
			if len(rowErrs) == 0 {
				faceIn = &CreateFaceInput{
					Code:    faceCode,
					Type:    ft,
					WidthM:  w,
					HeightM: h,
					RateKES: rate,
				}
			}
		}

		if len(rowErrs) > 0 {
			res.Errors = append(res.Errors, rowErrs...)
			continue
		}

		parsed = append(parsed, parsedRow{
			rowNum: rowNum,
			site: CreateSiteInput{
				Name:      siteName,
				Longitude: lon,
				Latitude:  lat,
				Address:   addr,
			},
			face: faceIn,
		})
	}

	if dryRun || len(res.Errors) > 0 {
		return res, nil
	}

	siteByKey := make(map[string]uuid.UUID)
	for _, p := range parsed {
		key := fmt.Sprintf("%s|%.6f|%.6f", p.site.Name, p.site.Longitude, p.site.Latitude)
		siteID, ok := siteByKey[key]
		if !ok {
			created, err := s.CreateSite(ctx, orgID, p.site)
			if err != nil {
				res.Errors = append(res.Errors, ImportRowError{Row: p.rowNum, Field: "site", Message: err.Error()})
				continue
			}
			siteID = created.ID
			siteByKey[key] = siteID
			res.Imported++
		}
		if p.face != nil {
			fi := *p.face
			fi.SiteID = siteID
			if _, err := s.CreateFace(ctx, orgID, fi); err != nil {
				res.Errors = append(res.Errors, ImportRowError{Row: p.rowNum, Field: "face", Message: err.Error()})
				continue
			}
		}
	}

	return res, nil
}

func cell(rec []string, idx map[string]int, col string) string {
	i, ok := idx[col]
	if !ok || i < 0 || i >= len(rec) {
		return ""
	}
	return rec[i]
}

func validCoords(lon, lat float64) bool {
	return lon >= -180 && lon <= 180 && lat >= -90 && lat <= 90
}

func validImpressionsTriple(imp *int64, src *string, date *time.Time) bool {
	count := 0
	if imp != nil {
		count++
	}
	if src != nil && strings.TrimSpace(*src) != "" {
		count++
	}
	if date != nil {
		count++
	}
	return count == 0 || (count == 3 && *imp >= 0)
}
