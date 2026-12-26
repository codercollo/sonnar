package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

type FaceType string

const (
	FaceTypeBillboard FaceType = "billboard"
	FaceTypeWallWrap  FaceType = "wall_wrap"
)

func (t FaceType) Valid() bool {
	return t == FaceTypeBillboard || t == FaceTypeWallWrap
}

type Site struct {
	ID         uuid.UUID
	OrgID      uuid.UUID
	Name       string
	Longitude  float64
	Latitude   float64
	Address    *string
	Version    int
	CreatedAt  time.Time
	ArchivedAt *time.Time
}

type Face struct {
	ID                 uuid.UUID
	OrgID              uuid.UUID
	SiteID             uuid.UUID
	Code               string
	Type               FaceType
	Facing             *string
	WidthM             float64
	HeightM            float64
	Illumination       *string
	RateKES            int64
	MonthlyImpressions *int64
	ImpressionsSource  *string
	ImpressionsDate    *time.Time
	Version            int
	CreatedAt          time.Time
	ArchivedAt         *time.Time
}

var (
	ErrInvalidFaceType = errors.New("invalid_face_type")
	ErrVersionConflict = errors.New("version_conflict")
)
