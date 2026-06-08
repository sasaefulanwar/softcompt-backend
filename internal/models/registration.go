package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Registration struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey"`

	UserID uuid.UUID `gorm:"type:uuid"`

	User User

	CompetitionID uuid.UUID `gorm:"type:uuid"`

	Competition Competition

	Institution string

	PhoneNumber string

	PaymentProof string

	Status string `gorm:"default:pending"`

	CreatedAt time.Time

	UpdatedAt time.Time
}

func (r *Registration) BeforeCreate(tx *gorm.DB) error {
	r.ID = uuid.New()
	return nil
}
