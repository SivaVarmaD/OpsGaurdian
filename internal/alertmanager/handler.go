package alertmanager

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(
	service *Service,
) *Handler {

	return &Handler{
		service: service,
	}
}

func (h *Handler) ReceiveAlert(
	c *gin.Context,
) {

	var payload WebhookPayload

	if err := c.ShouldBindJSON(
		&payload,
	); err != nil {

		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"error": err.Error(),
			},
		)

		return
	}

	if err := h.service.Process(
		c.Request.Context(),
		payload,
	); err != nil {

		c.JSON(
			http.StatusInternalServerError,
			gin.H{
				"error": err.Error(),
			},
		)

		return
	}

	c.JSON(
		http.StatusAccepted,
		gin.H{
			"message": "alerts processed",
		},
	)
}