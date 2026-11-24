package main

import (
	"io"
	"os"
	"path/filepath"
	"testing"
)

// TestEraseIfAsked: a start with the erase marker deletes the data directory,
// then the marker; one without it leaves the directory alone.
func TestEraseIfAsked(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "profile")
	if err := os.MkdirAll(filepath.Join(dir, "cache"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "mail.db"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}

	eraseIfAsked(dir, io.Discard)
	if _, err := os.Stat(filepath.Join(dir, "mail.db")); err != nil {
		t.Fatalf("no marker, yet the data went: %v", err)
	}

	if err := os.WriteFile(eraseMarker(dir), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	eraseIfAsked(dir, io.Discard)
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("the data directory is still there: %v", err)
	}
	if _, err := os.Stat(eraseMarker(dir)); !os.IsNotExist(err) {
		t.Fatalf("the marker is still there: %v", err)
	}
}
