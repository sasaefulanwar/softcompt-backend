package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/lu/softcompt/internal/dto"
	"github.com/lu/softcompt/internal/service"
)

type SubmissionHandler struct {
	SubmissionService *service.SubmissionService
}

func NewSubmissionHandler(
	submissionService *service.SubmissionService,
) *SubmissionHandler {

	return &SubmissionHandler{
		SubmissionService: submissionService,
	}
}

func (h *SubmissionHandler) Create(
	c *gin.Context,
) {

	var req dto.CreateSubmissionRequest

	if err := c.ShouldBindJSON(&req); err != nil {

		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"error": err.Error(),
			},
		)

		return
	}

	err := h.SubmissionService.Create(req)

	if err != nil {

		c.JSON(
			http.StatusInternalServerError,
			gin.H{
				"error": err.Error(),
			},
		)

		return
	}

	c.JSON(
		http.StatusCreated,
		gin.H{
			"message": "submission created",
		},
	)
}

func (h *SubmissionHandler) GetAll(
	c *gin.Context,
) {

	submissions, err :=
		h.SubmissionService.GetAll()

	if err != nil {

		c.JSON(
			http.StatusInternalServerError,
			gin.H{
				"error": err.Error(),
			},
		)

		return
	}

	c.JSON(
		http.StatusOK,
		submissions,
	)
}
