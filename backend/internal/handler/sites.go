package handler

import (
	"io"
	"net/http"
	"time"

	"github.com/codercollo/sonnar/backend/internal/domain"
	"github.com/codercollo/sonnar/backend/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type SitesHandler struct {
	svc *service.InventoryService
}

func NewSitesHandler(svc *service.InventoryService) *SitesHandler {
	return &SitesHandler{svc: svc}
}

func (h *SitesHandler) CreateSite(w http.ResponseWriter, r *http.Request) {
	orgID, ok := domain.OrgIDFromContext(r.Context())
	if !ok {
		MapDomainError(w, domain.ErrUnauthorized)
		return
	}
	var body struct {
		Name      string  `json:"name"`
		Longitude float64 `json:"longitude"`
		Latitude  float64 `json:"latitude"`
		Address   *string `json:"address"`
	}
	if err := decodeJSON(r, &body); err != nil {
		MapDomainError(w, domain.ErrValidation)
		return
	}
	site, err := h.svc.CreateSite(r.Context(), orgID, service.CreateSiteInput{
		Name:      body.Name,
		Longitude: body.Longitude,
		Latitude:  body.Latitude,
		Address:   body.Address,
	})
	if err != nil {
		MapDomainError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, site)
}

func (h *SitesHandler) ListSites(w http.ResponseWriter, r *http.Request) {
	orgID, ok := domain.OrgIDFromContext(r.Context())
	if !ok {
		MapDomainError(w, domain.ErrUnauthorized)
		return
	}
	sites, err := h.svc.ListSites(r.Context(), orgID)
	if err != nil {
		MapDomainError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{"items": sites})
}

func (h *SitesHandler) GetSite(w http.ResponseWriter, r *http.Request) {
	orgID, ok := domain.OrgIDFromContext(r.Context())
	if !ok {
		MapDomainError(w, domain.ErrUnauthorized)
		return
	}
	siteID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		MapDomainError(w, domain.ErrValidation)
		return
	}
	site, err := h.svc.GetSite(r.Context(), orgID, siteID)
	if err != nil {
		MapDomainError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, site)
}

func (h *SitesHandler) CreateFace(w http.ResponseWriter, r *http.Request) {
	orgID, ok := domain.OrgIDFromContext(r.Context())
	if !ok {
		MapDomainError(w, domain.ErrUnauthorized)
		return
	}
	siteID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		MapDomainError(w, domain.ErrValidation)
		return
	}
	var body struct {
		Code               string          `json:"code"`
		Type               domain.FaceType `json:"type"`
		Facing             *string         `json:"facing"`
		WidthM             float64         `json:"width_m"`
		HeightM            float64         `json:"height_m"`
		Illumination       *string         `json:"illumination"`
		RateKES            int64           `json:"rate_kes"`
		MonthlyImpressions *int64          `json:"monthly_impressions"`
		ImpressionsSource  *string         `json:"impressions_source"`
		ImpressionsDate    *time.Time      `json:"impressions_date"`
	}
	if err := decodeJSON(r, &body); err != nil {
		MapDomainError(w, domain.ErrValidation)
		return
	}
	face, err := h.svc.CreateFace(r.Context(), orgID, service.CreateFaceInput{
		SiteID:             siteID,
		Code:               body.Code,
		Type:               body.Type,
		Facing:             body.Facing,
		WidthM:             body.WidthM,
		HeightM:            body.HeightM,
		Illumination:       body.Illumination,
		RateKES:            body.RateKES,
		MonthlyImpressions: body.MonthlyImpressions,
		ImpressionsSource:  body.ImpressionsSource,
		ImpressionsDate:    body.ImpressionsDate,
	})
	if err != nil {
		MapDomainError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, face)
}

func (h *SitesHandler) ListFaces(w http.ResponseWriter, r *http.Request) {
	orgID, ok := domain.OrgIDFromContext(r.Context())
	if !ok {
		MapDomainError(w, domain.ErrUnauthorized)
		return
	}
	siteID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		MapDomainError(w, domain.ErrValidation)
		return
	}
	faces, err := h.svc.ListFacesBySite(r.Context(), orgID, siteID)
	if err != nil {
		MapDomainError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{"items": faces})
}

