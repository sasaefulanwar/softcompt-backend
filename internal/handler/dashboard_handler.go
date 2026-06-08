package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/lu/softcompt/internal/service"
)

type DashboardHandler struct {
	DashboardService *service.DashboardService
}

func NewDashboardHandler(
	dashboardService *service.DashboardService,
) *DashboardHandler {

	return &DashboardHandler{
		DashboardService: dashboardService,
	}
}

func (h *DashboardHandler) Summary(
	c *gin.Context,
) {

	data := h.DashboardService.GetSummary()

	c.JSON(
		http.StatusOK,
		data,
	)
}
