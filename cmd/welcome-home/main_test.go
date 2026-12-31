package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveReplacesThePreviousAudio(t *testing.T) {
	path := filepath.Join(t.TempDir(), "output", "welcome-home.mp3")
	for _, audio := range []string{"yesterday", "today"} {
		if err := save(path, []byte(audio)); err != nil {
			t.Fatal(err)
		}
	}
	saved, err := os.ReadFile(path)
	if err != nil || string(saved) != "today" {
		t.Fatalf("got %q, %v", saved, err)
	}
	if entries, err := os.ReadDir(filepath.Dir(path)); err != nil || len(entries) != 1 {
		t.Fatalf("leftover files: %v, %v", entries, err)
	}
}
