package server

import (
	"net/http"

	"github.com/SivaVarmaD/OpsGuardian/internal/version"
	"github.com/gin-gonic/gin"
)

func VersionHandler(
	c *gin.Context,
) {

	c.JSON(
		http.StatusOK,
		gin.H{
			"version":   version.Version,
			"commit":    version.Commit,
			"buildTime": version.BuildTime,
		},
	)
}
