package cmd

import (
	"fmt"
	"time"

	"github.com/mjwebb3/habito/internal/habit"
	"github.com/mjwebb3/habito/internal/store"
	"github.com/spf13/cobra"
)

var streakCmd = &cobra.Command{
	Use:   "streak [habit]",
	Short: "Print current and longest streak for a habit",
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
		cur := habit.CurrentStreak(h, time.Now())
		best := habit.LongestStreak(h)
		fmt.Printf("%s: %d day(s) current, %d day(s) best\n", id, cur, best)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(streakCmd)
}
