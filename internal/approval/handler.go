package approval

import (
	"net/http"
	"strconv"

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

type ReviewRequest struct {
	Reviewer string `json:"reviewer" binding:"required"`
	Comments string `json:"comments"`
}

func (h *Handler) Approve(c *gin.Context) {

	id, err := strconv.ParseInt(
		c.Param("id"),
		10,
		64,
	)

	if err != nil {
		c.JSON(http.StatusBadRequest,
			gin.H{"error": "invalid id"})
		return
	}

	var req ReviewRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest,
			gin.H{"error": err.Error()})
		return
	}

	err = h.service.Approve(
		c.Request.Context(),
		id,
		req.Reviewer,
		req.Comments,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError,
			gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK,
		gin.H{"message": "approved"})
}

func (h *Handler) Reject(c *gin.Context) {

	id, err := strconv.ParseInt(
		c.Param("id"),
		10,
		64,
	)

	if err != nil {
		c.JSON(http.StatusBadRequest,
			gin.H{"error": "invalid id"})
		return
	}

	var req ReviewRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest,
			gin.H{"error": err.Error()})
		return
	}

	err = h.service.Reject(
		c.Request.Context(),
		id,
		req.Reviewer,
		req.Comments,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError,
			gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK,
		gin.H{"message": "rejected"})
}
