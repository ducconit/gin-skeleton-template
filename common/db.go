package common

import (
	"app/config"
	"app/db"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func NewDB() (*gorm.DB, error) {
	dsn := config.GetStore().GetString("db.dsn")
	cfg := &gorm.Config{}
	if cfg.Logger == nil {
		cfg.Logger = logger.Default.LogMode(db.LogModeFromString(config.GetStore().GetString("db.log_error")))
	}

	dbGorm, err := gorm.Open(postgres.Open(dsn), cfg)
	if err != nil {
		return nil, err
	}
	db.SetDefault(dbGorm)
	return dbGorm, nil
}
