package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/lu/softcompt/internal/dto"
	"github.com/lu/softcompt/internal/service"
)

type RegistrationHandler struct {
	RegistrationService *service.RegistrationService
}

func NewRegistrationHandler(
	registrationService *service.RegistrationService,
) *RegistrationHandler {

	return &RegistrationHandler{
		RegistrationService: registrationService,
	}
}

func (h *RegistrationHandler) Create(
	c *gin.Context,
) {

	userID := c.GetString(
		"user_id",
	)

	var req dto.CreateRegistrationRequest

	if err := c.ShouldBindJSON(&req); err != nil {

		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"error": err.Error(),
			},
		)

		return
	}

	err := h.RegistrationService.Create(
		userID,
		req,
	)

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
			"message": "registration created",
		},
	)
}

func (h *RegistrationHandler) GetAll(
	c *gin.Context,
) {

	registrations, err :=
		h.RegistrationService.GetAll()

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
		registrations,
	)
}

func (h *RegistrationHandler) Approve(
	c *gin.Context,
) {

	id, err := uuid.Parse(
		c.Param("id"),
	)

	if err != nil {

		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"error": "invalid id",
			},
		)

		return
	}

	err = h.RegistrationService.Approve(
		id,
	)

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
		gin.H{
			"message": "registration approved",
		},
	)
}

func (h *RegistrationHandler) Reject(
	c *gin.Context,
) {

	id, err := uuid.Parse(
		c.Param("id"),
	)

	if err != nil {

		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"error": "invalid id",
			},
		)

		return
	}

	err = h.RegistrationService.Reject(
		id,
	)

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
		gin.H{
			"message": "registration rejected",
		},
	)
}
