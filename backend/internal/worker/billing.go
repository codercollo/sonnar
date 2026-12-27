package worker

import (
	"context"
	"log/slog"

	"github.com/codercollo/sonnar/backend/internal/domain"
	"github.com/codercollo/sonnar/backend/internal/store"
	"github.com/google/uuid"
)

type BillingWorker struct {
	store  *store.BillingStore
	policy domain.LadderPolicy
	logger *slog.Logger
}

func NewBillingWorker(s *store.BillingStore, policy domain.LadderPolicy, logger *slog.Logger) *BillingWorker {
	return &BillingWorker{store: s, policy: policy, logger: logger}
}

func (w *BillingWorker) GenerateMonthlyInvoice(
	ctx context.Context,
	inv domain.Invoice,
	lines []domain.InvoiceLine,
) (domain.Invoice, error) {
	amount, floor, capVal, err := domain.ComputeInvoiceAmountKES(inv.Tier, len(lines), w.policy)
	if err != nil {
		return domain.Invoice{}, err
	}
	inv.FaceCount = len(lines)
	inv.RateKES = w.policy.RateKES
	inv.FloorKES = floor
	inv.CapKES = capVal
	inv.AmountKES = amount
	if inv.Status == "" {
		inv.Status = domain.InvoiceOpen
	}
	created, err := w.store.CreateInvoiceWithLines(ctx, inv, lines)
	if err != nil {
		w.logger.Error("monthly invoice generation failed", "org_id", inv.OrgID, "err", err)
		return domain.Invoice{}, err
	}
	return created, nil
}

var _ = uuid.Nil
