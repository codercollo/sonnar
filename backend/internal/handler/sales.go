package handler

import (
	"net/http"
	"strings"
	"time"

	"github.com/codercollo/sonnar/backend/internal/domain"
	"github.com/codercollo/sonnar/backend/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type SalesHandler struct {
	svc *service.SalesService
}

func NewSalesHandler(svc *service.SalesService) *SalesHandler {
	return &SalesHandler{svc: svc}
}

func (h *SalesHandler) CreateClient(w http.ResponseWriter, r *http.Request) {
	orgID, ok := domain.OrgIDFromContext(r.Context())
	if !ok {
		MapDomainError(w, domain.ErrUnauthorized)
		return
	}
	var body struct {
		Name  string  `json:"name"`
		Phone *string `json:"phone"`
		Email *string `json:"email"`
	}
	if err := decodeJSON(r, &body); err != nil {
		MapDomainError(w, domain.ErrValidation)
		return
	}
	client, err := h.svc.CreateClient(r.Context(), domain.Client{
		OrgID: orgID,
		Name:  body.Name,
		Phone: body.Phone,
		Email: body.Email,
	})
	if err != nil {
		MapDomainError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, client)
}

func (h *SalesHandler) ListClients(w http.ResponseWriter, r *http.Request) {
	orgID, ok := domain.OrgIDFromContext(r.Context())
	if !ok {
		MapDomainError(w, domain.ErrUnauthorized)
		return
	}
	clients, err := h.svc.ListClients(r.Context(), orgID)
	if err != nil {
		MapDomainError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{"clients": clients})
}

func (h *SalesHandler) CreateBooking(w http.ResponseWriter, r *http.Request) {
	orgID, ok := domain.OrgIDFromContext(r.Context())
	if !ok {
		MapDomainError(w, domain.ErrUnauthorized)
		return
	}
	userID, ok := domain.UserIDFromContext(r.Context())
	if !ok {
		MapDomainError(w, domain.ErrUnauthorized)
		return
	}
	var body struct {
		FaceID        uuid.UUID            `json:"face_id"`
		ClientID      uuid.UUID            `json:"client_id"`
		ProposalID    *uuid.UUID           `json:"proposal_id"`
		Status        domain.BookingStatus `json:"status"`
		PeriodStart   string               `json:"period_start"` // YYYY-MM-DD
		PeriodEnd     string               `json:"period_end"`   // YYYY-MM-DD
		HoldExpiresAt *time.Time           `json:"hold_expires_at"`
		AmountKES     int64                `json:"amount_kes"`
	}
	if err := decodeJSON(r, &body); err != nil {
		MapDomainError(w, domain.ErrValidation)
		return
	}
	start, err1 := time.Parse("2006-01-02", strings.TrimSpace(body.PeriodStart))
	end, err2 := time.Parse("2006-01-02", strings.TrimSpace(body.PeriodEnd))
	if err1 != nil || err2 != nil {
		MapDomainError(w, domain.ErrInvalidPeriod)
		return
	}
	booking, err := h.svc.CreateBooking(r.Context(), domain.Booking{
		OrgID:         orgID,
		FaceID:        body.FaceID,
		ClientID:      body.ClientID,
		ProposalID:    body.ProposalID,
		Status:        body.Status,
		PeriodStart:   start.UTC(),
		PeriodEnd:     end.UTC(),
		HoldExpiresAt: body.HoldExpiresAt,
		AmountKES:     body.AmountKES,
		CreatedBy:     userID,
	})
	if err != nil {
		MapDomainError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, booking)
}

func (h *SalesHandler) ListBookings(w http.ResponseWriter, r *http.Request) {
	orgID, ok := domain.OrgIDFromContext(r.Context())
	if !ok {
		MapDomainError(w, domain.ErrUnauthorized)
		return
	}
	bookings, err := h.svc.ListBookings(r.Context(), orgID)
	if err != nil {
		MapDomainError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{"bookings": bookings})
}

func (h *SalesHandler) ConfirmBooking(w http.ResponseWriter, r *http.Request) {
	h.transitionBooking(w, r, true)
}

func (h *SalesHandler) CancelBooking(w http.ResponseWriter, r *http.Request) {
	h.transitionBooking(w, r, false)
}

func (h *SalesHandler) transitionBooking(w http.ResponseWriter, r *http.Request, confirm bool) {
	orgID, ok := domain.OrgIDFromContext(r.Context())
	if !ok {
		MapDomainError(w, domain.ErrUnauthorized)
		return
	}
	bookingID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		MapDomainError(w, domain.ErrValidation)
		return
	}
	var body struct {
		Version int `json:"version"`
	}
	if err := decodeJSON(r, &body); err != nil {
		MapDomainError(w, domain.ErrValidation)
		return
	}
	var (
		booking domain.Booking
		svcErr  error
	)
	if confirm {
		booking, svcErr = h.svc.ConfirmBooking(r.Context(), orgID, bookingID, body.Version)
	} else {
		booking, svcErr = h.svc.CancelBooking(r.Context(), orgID, bookingID, body.Version)
	}
	if svcErr != nil {
		MapDomainError(w, svcErr)
		return
	}
	WriteJSON(w, http.StatusOK, booking)
}

func (h *SalesHandler) Availability(w http.ResponseWriter, r *http.Request) {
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
	q := r.URL.Query()
	from, err1 := time.Parse("2006-01-02", q.Get("from"))
	to, err2 := time.Parse("2006-01-02", q.Get("to"))
	if err1 != nil || err2 != nil {
		MapDomainError(w, domain.ErrInvalidPeriod)
		return
	}
	bookings, err := h.svc.ListAvailability(r.Context(), orgID, faceID, from.UTC(), to.UTC())
	if err != nil {
		MapDomainError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{"conflicts": bookings})
}

