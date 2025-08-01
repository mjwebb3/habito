package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/mjwebb3/habito/internal/habit"
)

// Store holds every habit known to habito.
type Store struct {
	Habits []habit.Habit `json:"habits"`
}

// Load reads the JSON file at path, returning an empty Store if it does not
// yet exist (so a fresh user can run `habito add` without an init step).
func Load(path string) (*Store, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return &Store{}, nil
	}
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return &Store{}, nil
	}
	var s Store
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return &s, nil
}

// Save writes the store atomically: tmp file, then rename.
func Save(path string, s *Store) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// Find returns a pointer to the habit with the given id, or nil.
func (s *Store) Find(id string) *habit.Habit {
	for i := range s.Habits {
		if s.Habits[i].ID == id {
			return &s.Habits[i]
		}
	}
	return nil
}

// Remove deletes a habit by id. Returns true if anything was removed.
func (s *Store) Remove(id string) bool {
	for i, h := range s.Habits {
		if h.ID == id {
			s.Habits = append(s.Habits[:i], s.Habits[i+1:]...)
			return true
		}
	}
	return false
}
