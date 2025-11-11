package system

import (
	"app/config"
	"app/models"

	"github.com/ducconit/gobase/httputil"
	"github.com/gin-gonic/gin"
)

func Config(c *gin.Context) {
	cfg := config.GetStore()

	isMaintenanceMode := cfg.GetBool("api.maintenance")

	var msg string
	if isMaintenanceMode {
		msg = "The system is under maintenance mode."
	}

	httputil.Success(c, gin.H{
		"maintenance_mode": isMaintenanceMode,
		"version":          models.Version,
		"build":            models.BuildDate,
		"hash":             models.BuildHash,
	}, msg)
}
