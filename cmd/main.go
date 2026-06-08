package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"github.com/lu/softcompt/internal/config"
	"github.com/lu/softcompt/internal/handler"
	"github.com/lu/softcompt/internal/models"
	"github.com/lu/softcompt/internal/repository"
	"github.com/lu/softcompt/internal/routes"
	"github.com/lu/softcompt/internal/service"
)

func main() {

	// =========================
	// Database
	// =========================

	db := config.ConnectDB()

	err := db.AutoMigrate(
		&models.User{},
		&models.Competition{},
		&models.Registration{},
		&models.Submission{},
	)

	if err != nil {
		log.Fatal(err)
	}

	// =========================
	// Repository
	// =========================

	userRepo := repository.NewUserRepository(db)

	competitionRepo := repository.NewCompetitionRepository(db)

	registrationRepo := repository.NewRegistrationRepository(db)

	submissionRepo := repository.NewSubmissionRepository(db)

	dashboardRepo := repository.NewDashboardRepository(db)

	// =========================
	// Service
	// =========================

	authService := service.NewAuthService(
		userRepo,
	)

	competitionService := service.NewCompetitionService(
		competitionRepo,
	)

	registrationService := service.NewRegistrationService(
		registrationRepo,
	)

	submissionService := service.NewSubmissionService(
		submissionRepo,
	)

	dashboardService := service.NewDashboardService(
		dashboardRepo,
	)

	// =========================
	// Handler
	// =========================

	authHandler := handler.NewAuthHandler(
		authService,
	)

	competitionHandler := handler.NewCompetitionHandler(
		competitionService,
	)

	registrationHandler := handler.NewRegistrationHandler(
		registrationService,
	)

	submissionHandler := handler.NewSubmissionHandler(
		submissionService,
	)

	dashboardHandler := handler.NewDashboardHandler(
		dashboardService,
	)

	// =========================
	// Router
	// =========================

	r := gin.Default()

	api := r.Group("/api/v1")

	// =========================
	// Routes
	// =========================

	routes.AuthRoutes(
		api,
		authHandler,
	)

	routes.CompetitionRoutes(
		api,
		competitionHandler,
	)

	routes.RegistrationRoutes(
		api,
		registrationHandler,
	)

	routes.SubmissionRoutes(
		api,
		submissionHandler,
	)

	routes.DashboardRoutes(
		api,
		dashboardHandler,
	)

	log.Println("SoftCompt API Running on :8080")

	err = r.Run(":8080")
	if err != nil {
		log.Fatal(err)
	}
}
