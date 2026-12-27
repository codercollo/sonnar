package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

type SubscriptionStatus string

const (
	SubscriptionTrial    SubscriptionStatus = "trial"
	SubscriptionActive   SubscriptionStatus = "active"
	SubscriptionGrace    SubscriptionStatus = "grace"
	SubscriptionReadOnly SubscriptionStatus = "read_only"
)

type InvoiceStatus string

const (
	InvoiceOpen InvoiceStatus = "open"
	InvoicePaid InvoiceStatus = "paid"
	InvoiceVoid InvoiceStatus = "void"
)

type PriceTier string

const (
	TierSmall PriceTier = "small"
	TierMid   PriceTier = "mid"
	TierLarge PriceTier = "large"
)

type AttemptStatus string

const (
	AttemptCreated AttemptStatus = "created"
	AttemptQueued  AttemptStatus = "queued"
	AttemptSuccess AttemptStatus = "success"
	AttemptFailed  AttemptStatus = "failed"
	AttemptUnknown AttemptStatus = "unknown"
)

type Subscription struct {
	OrgID       uuid.UUID          `json:"org_id"`
	Status      SubscriptionStatus `json:"status"`
	TrialEndsAt time.Time          `json:"trial_ends_at"`
	UpdatedAt   time.Time          `json:"updated_at"`
}

type Invoice struct {
	ID          uuid.UUID     `json:"id"`
	OrgID       uuid.UUID     `json:"org_id"`
	PeriodMonth time.Time     `json:"period_month"` // first day of the billed month
	Tier        PriceTier     `json:"tier"`
	RateKES     int64         `json:"rate_kes"`
	FloorKES    int64         `json:"floor_kes"`
	CapKES      *int64        `json:"cap_kes,omitempty"` // nil means no cap
	FaceCount   int           `json:"face_count"`
	AmountKES   int64         `json:"amount_kes"`
	Status      InvoiceStatus `json:"status"`
	DueDate     time.Time     `json:"due_date"`
	CreatedAt   time.Time     `json:"created_at"`
	PaidAt      *time.Time    `json:"paid_at,omitempty"`
}

type InvoiceLine struct {
	OrgID      uuid.UUID `json:"org_id"`
	InvoiceID  uuid.UUID `json:"invoice_id"`
	FaceID     uuid.UUID `json:"face_id"`
	FaceCode   string    `json:"face_code"`
	ActiveDays int       `json:"active_days"`
	HadBooking bool      `json:"had_booking"`
	HadProof   bool      `json:"had_proof"`
}

type PaymentAttempt struct {
	ID                uuid.UUID     `json:"id"` // sent as external_reference
	OrgID             uuid.UUID     `json:"org_id"`
	InvoiceID         uuid.UUID     `json:"invoice_id"`
	IdempotencyKey    string        `json:"idempotency_key"`
	Phone             string        `json:"phone"`
	AmountKES         int64         `json:"amount_kes"`
	Status            AttemptStatus `json:"status"`
	ProviderReference *string       `json:"provider_reference,omitempty"`
	CreatedAt         time.Time     `json:"created_at"`
	ResolvedAt        *time.Time    `json:"resolved_at,omitempty"`
}

type LadderPolicy struct {
	RateKES       int64
	SmallFloorKES int64
	SmallCapKES   *int64
	MidFloorKES   int64
	MidCapKES     *int64
	LargeFloorKES int64
	LargeCapKES   *int64
}

func ComputeInvoiceAmountKES(tier PriceTier, faceCount int, policy LadderPolicy) (int64, int64, *int64, error) {
	if faceCount < 0 {
		return 0, 0, nil, ErrValidation
	}
	if policy.RateKES <= 0 {
		return 0, 0, nil, errors.New("rate_kes must be positive")
	}

	var floor int64
	var capVal *int64

	switch tier {
	case TierSmall:
		floor, capVal = policy.SmallFloorKES, policy.SmallCapKES
	case TierMid:
		floor, capVal = policy.MidFloorKES, policy.MidCapKES
	case TierLarge:
		floor, capVal = policy.LargeFloorKES, policy.LargeCapKES
	default:
		return 0, 0, nil, ErrValidation
	}

	amount := int64(faceCount) * policy.RateKES
	if amount < floor {
		amount = floor
	}
	if capVal != nil && amount > *capVal {
		amount = *capVal
	}
	return amount, floor, capVal, nil
}