func (h *SalesHandler) SubmitProof(w http.ResponseWriter, r *http.Request) {
	orgID, ok := domain.OrgIDFromContext(r.Context())
	if !ok {
		MapDomainError(w, domain.ErrUnauthorized)
		return
	}
	userID, ok := domain.UserIDFromContext(r.Context())
	if !ok {
		MapDomainError(w, domain.ErrUnauthorized)
		return
	}
	bookingID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		MapDomainError(w, domain.ErrValidation)
		return
	}
	var body struct {
		FaceID     uuid.UUID `json:"face_id"`
		ClientUUID uuid.UUID `json:"client_uuid"`
		ObjectKey  string    `json:"object_key"`
		CapturedAt time.Time `json:"captured_at"`
		Latitude   float64   `json:"lat"`
		Longitude  float64   `json:"lon"`
		AccuracyM  float64   `json:"accuracy_m"`
		DistanceM  float64   `json:"distance_m"`
		Flagged    bool      `json:"flagged"`
	}
	if err := decodeJSON(r, &body); err != nil {
		MapDomainError(w, domain.ErrValidation)
		return
	}
	proof, err := h.svc.SubmitProof(r.Context(), domain.Proof{
		OrgID:       orgID,
		BookingID:   bookingID,
		FaceID:      body.FaceID,
		ClientUUID:  body.ClientUUID,
		ObjectKey:   body.ObjectKey,
		CapturedAt:  body.CapturedAt.UTC(),
		Latitude:    body.Latitude,
		Longitude:   body.Longitude,
		AccuracyM:   body.AccuracyM,
		DistanceM:   body.DistanceM,
		Flagged:     body.Flagged,
		SubmittedBy: userID,
	})
	if err != nil {
		MapDomainError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, proof)
}

func (h *SalesHandler) GetSharedProposal(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	if slug == "" {
		MapDomainError(w, domain.ErrNotFound)
		return
	}

	proposal, err := h.svc.GetSharedProposal(r.Context(), slug)
	if err != nil {
		MapDomainError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, proposal)
}

func (h *SalesHandler) CreateUploadURL(w http.ResponseWriter, r *http.Request) {
	orgID, ok := domain.OrgIDFromContext(r.Context())
	if !ok {
		MapDomainError(w, domain.ErrUnauthorized)
		return
	}

	var body struct {
		Filename    string `json:"filename"`
		ContentType string `json:"content_type"`
	}
	if err := decodeJSON(r, &body); err != nil || body.Filename == "" {
		MapDomainError(w, domain.ErrValidation)
		return
	}

	upload, err := h.svc.CreateUploadURL(r.Context(), orgID, body.Filename, body.ContentType)
	if err != nil {
		MapDomainError(w, err)
		return
	}

	WriteJSON(w, http.StatusCreated, upload)
}

func (h *SalesHandler) ListProposals(w http.ResponseWriter, r *http.Request) {
	orgID, ok := domain.OrgIDFromContext(r.Context())
	if !ok {
		MapDomainError(w, domain.ErrUnauthorized)
		return
	}
	items, err := h.svc.ListProposals(r.Context(), orgID)
	if err != nil {
		MapDomainError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, items)
}

func (h *SalesHandler) CreateProposal(w http.ResponseWriter, r *http.Request) {
	orgID, ok := domain.OrgIDFromContext(r.Context())
	if !ok {
		MapDomainError(w, domain.ErrUnauthorized)
		return
	}
	userID, ok := domain.UserIDFromContext(r.Context())
	if !ok {
		MapDomainError(w, domain.ErrUnauthorized)
		return
	}
	var p domain.Proposal
	if err := decodeJSON(r, &p); err != nil {
		MapDomainError(w, domain.ErrValidation)
		return
	}
	p.OrgID = orgID
	p.CreatedBy = userID
	created, err := h.svc.CreateProposal(r.Context(), p)
	if err != nil {
		MapDomainError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, created)
}

func (h *SalesHandler) RevokeProposal(w http.ResponseWriter, r *http.Request) {
	orgID, ok := domain.OrgIDFromContext(r.Context())
	if !ok {
		MapDomainError(w, domain.ErrUnauthorized)
		return
	}
	proposalID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		MapDomainError(w, domain.ErrValidation)
		return
	}
	if err := h.svc.RevokeProposal(r.Context(), orgID, proposalID); err != nil {
		MapDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *SalesHandler) ListProofs(w http.ResponseWriter, r *http.Request) {
	orgID, ok := domain.OrgIDFromContext(r.Context())
	if !ok {
		MapDomainError(w, domain.ErrUnauthorized)
		return
	}
	status := domain.ProofStatus(r.URL.Query().Get("status"))
	proofs, err := h.svc.ListProofs(r.Context(), orgID, status)
	if err != nil {
		MapDomainError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, proofs)
}

func (h *SalesHandler) ReviewProof(w http.ResponseWriter, r *http.Request) {
	orgID, ok := domain.OrgIDFromContext(r.Context())
	if !ok {
		MapDomainError(w, domain.ErrUnauthorized)
		return
	}
	reviewerID, ok := domain.UserIDFromContext(r.Context())
	if !ok {
		MapDomainError(w, domain.ErrUnauthorized)
		return
	}
	proofID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		MapDomainError(w, domain.ErrValidation)
		return
	}
	var body struct {
		Version int                `json:"version"`
		Status  domain.ProofStatus `json:"status"`
	}
	if err := decodeJSON(r, &body); err != nil {
		MapDomainError(w, domain.ErrValidation)
		return
	}
	proof, err := h.svc.ReviewProof(r.Context(), orgID, proofID, body.Version, reviewerID, body.Status)
	if err != nil {
		MapDomainError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, proof)
}
