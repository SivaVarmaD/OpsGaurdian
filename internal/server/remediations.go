package server

import (
	"net/http"

	"github.com/SivaVarmaD/OpsGuardian/internal/remediation"
	"github.com/gin-gonic/gin"
)

// RemediationsHandler returns the recent remediation audit log, newest first.
// It powers the "self-healing activity" feed on the dashboard.
func RemediationsHandler(
	repo *remediation.AuditRepository,
) gin.HandlerFunc {

	return func(c *gin.Context) {

		records, err := repo.List(
			c.Request.Context(),
			50,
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
			records,
		)
	}
}
