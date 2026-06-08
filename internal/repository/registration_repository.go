package repository

import (
	"github.com/google/uuid"
	"github.com/lu/softcompt/internal/models"
	"gorm.io/gorm"
)

type RegistrationRepository struct {
	DB *gorm.DB
}

func NewRegistrationRepository(
	db *gorm.DB,
) *RegistrationRepository {

	return &RegistrationRepository{
		DB: db,
	}
}

func (r *RegistrationRepository) Create(
	registration *models.Registration,
) error {

	return r.DB.Create(registration).Error
}

func (r *RegistrationRepository) UpdateStatus(
	id uuid.UUID,
	status string,
) error {

	return r.DB.
		Model(&models.Registration{}).
		Where("id = ?", id).
		Update("status", status).
		Error
}

func (r *RegistrationRepository) FindAll() (
	[]models.Registration,
	error,
) {

	var registrations []models.Registration

	err := r.DB.
		Preload("User").
		Preload("Competition").
		Find(&registrations).Error

	return registrations, err
}

func (r *RegistrationRepository) FindByID(
	id uuid.UUID,
) (*models.Registration, error) {

	var registration models.Registration

	err := r.DB.
		Preload("User").
		Preload("Competition").
		First(&registration, "id = ?", id).
		Error

	if err != nil {
		return nil, err
	}

	return &registration, nil
}
