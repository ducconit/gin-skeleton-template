package common

import (
	"app/config"
	"log"

	"github.com/ducconit/gobase/utils"
)

func NewConfig() *config.FileStore {
	ops := []config.Option{
		config.WithLoadEnv(),
		config.WithFilePath("config.yml"),

		// Đặt các giá trị mặc định
		config.WithDefault(map[string]any{
			// Các cấu hình chung về ứng dụng
			"app.env": "production",
			"app.key": utils.GenerateAlphaNumeric(32),

			// Cấu hình về database
			"db.log_error":    "error",
			"db.dsn":          "postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable",
			"db.auto_migrate": true,

			// Cấu hình về server api
			"api.bind": "localhost:3000",
		}),
	}

	cfg := config.NewFileStore(ops...)
	if err := cfg.Load(); err != nil {
		log.Fatalln(err)
	}
	config.SetStore(cfg)
	return cfg
}
