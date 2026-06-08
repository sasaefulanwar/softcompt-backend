package repository

import (
	"github.com/google/uuid"
	"github.com/lu/softcompt/internal/models"
	"gorm.io/gorm"
)

type CompetitionRepository struct {
	DB *gorm.DB
}

func NewCompetitionRepository(db *gorm.DB) *CompetitionRepository {
	return &CompetitionRepository{DB: db}
}

func (r *CompetitionRepository) Create(comp *models.Competition) error {
	return r.DB.Create(comp).Error
}

func (r *CompetitionRepository) Update(id uuid.UUID, updateData models.Competition) error {
	return r.DB.Model(&models.Competition{}).
		Where("id = ?", id).
		Updates(updateData).Error
}

func (r *CompetitionRepository) Delete(id uuid.UUID) error {
	return r.DB.Delete(&models.Competition{}, "id = ?", id).Error
}

func (r *CompetitionRepository) FindAll() ([]models.Competition, error) {
	var comps []models.Competition
	err := r.DB.Order("registration_start DESC").Find(&comps).Error
	return comps, err
}

func (r *CompetitionRepository) FindByID(id uuid.UUID) (*models.Competition, error) {
	var comp models.Competition
	err := r.DB.First(&comp, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &comp, nil
}
