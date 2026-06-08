package service

import (
	"errors"

	"github.com/google/uuid"
	"github.com/lu/softcompt/internal/dto"
	"github.com/lu/softcompt/internal/models"
	"github.com/lu/softcompt/internal/repository"
	"github.com/lu/softcompt/internal/utils"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	UserRepo *repository.UserRepository
}

func NewAuthService(
	userRepo *repository.UserRepository,
) *AuthService {

	return &AuthService{
		UserRepo: userRepo,
	}
}

func (s *AuthService) Register(
	req dto.RegisterRequest,
) error {

	_, err := s.UserRepo.FindByEmail(req.Email)

	if err == nil {
		return errors.New("email already exists")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(req.Password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return err
	}

	user := models.User{
		ID:       uuid.New(),
		Name:     req.Name,
		Email:    req.Email,
		Password: string(hashedPassword),
		Role:     "participant",
	}

	return s.UserRepo.Create(&user)
}

func (s *AuthService) Login(
	req dto.LoginRequest,
) (string, error) {

	user, err := s.UserRepo.FindByEmail(req.Email)

	if err != nil {
		return "", errors.New("invalid credentials")
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(req.Password),
	)

	if err != nil {
		return "", errors.New("invalid credentials")
	}

	return utils.GenerateToken(
		user.ID.String(),
	)
}

func (s *AuthService) GetProfile(
	userID string,
) (*models.User, error) {

	return s.UserRepo.FindByID(
		userID,
	)
}
