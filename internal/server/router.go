package server

import (
	"net/http"

	"github.com/SivaVarmaD/OpsGuardian/internal/app"
	"github.com/SivaVarmaD/OpsGuardian/internal/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/gin-gonic/gin"
)

func NewRouter(
	container *app.Container,
) *gin.Engine {

	router := gin.New()

	router.Use(gin.Recovery())
	router.Use(middleware.Logger())

	// Embedded demo dashboard.
	router.GET("/", DashboardHandler)
	router.GET("/ui", DashboardHandler)

	// Operational endpoints.
	router.GET("/metrics",
		gin.WrapH(promhttp.Handler()))

	router.GET("/health", func(c *gin.Context) {

		c.JSON(http.StatusOK,
			gin.H{
				"status": "healthy",
			})
	})

	router.GET("/ready", func(c *gin.Context) {

		c.JSON(http.StatusOK,
			gin.H{
				"status": "ready",
			})
	})

	router.GET(
		"/dependencies",
		DependencyHealth(
			container.DB,
			container.Redis,
		),
	)

	router.GET(
		"/version",
		VersionHandler,
	)

	// API surface.
	api := router.Group("/api/v1")

	api.POST(
		"/alerts",
		container.AlertHandler.ReceiveAlert,
	)

	api.POST(
		"/incidents",
		container.IncidentHandler.CreateIncident,
	)

	api.GET(
		"/incidents",
		container.IncidentHandler.ListIncidents,
	)

	api.GET(
		"/incidents/:id",
		container.IncidentHandler.GetIncident,
	)

	api.POST(
		"/approvals/:id/approve",
		container.ApprovalHandler.Approve,
	)

	api.POST(
		"/approvals/:id/reject",
		container.ApprovalHandler.Reject,
	)

	api.GET(
		"/runbooks/:incidentID",
		container.RunbookHandler.GetRunbook,
	)

	api.GET(
		"/remediations",
		RemediationsHandler(container.AuditRepository),
	)

	return router
}