func (h *SitesHandler) UpdateSite(w http.ResponseWriter, r *http.Request) {
	orgID, ok := domain.OrgIDFromContext(r.Context())
	if !ok {
		MapDomainError(w, domain.ErrUnauthorized)
		return
	}
	siteID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		MapDomainError(w, domain.ErrValidation)
		return
	}
	var body struct {
		Version   int      `json:"version"`
		Name      *string  `json:"name"`
		Longitude *float64 `json:"longitude"`
		Latitude  *float64 `json:"latitude"`
		Address   *string  `json:"address"`
	}
	if err := decodeJSON(r, &body); err != nil {
		MapDomainError(w, domain.ErrValidation)
		return
	}
	if body.Version <= 0 {
		MapDomainError(w, domain.ErrValidation)
		return
	}
	site, err := h.svc.UpdateSite(r.Context(), orgID, siteID, service.UpdateSiteInput{
		Version:   body.Version,
		Name:      body.Name,
		Longitude: body.Longitude,
		Latitude:  body.Latitude,
		Address:   body.Address,
	})
	if err != nil {
		MapDomainError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{"site": site})
}

func (h *SitesHandler) DeleteSite(w http.ResponseWriter, r *http.Request) {
	orgID, ok := domain.OrgIDFromContext(r.Context())
	if !ok {
		MapDomainError(w, domain.ErrUnauthorized)
		return
	}
	siteID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		MapDomainError(w, domain.ErrValidation)
		return
	}
	if err := h.svc.DeleteSite(r.Context(), orgID, siteID); err != nil {
		MapDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *SitesHandler) UpdateFace(w http.ResponseWriter, r *http.Request) {
	orgID, ok := domain.OrgIDFromContext(r.Context())
	if !ok {
		MapDomainError(w, domain.ErrUnauthorized)
		return
	}
	faceID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		MapDomainError(w, domain.ErrValidation)
		return
	}
	var body struct {
		Version            int              `json:"version"`
		Code               *string          `json:"code"`
		Type               *domain.FaceType `json:"type"`
		Facing             *string          `json:"facing"`
		WidthM             *float64         `json:"width_m"`
		HeightM            *float64         `json:"height_m"`
		Illumination       *string          `json:"illumination"`
		RateKES            *int64           `json:"rate_kes"`
		MonthlyImpressions *int64           `json:"monthly_impressions"`
		ImpressionsSource  *string          `json:"impressions_source"`
		ImpressionsDate    *time.Time       `json:"impressions_date"`
	}
	if err := decodeJSON(r, &body); err != nil {
		MapDomainError(w, domain.ErrValidation)
		return
	}
	if body.Version <= 0 {
		MapDomainError(w, domain.ErrValidation)
		return
	}
	face, err := h.svc.UpdateFace(r.Context(), orgID, faceID, service.UpdateFaceInput{
		Version:            body.Version,
		Code:               body.Code,
		Type:               body.Type,
		Facing:             body.Facing,
		WidthM:             body.WidthM,
		HeightM:            body.HeightM,
		Illumination:       body.Illumination,
		RateKES:            body.RateKES,
		MonthlyImpressions: body.MonthlyImpressions,
		ImpressionsSource:  body.ImpressionsSource,
		ImpressionsDate:    body.ImpressionsDate,
	})
	if err != nil {
		MapDomainError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{"face": face})
}

func (h *SitesHandler) ImportSites(w http.ResponseWriter, r *http.Request) {
	orgID, ok := domain.OrgIDFromContext(r.Context())
	if !ok {
		MapDomainError(w, domain.ErrUnauthorized)
		return
	}
	dryRun := r.URL.Query().Get("dry_run") == "true" || r.URL.Query().Get("dry_run") == "1"

	var csvData []byte
	contentType := r.Header.Get("Content-Type")
	switch {
	case contentType == "text/csv" || contentType == "text/plain":
		defer r.Body.Close()
		var err error
		csvData, err = io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil {
			MapDomainError(w, domain.ErrValidation)
			return
		}
	default:
		var body struct {
			CSV string `json:"csv"`
		}
		if err := decodeJSON(r, &body); err != nil || body.CSV == "" {
			MapDomainError(w, domain.ErrValidation)
			return
		}
		csvData = []byte(body.CSV)
	}

	res, err := h.svc.ImportSitesCSV(r.Context(), orgID, csvData, dryRun)
	if err != nil {
		MapDomainError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{"import": res})
}
