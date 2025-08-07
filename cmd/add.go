package cmd

import (
	"fmt"
	"time"

	"github.com/mjwebb3/habito/internal/habit"
	"github.com/mjwebb3/habito/internal/store"
	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add [name]",
	Short: "Add a new habit",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := joinArgs(args)
		id := habit.Slug(name)
		if id == "" {
			return fmt.Errorf("habit name must contain at least one letter or digit")
		}

		path, err := store.DefaultPath()
		if err != nil {
			return err
		}
		s, err := store.Load(path)
		if err != nil {
			return err
		}
		if s.Find(id) != nil {
			return fmt.Errorf("habit %q already exists", id)
		}

		s.Habits = append(s.Habits, habit.Habit{
			ID:      id,
			Name:    name,
			Created: time.Now().UTC(),
		})
		if err := store.Save(path, s); err != nil {
			return err
		}
		fmt.Printf("added %s\n", id)
		return nil
	},
}

func joinArgs(args []string) string {
	out := args[0]
	for _, a := range args[1:] {
		out += " " + a
	}
	return out
}
