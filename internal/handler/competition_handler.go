package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/lu/softcompt/internal/dto"
	"github.com/lu/softcompt/internal/service"
)

type CompetitionHandler struct {
	CompService *service.CompetitionService
}

func NewCompetitionHandler(compService *service.CompetitionService) *CompetitionHandler {
	return &CompetitionHandler{CompService: compService}
}

func (h *CompetitionHandler) Create(c *gin.Context) {
	adminID := c.GetString("user_id")
	var req dto.CreateCompetitionRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.CompService.Create(req, adminID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "competition created"})
}

func (h *CompetitionHandler) Update(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	var req dto.UpdateCompetitionRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.CompService.Update(id, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "competition updated"})
}

func (h *CompetitionHandler) Delete(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	err := h.CompService.Delete(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "competition deleted"})
}

func (h *CompetitionHandler) GetAll(c *gin.Context) {
	comps, err := h.CompService.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, comps)
}

func (h *CompetitionHandler) GetByID(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	comp, err := h.CompService.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "competition not found"})
		return
	}

	c.JSON(http.StatusOK, comp)
}
