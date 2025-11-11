package commands

import "github.com/spf13/cobra"

var rootCmd = &cobra.Command{
	Use:   "app",
	Short: "Run app",
	Long:  `Run app`,
}

func init() {
	rootCmd.AddCommand(migrateCmd)
	rootCmd.AddCommand(apiCmd)

	rootCmd.RunE = apiCmd.RunE
}

func Execute() error {
	return rootCmd.Execute()
}
