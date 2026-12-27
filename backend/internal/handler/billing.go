package handler

import (
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/codercollo/sonnar/backend/internal/domain"
	"github.com/codercollo/sonnar/backend/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type BillingHandler struct {
	svc *service.BillingService
}

func NewBillingHandler(svc *service.BillingService) *BillingHandler {
	return &BillingHandler{svc: svc}
}

type payInvoiceRequest struct {
	Phone string `json:"phone"`
}

func (h *BillingHandler) PayInvoice(w http.ResponseWriter, r *http.Request) {
	orgID, ok := domain.OrgIDFromContext(r.Context())
	if !ok {
		MapDomainError(w, service.ErrBillingUnavailable)
		return
	}
	invoiceID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		WriteError(w, http.StatusBadRequest, "invalid_id", "invalid invoice id", nil)
		return
	}
	idempotencyKey := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if idempotencyKey == "" {
		WriteError(w, http.StatusBadRequest, "missing_idempotency_key", "Idempotency-Key header is required", nil)
		return
	}

	var req payInvoiceRequest
	if err := decodeJSON(r, &req); err != nil {
		MapDomainError(w, err)
		return
	}

	attempt, err := h.svc.InitiateInvoicePayment(r.Context(), orgID, invoiceID, idempotencyKey, req.Phone)
	if err != nil {
		MapDomainError(w, err)
		return
	}
	WriteJSON(w, http.StatusAccepted, attempt)
}

func (h *BillingHandler) ExportInvoiceLines(w http.ResponseWriter, r *http.Request) {
	orgID, ok := domain.OrgIDFromContext(r.Context())
	if !ok {
		MapDomainError(w, service.ErrBillingUnavailable)
		return
	}
	invoiceID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		WriteError(w, http.StatusBadRequest, "invalid_id", "invalid invoice id", nil)
		return
	}

	lines, err := h.svc.GetInvoiceLines(r.Context(), orgID, invoiceID)
	if err != nil {
		MapDomainError(w, err)
		return
	}

	if strings.EqualFold(r.URL.Query().Get("format"), "csv") {
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"invoice-%s-lines.csv\"", invoiceID))
		cw := csv.NewWriter(w)
		_ = cw.Write([]string{"face_id", "face_code", "active_days", "had_booking", "had_proof"})
		for _, l := range lines {
			_ = cw.Write([]string{
				l.FaceID.String(),
				l.FaceCode,
				strconv.Itoa(l.ActiveDays),
				strconv.FormatBool(l.HadBooking),
				strconv.FormatBool(l.HadProof),
			})
		}
		cw.Flush()
		return
	}
	WriteJSON(w, http.StatusOK, lines)
}

func (h *BillingHandler) PayHeroWebhook(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		WriteError(w, http.StatusBadRequest, "invalid_body", "unable to read payload", nil)
		return
	}
	if err := h.svc.HandlePayHeroCallback(r.Context(), body); err != nil {
		MapDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusOK)
}
