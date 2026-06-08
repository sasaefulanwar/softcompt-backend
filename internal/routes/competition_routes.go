package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/lu/softcompt/internal/handler"
	"github.com/lu/softcompt/internal/middleware"
)

func CompetitionRoutes(rg *gin.RouterGroup, compHandler *handler.CompetitionHandler) {
	comp := rg.Group("/competitions")
	comp.Use(middleware.JWTAuth())

	comp.POST("/", compHandler.Create)
	comp.GET("/", compHandler.GetAll)
	comp.GET("/:id", compHandler.GetByID)
	comp.PUT("/:id", compHandler.Update)
	comp.DELETE("/:id", compHandler.Delete)
}
