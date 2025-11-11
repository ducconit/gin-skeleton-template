package db

import (
	"strings"

	"gorm.io/gorm/logger"
)

func LogModeFromString(mode string) logger.LogLevel {
	switch strings.ToLower(mode) {
	case "error":
		return logger.Error
	case "warn":
		return logger.Warn
	case "info":
		return logger.Info
	default:
		return logger.Silent
	}
}
