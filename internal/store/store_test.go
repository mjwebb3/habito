package store

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mjwebb3/habito/internal/habit"
)

func tempPath(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	return filepath.Join(dir, "store.json")
}

func TestLoad_MissingFile(t *testing.T) {
	s, err := Load(filepath.Join(t.TempDir(), "nope.json"))
	if err != nil {
		t.Fatalf("expected nil err for missing file, got %v", err)
	}
	if len(s.Habits) != 0 {
		t.Errorf("expected empty store, got %d habits", len(s.Habits))
	}
}

func TestSaveLoad_RoundTrip(t *testing.T) {
	p := tempPath(t)
	in := &Store{Habits: []habit.Habit{
		{ID: "walk", Name: "Walk", Days: []string{"2025-08-01"}},
	}}
	if err := Save(p, in); err != nil {
		t.Fatal(err)
	}
	out, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Habits) != 1 || out.Habits[0].ID != "walk" {
		t.Errorf("round trip mismatch: %+v", out)
	}
}

func TestRemove(t *testing.T) {
	s := &Store{Habits: []habit.Habit{
		{ID: "a"}, {ID: "b"}, {ID: "c"},
	}}
	if !s.Remove("b") {
		t.Fatal("expected remove to return true")
	}
	if len(s.Habits) != 2 || s.Find("b") != nil {
		t.Errorf("b not removed: %+v", s)
	}
	if s.Remove("nope") {
		t.Error("expected remove of missing id to return false")
	}
}

func TestSave_AtomicTmpCleared(t *testing.T) {
	p := tempPath(t)
	if err := Save(p, &Store{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p + ".tmp"); !os.IsNotExist(err) {
		t.Errorf("tmp file should be gone after rename, stat err = %v", err)
	}
}
