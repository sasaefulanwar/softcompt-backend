package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/lu/softcompt/internal/handler"
	"github.com/lu/softcompt/internal/middleware"
)

func RegistrationRoutes(
	rg *gin.RouterGroup,
	registrationHandler *handler.RegistrationHandler,
) {
	registration := rg.Group(
		"/registrations",
	)

	registration.Use(
		middleware.JWTAuth(),
	)

	registration.POST(
		"",
		registrationHandler.Create,
	)

	registration.GET(
		"",
		registrationHandler.GetAll,
	)

	registration.PATCH(
		"/:id/approve",
		registrationHandler.Approve,
	)
	
	registration.PATCH(
		"/:id/reject",
		registrationHandler.Reject,
	)
}
