package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/mjwebb3/habito/internal/habit"
	"github.com/mjwebb3/habito/internal/store"
	"github.com/spf13/cobra"
)

var removeForce bool

var removeCmd = &cobra.Command{
	Use:     "remove [habit]",
	Aliases: []string{"rm"},
	Short:   "Delete a habit and its history",
	Args:    cobra.ExactArgs(1),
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
		if s.Find(id) == nil {
			return fmt.Errorf("no habit %q", id)
		}

		if !removeForce {
			fmt.Fprintf(os.Stderr, "delete %s and all its history? [y/N] ", id)
			r := bufio.NewReader(os.Stdin)
			line, _ := r.ReadString('\n')
			line = strings.TrimSpace(strings.ToLower(line))
			if line != "y" && line != "yes" {
				fmt.Println("cancelled")
				return nil
			}
		}

		s.Remove(id)
		if err := store.Save(path, s); err != nil {
			return err
		}
		fmt.Printf("removed %s\n", id)
		return nil
	},
}

func init() {
	removeCmd.Flags().BoolVarP(&removeForce, "force", "f", false, "skip confirmation")
	rootCmd.AddCommand(removeCmd)
}
