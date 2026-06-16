package server

import (
	"embed"
	"net/http"

	"github.com/gin-gonic/gin"
)

//go:embed web/index.html
var webFS embed.FS

// DashboardHandler serves the embedded single-page dashboard. The HTML is
// compiled into the binary via go:embed, so the API ships as a single artifact
// with no external asset dependencies.
func DashboardHandler(c *gin.Context) {

	data, err := webFS.ReadFile("web/index.html")

	if err != nil {

		c.String(
			http.StatusInternalServerError,
			"dashboard unavailable",
		)

		return
	}

	c.Data(
		http.StatusOK,
		"text/html; charset=utf-8",
		data,
	)
}
