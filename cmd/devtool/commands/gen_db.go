package commands

import (
	"app/common"

	"github.com/spf13/cobra"
	"gorm.io/gen"
)

var gendbCmd = &cobra.Command{
	Use:   "gen:db",
	Short: "Generate database schema",
	Long:  `Generate database schema.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		g := gen.NewGenerator(gen.Config{
			OutPath:           "db",
			Mode:              gen.WithDefaultQuery | gen.WithQueryInterface,
			OutFile:           "gen.go",
			ModelPkgPath:      "models",
			WithUnitTest:      false,
			FieldNullable:     false,
			FieldCoverable:    false,
			FieldSignable:     false,
			FieldWithIndexTag: false,
			FieldWithTypeTag:  false,
		})

		db, err := common.NewDB()
		if err != nil {
			return err
		}

		g.UseDB(db)

		userTable := g.GenerateModel("users", gen.FieldJSONTag("password_hash", "-"))

		g.ApplyBasic(
			userTable,
		)

		g.Execute()
		return nil
	},
}
