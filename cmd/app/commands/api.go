package commands

import (
	"app/api"
	"app/common"
	"app/config"
	"app/metrics"
	"context"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/spf13/cobra"
)

var apiCmd = &cobra.Command{
	Use:   "api",
	Short: "Run api",
	Long:  `Run api`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := config.GetStore()
		bind, _ := cmd.Flags().GetString("bind")
		if bind == "" {
			bind = cfg.GetString("api.bind")
		}

		registry := metrics.New()

		// auto migrate
		g, err := common.NewDB()
		if err != nil {
			return err
		}
		if cfg.GetBool("db.auto_migrate") {
			if err := migrate(cmd.Context(), g, "migrations", []string{}); err != nil {
				return err
			}
		}

		appEnv := cfg.GetString("app.env")
		if appEnv == "production" {
			gin.SetMode(gin.ReleaseMode)
		}
		srv, err := api.NewServer(api.WithMetricsRegistry(registry))
		if err != nil {
			return err
		}

		srv.OnShutdown(func(ctx context.Context) {
			// Close database connection if exists
			if sqlDB, err := g.DB(); err == nil {
				if err := sqlDB.Close(); err != nil {
					log.Println(err, "Error closing database connection")
				} else {
					log.Println("Database connection closed")
				}
			}
		})

		srv.GracefulRun(cmd.Context(), bind)

		return nil
	},
}

func init() {
	apiCmd.Flags().StringP("listen", "l", "", "API listen address")
	rootCmd.AddCommand(apiCmd)
}
