package service

import (
	"github.com/lu/softcompt/internal/dto"
	"github.com/lu/softcompt/internal/repository"
)

type DashboardService struct {
	DashboardRepo *repository.DashboardRepository
}

func NewDashboardService(
	dashboardRepo *repository.DashboardRepository,
) *DashboardService {

	return &DashboardService{
		DashboardRepo: dashboardRepo,
	}
}

func (s *DashboardService) GetSummary() dto.DashboardResponse {

	return dto.DashboardResponse{
		TotalCompetitions: s.DashboardRepo.CountCompetitions(),

		TotalRegistrations: s.DashboardRepo.CountRegistrations(),

		ApprovedRegistrations: s.DashboardRepo.CountApproved(),

		PendingRegistrations: s.DashboardRepo.CountPending(),

		TotalSubmissions: s.DashboardRepo.CountSubmissions(),
	}
}
