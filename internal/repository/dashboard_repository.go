package repository

import (
	"github.com/lu/softcompt/internal/models"
	"gorm.io/gorm"
)

type DashboardRepository struct {
	DB *gorm.DB
}

func NewDashboardRepository(
	db *gorm.DB,
) *DashboardRepository {

	return &DashboardRepository{
		DB: db,
	}
}

func (r *DashboardRepository) CountCompetitions() int64 {

	var count int64

	r.DB.Model(&models.Competition{}).
		Count(&count)

	return count
}

func (r *DashboardRepository) CountRegistrations() int64 {

	var count int64

	r.DB.Model(&models.Registration{}).
		Count(&count)

	return count
}

func (r *DashboardRepository) CountApproved() int64 {

	var count int64

	r.DB.Model(&models.Registration{}).
		Where("status = ?", "approved").
		Count(&count)

	return count
}

func (r *DashboardRepository) CountPending() int64 {

	var count int64

	r.DB.Model(&models.Registration{}).
		Where("status = ?", "pending").
		Count(&count)

	return count
}

func (r *DashboardRepository) CountSubmissions() int64 {

	var count int64

	r.DB.Model(&models.Submission{}).
		Count(&count)

	return count
}
