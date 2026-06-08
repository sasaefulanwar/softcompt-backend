package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/lu/softcompt/internal/handler"
	"github.com/lu/softcompt/internal/middleware"
)

func AuthRoutes(
	rg *gin.RouterGroup,
	authHandler *handler.AuthHandler,
) {

	auth := rg.Group("/auth")

	auth.POST(
		"/register",
		authHandler.Register,
	)

	auth.POST(
		"/login",
		authHandler.Login,
	)

	auth.GET(
		"/profile",
		middleware.JWTAuth(),
		authHandler.Profile,
	)
}
