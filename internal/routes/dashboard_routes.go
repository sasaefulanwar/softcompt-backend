package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/lu/softcompt/internal/handler"
	"github.com/lu/softcompt/internal/middleware"
)

func DashboardRoutes(
	rg *gin.RouterGroup,
	dashboardHandler *handler.DashboardHandler,
) {

	dashboard := rg.Group(
		"/dashboard",
	)

	dashboard.Use(
		middleware.JWTAuth(),
	)

	dashboard.GET(
		"/summary",
		dashboardHandler.Summary,
	)
}
