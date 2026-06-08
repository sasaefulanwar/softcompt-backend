package service

import (
	"github.com/google/uuid"
	"github.com/lu/softcompt/internal/dto"
	"github.com/lu/softcompt/internal/models"
	"github.com/lu/softcompt/internal/repository"
)

type CompetitionService struct {
	CompRepo *repository.CompetitionRepository
}

func NewCompetitionService(compRepo *repository.CompetitionRepository) *CompetitionService {
	return &CompetitionService{CompRepo: compRepo}
}

func (s *CompetitionService) Create(req dto.CreateCompetitionRequest, adminID string) error {
	comp := models.Competition{
		Title:             req.Title,
		Description:       req.Description,
		RegistrationStart: req.RegistrationStart,
		RegistrationEnd:   req.RegistrationEnd,
		SubmissionStart:   req.SubmissionStart,
		SubmissionEnd:     req.SubmissionEnd,
		AnnouncementDate:  req.AnnouncementDate,
		Status:            req.Status,
		CreatedBy:         adminID,
	}
	return s.CompRepo.Create(&comp)
}

func (s *CompetitionService) Update(id uuid.UUID, req dto.UpdateCompetitionRequest) error {
	comp := models.Competition{
		Title:             req.Title,
		Description:       req.Description,
		RegistrationStart: req.RegistrationStart,
		RegistrationEnd:   req.RegistrationEnd,
		SubmissionStart:   req.SubmissionStart,
		SubmissionEnd:     req.SubmissionEnd,
		AnnouncementDate:  req.AnnouncementDate,
		Status:            req.Status,
	}
	return s.CompRepo.Update(id, comp)
}

func (s *CompetitionService) Delete(id uuid.UUID) error {
	return s.CompRepo.Delete(id)
}

func (s *CompetitionService) GetAll() ([]models.Competition, error) {
	return s.CompRepo.FindAll()
}

func (s *CompetitionService) GetByID(id uuid.UUID) (*models.Competition, error) {
	return s.CompRepo.FindByID(id)
}
