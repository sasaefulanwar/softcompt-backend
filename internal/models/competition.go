package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Competition struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey"`

	Title string `gorm:"not null"`

	Description string

	RegistrationStart time.Time

	RegistrationEnd time.Time

	SubmissionStart time.Time

	SubmissionEnd time.Time

	AnnouncementDate time.Time

	Status string `gorm:"default:draft"`

	CreatedBy string `gorm:"not null"` // Admin ID

	CreatedAt time.Time

	UpdatedAt time.Time
}

func (c *Competition) BeforeCreate(tx *gorm.DB) error {
	c.ID = uuid.New()
	return nil
}
