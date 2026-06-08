package repository

import (
	"github.com/google/uuid"
	"github.com/lu/softcompt/internal/models"
	"gorm.io/gorm"
)

type SubmissionRepository struct {
	DB *gorm.DB
}

func NewSubmissionRepository(
	db *gorm.DB,
) *SubmissionRepository {

	return &SubmissionRepository{
		DB: db,
	}
}

func (r *SubmissionRepository) Create(
	submission *models.Submission,
) error {

	return r.DB.Create(submission).Error
}

func (r *SubmissionRepository) FindAll() (
	[]models.Submission,
	error,
) {

	var submissions []models.Submission

	err := r.DB.
		Preload("Registration").
		Find(&submissions).
		Error

	return submissions, err
}

func (r *SubmissionRepository) UpdateStatus(
	id uuid.UUID,
	status string,
) error {

	return r.DB.
		Model(&models.Submission{}).
		Where("id = ?", id).
		Update("status", status).
		Error
}
