package cmd

import (
	"fmt"
	"time"

	"github.com/mjwebb3/habito/internal/habit"
	"github.com/mjwebb3/habito/internal/store"
	"github.com/spf13/cobra"
)

var undoneCmd = &cobra.Command{
	Use:   "undone [habit]",
	Short: "Unmark today for a habit (in case you fat-fingered `done`)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := habit.Slug(args[0])
		path, err := store.DefaultPath()
		if err != nil {
			return err
		}
		s, err := store.Load(path)
		if err != nil {
			return err
		}
		h := s.Find(id)
		if h == nil {
			return fmt.Errorf("no habit %q", id)
		}
		today := time.Now().Format(habit.DateLayout)
		if !h.HasDay(today) {
			fmt.Printf("%s wasn't marked today, nothing to do\n", id)
			return nil
		}
		h.Unmark(today)
		if err := store.Save(path, s); err != nil {
			return err
		}
		fmt.Printf("undone: %s\n", id)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(undoneCmd)
}
