package cmd

import (
	"fmt"
	"time"

	"github.com/mjwebb3/habito/internal/habit"
	"github.com/mjwebb3/habito/internal/output"
	"github.com/mjwebb3/habito/internal/store"
	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show today's status across all habits",
	RunE: func(cmd *cobra.Command, args []string) error {
		path, err := store.DefaultPath()
		if err != nil {
			return err
		}
		s, err := store.Load(path)
		if err != nil {
			return err
		}
		today := time.Now().Format(habit.DateLayout)
		fmt.Printf("today (%s):\n", today)
		for _, h := range s.Habits {
			marker := output.Skip()
			if h.HasDay(today) {
				marker = output.Done()
			}
			fmt.Printf("  %s  %s\n", marker, h.ID)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(statusCmd)
}
