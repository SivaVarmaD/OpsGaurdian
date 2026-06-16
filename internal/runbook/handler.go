package runbook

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

func (h *Handler) GetRunbook(
	c *gin.Context,
) {

	runbook, err :=
		h.service.GetByIncidentID(
			c.Request.Context(),
			c.Param("incidentID"),
		)

	if err != nil {

		c.JSON(
			http.StatusNotFound,
			gin.H{
				"error": "runbook not found",
			},
		)

		return
	}

	c.JSON(
		http.StatusOK,
		runbook,
	)
}
