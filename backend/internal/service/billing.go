package service

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"time"

	"github.com/codercollo/sonnar/backend/internal/domain"
	"github.com/codercollo/sonnar/backend/internal/payhero"
	"github.com/codercollo/sonnar/backend/internal/store"
	"github.com/google/uuid"
)

type BillingService struct {
	store       *store.BillingStore
	payhero     *payhero.Client
	channelID   int64
	callbackURL string
	policy      domain.LadderPolicy
}

func NewBillingService(
	s *store.BillingStore,
	ph *payhero.Client,
	channelID int64,
	callbackURL string,
	policy domain.LadderPolicy,
) *BillingService {
	return &BillingService{
		store:       s,
		payhero:     ph,
		channelID:   channelID,
		callbackURL: callbackURL,
		policy:      policy,
	}
}

func (s *BillingService) GetInvoiceLines(ctx context.Context, orgID, invoiceID uuid.UUID) ([]domain.InvoiceLine, error) {
	if _, err := s.store.GetInvoice(ctx, orgID, invoiceID); err != nil {
		return nil, err
	}
	return s.store.ListInvoiceLines(ctx, orgID, invoiceID)
}

func (s *BillingService) InitiateInvoicePayment(
	ctx context.Context,
	orgID, invoiceID uuid.UUID,
	idempotencyKey, phone string,
) (domain.PaymentAttempt, error) {
	if idempotencyKey == "" || phone == "" {
		return domain.PaymentAttempt{}, domain.ErrValidation
	}

	inv, err := s.store.GetInvoice(ctx, orgID, invoiceID)
	if err != nil {
		return domain.PaymentAttempt{}, err
	}
	if inv.Status != domain.InvoiceOpen {
		return domain.PaymentAttempt{}, domain.ErrConflict
	}

	attempt, created, err := s.store.CreatePaymentAttemptIdempotent(ctx, domain.PaymentAttempt{
		OrgID:          orgID,
		InvoiceID:      invoiceID,
		IdempotencyKey: idempotencyKey,
		Phone:          phone,
		AmountKES:      inv.AmountKES,
		Status:         domain.AttemptCreated,
	})
	if err != nil || !created {
		return attempt, err
	}

	resp, err := s.payhero.InitiateSTKPush(ctx, payhero.STKPushRequest{
		Amount:            attempt.AmountKES,
		PhoneNumber:       attempt.Phone,
		ChannelID:         s.channelID,
		Provider:          "m-pesa",
		ExternalReference: attempt.ID.String(),
		CallbackURL:       s.callbackURL,
	})
	if err != nil {
		return attempt, err
	}

	ref := resp.Reference
	if ref == "" {
		ref = resp.CheckoutRequestID
	}
	if err := s.store.MarkAttemptQueued(ctx, orgID, attempt.ID, ref); err != nil {
		return attempt, err
	}
	attempt.Status = domain.AttemptQueued
	if ref != "" {
		attempt.ProviderReference = &ref
	}
	return attempt, nil
}

type PayHeroCallback struct {
	Status            string `json:"status"`
	ExternalReference string `json:"external_reference"`
}

func (s *BillingService) HandlePayHeroCallback(ctx context.Context, rawBody []byte) error {
	if len(rawBody) == 0 {
		return domain.ErrValidation
	}
	sum := sha256.Sum256(rawBody)

	var cb PayHeroCallback
	_ = json.Unmarshal(rawBody, &cb)

	var attemptID *uuid.UUID
	if parsed, err := uuid.Parse(cb.ExternalReference); err == nil {
		attemptID = &parsed
	}

	succeeded := cb.Status == "success" || cb.Status == "completed" || cb.Status == "paid"
	return s.store.RecordPaymentEventAndSettle(
		ctx,
		sum[:],
		json.RawMessage(rawBody),
		attemptID,
		succeeded,
		time.Now().UTC(),
	)
}

var ErrBillingUnavailable = errors.New("billing unavailable")
