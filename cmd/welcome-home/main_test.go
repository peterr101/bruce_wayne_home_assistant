package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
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

func TestIsWeekend(t *testing.T) {
	home, err := time.LoadLocation(homeTimezone)
	if err != nil {
		t.Fatal(err)
	}
	for now, want := range map[time.Time]bool{
		time.Date(2027, 1, 1, 23, 59, 0, 0, home): false, // Friday at home, already Saturday in UTC.
		time.Date(2027, 1, 2, 0, 0, 0, 0, home):   true,
		time.Date(2027, 1, 3, 23, 59, 0, 0, home): true, // Sunday at home, already Monday in UTC.
		time.Date(2027, 1, 4, 0, 0, 0, 0, home):   false,
	} {
		if got := isWeekend(now); got != want {
			t.Errorf("%s: got %t", now.Format("Monday 15:04"), got)
		}
	}
}
