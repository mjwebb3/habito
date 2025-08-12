package cmd

import (
	"fmt"
	"time"

	"github.com/mjwebb3/habito/internal/habit"
	"github.com/mjwebb3/habito/internal/store"
	"github.com/spf13/cobra"
)

var doneCmd = &cobra.Command{
	Use:   "done [habit]",
	Short: "Mark a habit done for today",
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
			return fmt.Errorf("no habit %q (run `habito list` to see your habits)", id)
		}
		today := time.Now().Format(habit.DateLayout)
		if h.HasDay(today) {
			fmt.Printf("%s already done today\n", id)
			return nil
		}
		h.Mark(today)
		if err := store.Save(path, s); err != nil {
			return err
		}
		fmt.Printf("done: %s\n", id)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(doneCmd)
}
