package database

import (
	"path/filepath"
	"testing"
	"time"
)

// The limit must never cut a directory used today in favour of older, busier ones.
func TestGetFrequentDirsKeepsTheLast24HoursWithinTheLimit(t *testing.T) {
	db, err := NewWithPath(filepath.Join(t.TempDir(), "kenno.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	seed := func(path string, frequency int, age time.Duration) {
		if err := db.UpsertDirUsage(&DirUsage{Path: path, Frequency: frequency, LastSeen: time.Now().Add(-age)}); err != nil {
			t.Fatal(err)
		}
	}
	seed("~/busy-a", 500, 25*time.Hour)
	seed("~/busy-b", 500, 25*time.Hour)
	seed("~/today", 1, 23*time.Hour)

	dirs, err := db.GetFrequentDirs(1)
	if err != nil {
		t.Fatal(err)
	}
	if len(dirs) != 1 || dirs[0].Path != "~/today" {
		t.Errorf("GetFrequentDirs(1) = %+v, want only ~/today", dirs)
	}
}
