package commands

import "github.com/spf13/cobra"

var rootCmd = &cobra.Command{
	Use: "devtool",
}

func init() {
	rootCmd.AddCommand(migrationCmd)
	rootCmd.AddCommand(gendbCmd)
}

func Execute() error {
	return rootCmd.Execute()
}
