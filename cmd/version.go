package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// Version is set at build time via -ldflags in release builds.
var Version = "0.2.0"

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print habito version",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("habito %s\n", Version)
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
