package commands

import (
	"app/common"
	"context"

	"github.com/pressly/goose/v3"
	"github.com/spf13/cobra"
	"gorm.io/gorm"
)

var migrateCmd = &cobra.Command{
	Use:   "migrate [up|down|status|version]",
	Short: "Run migrations",
	Long:  `Run migrations that have not been applied.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			args = []string{"up"}
		}
		arg := args[0]
		dir, _ := cmd.Flags().GetString("dir")

		g, err := common.NewDB()
		if err != nil {
			return err
		}
		if arg == "up" {
			return migrate(cmd.Context(), g, dir, args[1:])
		}
		db, err := g.DB()
		if err != nil {
			return err
		}

		// Cho phép chạy các migration không liên tục
		// https://pressly.github.io/goose/documentation/provider/#withallowoutoforder
		goose.WithAllowOutofOrder(true)
		goose.WithNoColor(false)

		return goose.RunContext(cmd.Context(), arg, db, dir, args[1:]...)
	},
}

func init() {
	migrateCmd.Flags().StringP("dir", "d", "migrations", "Migration directory")
}

func migrate(ctx context.Context, g *gorm.DB, dir string, args []string) error {
	db, err := g.DB()
	if err != nil {
		return err
	}

	// Cho phép chạy các migration không liên tục
	// https://pressly.github.io/goose/documentation/provider/#withallowoutoforder
	goose.WithAllowOutofOrder(true)
	goose.WithNoColor(false)

	return goose.RunContext(ctx, "up", db, dir, args...)
}
