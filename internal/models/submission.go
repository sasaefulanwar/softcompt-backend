package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Submission struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey"`

	RegistrationID uuid.UUID `gorm:"type:uuid"`

	Registration Registration

	GithubURL string

	DemoURL string

	FigmaURL string

	FileURL string

	Status string `gorm:"default:submitted"`

	CreatedAt time.Time

	UpdatedAt time.Time
}

func (s *Submission) BeforeCreate(tx *gorm.DB) error {
	s.ID = uuid.New()
	return nil
}
