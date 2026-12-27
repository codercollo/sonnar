package service

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/codercollo/sonnar/backend/internal/domain"
	"github.com/google/uuid"
)

type SalesRepo interface {
	CreateClient(ctx context.Context, c domain.Client) (domain.Client, error)
	ListClients(ctx context.Context, orgID uuid.UUID) ([]domain.Client, error)
	CreateProposal(ctx context.Context, p domain.Proposal) (domain.Proposal, error)
	CreateBooking(ctx context.Context, b domain.Booking) (domain.Booking, error)
	ListBookings(ctx context.Context, orgID uuid.UUID) ([]domain.Booking, error)
	TransitionBooking(ctx context.Context, orgID, bookingID uuid.UUID, expectedVersion int, nextStatus domain.BookingStatus) (domain.Booking, error)
	ListAvailability(ctx context.Context, orgID, faceID uuid.UUID, from, to time.Time) ([]domain.Booking, error)
	CreateProof(ctx context.Context, p domain.Proof) (domain.Proof, error)
	GetSharedProposalBySlug(ctx context.Context, slug string) (domain.Proposal, error)
	ListProposals(ctx context.Context, orgID uuid.UUID) ([]domain.Proposal, error)
	RevokeProposal(ctx context.Context, orgID, proposalID uuid.UUID) error
	ListProofs(ctx context.Context, orgID uuid.UUID, status domain.ProofStatus) ([]domain.Proof, error)
	ReviewProof(ctx context.Context, orgID, proofID uuid.UUID, version int, reviewerID uuid.UUID, status domain.ProofStatus) (domain.Proof, error)
}

type SalesService struct {
	repo SalesRepo
	now  func() time.Time
}

func NewSalesService(repo SalesRepo) *SalesService {
	return &SalesService{repo: repo, now: func() time.Time { return time.Now().UTC() }}
}

func (s *SalesService) CreateClient(ctx context.Context, c domain.Client) (domain.Client, error) {
	c.Name = strings.TrimSpace(c.Name)
	if c.OrgID == uuid.Nil || c.Name == "" {
		return domain.Client{}, domain.ErrValidation
	}
	return s.repo.CreateClient(ctx, c)
}

func (s *SalesService) ListClients(ctx context.Context, orgID uuid.UUID) ([]domain.Client, error) {
	if orgID == uuid.Nil {
		return nil, domain.ErrValidation
	}
	return s.repo.ListClients(ctx, orgID)
}

func (s *SalesService) CreateBooking(ctx context.Context, b domain.Booking) (domain.Booking, error) {
	if b.OrgID == uuid.Nil || b.FaceID == uuid.Nil || b.ClientID == uuid.Nil || b.CreatedBy == uuid.Nil {
		return domain.Booking{}, domain.ErrValidation
	}
	if !b.PeriodEnd.After(b.PeriodStart) || b.AmountKES < 0 {
		return domain.Booking{}, domain.ErrInvalidPeriod
	}
	if b.Status == "" {
		b.Status = domain.BookingStatusHeld
	}
	if b.Status == domain.BookingStatusHeld && b.HoldExpiresAt == nil {
		expiry := s.now().Add(72 * time.Hour)
		b.HoldExpiresAt = &expiry
	}
	return s.repo.CreateBooking(ctx, b)
}

func (s *SalesService) ListBookings(ctx context.Context, orgID uuid.UUID) ([]domain.Booking, error) {
	if orgID == uuid.Nil {
		return nil, domain.ErrValidation
	}
	return s.repo.ListBookings(ctx, orgID)
}

func (s *SalesService) ConfirmBooking(ctx context.Context, orgID, bookingID uuid.UUID, version int) (domain.Booking, error) {
	if orgID == uuid.Nil || bookingID == uuid.Nil || version < 1 {
		return domain.Booking{}, domain.ErrValidation
	}
	return s.repo.TransitionBooking(ctx, orgID, bookingID, version, domain.BookingStatusConfirmed)
}

func (s *SalesService) CancelBooking(ctx context.Context, orgID, bookingID uuid.UUID, version int) (domain.Booking, error) {
	if orgID == uuid.Nil || bookingID == uuid.Nil || version < 1 {
		return domain.Booking{}, domain.ErrValidation
	}
	return s.repo.TransitionBooking(ctx, orgID, bookingID, version, domain.BookingStatusCancelled)
}

func (s *SalesService) ListAvailability(ctx context.Context, orgID, faceID uuid.UUID, from, to time.Time) ([]domain.Booking, error) {
	if orgID == uuid.Nil || faceID == uuid.Nil || !to.After(from) {
		return nil, domain.ErrValidation
	}
	return s.repo.ListAvailability(ctx, orgID, faceID, from, to)
}

func (s *SalesService) SubmitProof(ctx context.Context, p domain.Proof) (domain.Proof, error) {
	if p.OrgID == uuid.Nil || p.BookingID == uuid.Nil || p.FaceID == uuid.Nil || p.ClientUUID == uuid.Nil || p.SubmittedBy == uuid.Nil {
		return domain.Proof{}, domain.ErrValidation
	}
	if strings.TrimSpace(p.ObjectKey) == "" || p.Latitude < -90 || p.Latitude > 90 || p.Longitude < -180 || p.Longitude > 180 {
		return domain.Proof{}, fmt.Errorf("%w: invalid proof payload", domain.ErrValidation)
	}
	return s.repo.CreateProof(ctx, p)
}

func (s *SalesService) ListProposals(ctx context.Context, orgID uuid.UUID) ([]domain.Proposal, error) {
	return s.repo.ListProposals(ctx, orgID)
}

func (s *SalesService) CreateProposal(ctx context.Context, p domain.Proposal) (domain.Proposal, error) {
	return s.repo.CreateProposal(ctx, p)
}

func (s *SalesService) RevokeProposal(ctx context.Context, orgID, proposalID uuid.UUID) error {
	return s.repo.RevokeProposal(ctx, orgID, proposalID)
}

func (s *SalesService) ListProofs(ctx context.Context, orgID uuid.UUID, status domain.ProofStatus) ([]domain.Proof, error) {
	return s.repo.ListProofs(ctx, orgID, status)
}

func (s *SalesService) ReviewProof(ctx context.Context, orgID, proofID uuid.UUID, version int, reviewerID uuid.UUID, status domain.ProofStatus) (domain.Proof, error) {
	return s.repo.ReviewProof(ctx, orgID, proofID, version, reviewerID, status)
}

type UploadDescriptor struct {
	ObjectKey string `json:"object_key"`
	UploadURL string `json:"upload_url"`
	ExpiresIn int    `json:"expires_in_seconds"`
}

func (s *SalesService) GetSharedProposal(ctx context.Context, slug string) (domain.Proposal, error) {
	return s.repo.GetSharedProposalBySlug(ctx, slug)
}

func (s *SalesService) CreateUploadURL(ctx context.Context, orgID uuid.UUID, filename, contentType string) (UploadDescriptor, error) {
	ext := filepath.Ext(filename)
	key := fmt.Sprintf("proofs/%s/%s%s", orgID, uuid.NewString(), ext)
	return UploadDescriptor{
		ObjectKey: key,
		UploadURL: fmt.Sprintf("/api/v1/uploads/%s", key),
		ExpiresIn: 900,
	}, nil
}
