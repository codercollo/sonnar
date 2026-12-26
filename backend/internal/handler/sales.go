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
