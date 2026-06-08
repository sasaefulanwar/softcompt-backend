package service

import (
	"github.com/google/uuid"

	"github.com/lu/softcompt/internal/dto"
	"github.com/lu/softcompt/internal/models"
	"github.com/lu/softcompt/internal/repository"
)

type SubmissionService struct {
	SubmissionRepo *repository.SubmissionRepository
}

func NewSubmissionService(
	submissionRepo *repository.SubmissionRepository,
) *SubmissionService {

	return &SubmissionService{
		SubmissionRepo: submissionRepo,
	}
}

func (s *SubmissionService) Create(
	req dto.CreateSubmissionRequest,
) error {

	registrationID, err :=
		uuid.Parse(req.RegistrationID)

	if err != nil {
		return err
	}

	submission := models.Submission{
		RegistrationID: registrationID,
		GithubURL:      req.GithubURL,
		DemoURL:        req.DemoURL,
		FigmaURL:       req.FigmaURL,
		FileURL:        req.FileURL,
		Status:         "submitted",
	}

	return s.SubmissionRepo.Create(
		&submission,
	)
}

func (s *SubmissionService) GetAll() (
	[]models.Submission,
	error,
) {

	return s.SubmissionRepo.FindAll()
}
