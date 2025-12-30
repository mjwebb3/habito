package cmd

import (
	"fmt"
	"time"

	"github.com/mjwebb3/habito/internal/habit"
	"github.com/mjwebb3/habito/internal/output"
	"github.com/mjwebb3/habito/internal/store"
	"github.com/spf13/cobra"
)

var weekCmd = &cobra.Command{
	Use:   "week",
	Short: "Show a 7-day grid of every habit",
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
			fmt.Println("no habits yet")
			return nil
		}

		days := make([]time.Time, 7)
		now := time.Now().Local()
		for i := 0; i < 7; i++ {
			days[i] = now.AddDate(0, 0, -6+i)
		}

		fmt.Printf("%-20s ", "")
		for _, d := range days {
			fmt.Printf(" %s", d.Format("Mon"))
		}
		fmt.Println()

		for _, h := range s.Habits {
			fmt.Printf("%-20s ", h.ID)
			for _, d := range days {
				marker := output.Skip()
				if h.HasDay(d.Format(habit.DateLayout)) {
					marker = output.Done()
				}
				fmt.Printf("  %s ", marker)
			}
			fmt.Println()
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(weekCmd)
}
