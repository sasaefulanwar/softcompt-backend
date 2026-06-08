package service

import (
	"github.com/google/uuid"

	"github.com/lu/softcompt/internal/dto"
	"github.com/lu/softcompt/internal/models"
	"github.com/lu/softcompt/internal/repository"
)

type RegistrationService struct {
	RegistrationRepo *repository.RegistrationRepository
}

func NewRegistrationService(
	registrationRepo *repository.RegistrationRepository,
) *RegistrationService {

	return &RegistrationService{
		RegistrationRepo: registrationRepo,
	}
}

func (s *RegistrationService) Create(
	userID string,
	req dto.CreateRegistrationRequest,
) error {

	competitionID, err := uuid.Parse(
		req.CompetitionID,
	)

	if err != nil {
		return err
	}

	userUUID, err := uuid.Parse(
		userID,
	)

	if err != nil {
		return err
	}

	registration := models.Registration{
		UserID:        userUUID,
		CompetitionID: competitionID,
		Institution:   req.Institution,
		PhoneNumber:   req.PhoneNumber,
		PaymentProof:  req.PaymentProof,
		Status:        "pending",
	}

	return s.RegistrationRepo.Create(
		&registration,
	)
}

func (s *RegistrationService) GetAll() (
	[]models.Registration,
	error,
) {

	return s.RegistrationRepo.FindAll()
}

func (s *RegistrationService) Approve(
	id uuid.UUID,
) error {

	return s.RegistrationRepo.UpdateStatus(
		id,
		"approved",
	)
}

func (s *RegistrationService) Reject(
	id uuid.UUID,
) error {

	return s.RegistrationRepo.UpdateStatus(
		id,
		"rejected",
	)
}
