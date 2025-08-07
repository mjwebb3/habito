package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "habito",
	Short: "A small CLI habit tracker",
	Long: `habito tracks daily habits in a single JSON file under ~/.habito/.

No accounts, no servers, no telemetry. Just a list of things you're trying
to do and the days you did them.`,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(addCmd)
}
