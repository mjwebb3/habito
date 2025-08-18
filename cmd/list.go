package cmd

import (
	"fmt"

	"github.com/mjwebb3/habito/internal/store"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List every habit",
	RunE: func(cmd *cobra.Command, args []string) error {
		path, err := store.DefaultPath()
		if err != nil {
			return err
		}
		s, err := store.Load(path)
		if err != nil {
			return err
		}
		if len(s.Habits) == 0 {
			fmt.Println("no habits yet — try `habito add \"morning walk\"`")
			return nil
		}
		for _, h := range s.Habits {
			fmt.Printf("%-20s  %d day(s) recorded\n", h.ID, len(h.Days))
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
