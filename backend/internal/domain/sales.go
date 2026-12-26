package domain

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrBookingConflict    = errors.New("booking overlaps an existing hold or confirmed booking")
	ErrInvalidPeriod      = errors.New("booking period must be valid with start < end")
	ErrHoldExpiryRequired = errors.New("held bookings require hold_expires_at")
	ErrInvalidTransition  = errors.New("invalid status transition")
)

type BookingStatus string

const (
	BookingStatusHeld      BookingStatus = "held"
	BookingStatusConfirmed BookingStatus = "confirmed"
	BookingStatusCancelled BookingStatus = "cancelled"
	BookingStatusExpired   BookingStatus = "expired"
)

type ProofStatus string

const (
	ProofStatusPending  ProofStatus = "pending"
	ProofStatusApproved ProofStatus = "approved"
	ProofStatusRejected ProofStatus = "rejected"
)

type Client struct {
	ID    uuid.UUID `json:"id"`
	OrgID uuid.UUID `json:"org_id"`
	Name  string    `json:"name"`
	Phone *string   `json:"phone,omitempty"`
	Email *string   `json:"email,omitempty"`
}

type ProposalItem struct {
	OrgID         uuid.UUID       `json:"org_id"`
	ProposalID    uuid.UUID       `json:"proposal_id"`
	FaceID        uuid.UUID       `json:"face_id"`
	MediaKES      int64           `json:"media_kes"`
	ProductionKES int64           `json:"production_kes"`
	OtherKES      int64           `json:"other_kes"`
	Snapshot      json.RawMessage `json:"snapshot"`
}

type Proposal struct {
	ID          uuid.UUID      `json:"id"`
	OrgID       uuid.UUID      `json:"org_id"`
	ClientID    uuid.UUID      `json:"client_id"`
	Slug        string         `json:"slug"`
	PeriodStart time.Time      `json:"period_start"` // date (UTC midnight)
	PeriodEnd   time.Time      `json:"period_end"`   // exclusive upper bound date
	CreatedBy   uuid.UUID      `json:"created_by"`
	CreatedAt   time.Time      `json:"created_at"`
	RevokedAt   *time.Time     `json:"revoked_at,omitempty"`
	Items       []ProposalItem `json:"items,omitempty"`
}

type Booking struct {
	ID            uuid.UUID     `json:"id"`
	OrgID         uuid.UUID     `json:"org_id"`
	FaceID        uuid.UUID     `json:"face_id"`
	ClientID      uuid.UUID     `json:"client_id"`
	ProposalID    *uuid.UUID    `json:"proposal_id,omitempty"`
	Status        BookingStatus `json:"status"`
	PeriodStart   time.Time     `json:"period_start"`
	PeriodEnd     time.Time     `json:"period_end"`
	HoldExpiresAt *time.Time    `json:"hold_expires_at,omitempty"`
	AmountKES     int64         `json:"amount_kes"`
	CreatedBy     uuid.UUID     `json:"created_by"`
	Version       int           `json:"version"`
	CreatedAt     time.Time     `json:"created_at"`
}

type Proof struct {
	ID          uuid.UUID   `json:"id"`
	OrgID       uuid.UUID   `json:"org_id"`
	BookingID   uuid.UUID   `json:"booking_id"`
	FaceID      uuid.UUID   `json:"face_id"`
	ClientUUID  uuid.UUID   `json:"client_uuid"`
	ObjectKey   string      `json:"object_key"`
	CapturedAt  time.Time   `json:"captured_at"`
	UploadedAt  time.Time   `json:"uploaded_at"`
	Latitude    float64     `json:"lat"`
	Longitude   float64     `json:"lon"`
	AccuracyM   float64     `json:"accuracy_m"`
	DistanceM   float64     `json:"distance_m"`
	Flagged     bool        `json:"flagged"`
	Status      ProofStatus `json:"status"`
	SubmittedBy uuid.UUID   `json:"submitted_by"`
	ReviewedBy  *uuid.UUID  `json:"reviewed_by,omitempty"`
	ReviewedAt  *time.Time  `json:"reviewed_at,omitempty"`
	Version     int         `json:"version"`
}
