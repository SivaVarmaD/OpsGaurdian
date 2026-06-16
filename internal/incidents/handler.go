package incidents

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

func (h *Handler) CreateIncident(
	c *gin.Context,
) {

	var request CreateIncidentRequest

	if err := c.ShouldBindJSON(
		&request,
	); err != nil {

		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"error": err.Error(),
			},
		)

		return
	}

	incident := Incident{
		Title:       request.Title,
		Severity:    request.Severity,
		Status:      "open",
		ServiceName: request.ServiceName,
		Description: request.Description,
	}

	created, err := h.service.Create(
		c.Request.Context(),
		incident,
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
		created,
	)
}

func (h *Handler) GetIncident(
	c *gin.Context,
) {

	incident, err := h.service.GetByID(
		c.Request.Context(),
		c.Param("id"),
	)

	if err != nil {

		c.JSON(
			http.StatusNotFound,
			gin.H{
				"error": "incident not found",
			},
		)

		return
	}

	c.JSON(
		http.StatusOK,
		incident,
	)
}

func (h *Handler) ListIncidents(
	c *gin.Context,
) {

	incidents, err := h.service.List(
		c.Request.Context(),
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

	if incidents == nil {
		incidents = []Incident{}
	}

	c.JSON(
		http.StatusOK,
		incidents,
	)
}
