//go:build !darwin

package main

// The locked folder is macOS only; elsewhere the data directory is used as it is.
func lockedDataDir(base string) (string, error) { return base, nil }

func lockedDataPath(base string) string { return base }

func closeVault() {}

// eraseLocked has no locked folder to delete off macOS (erase.go).
func eraseLocked(string) error { return nil }

// eraseSystemData: off macOS the app keeps nothing outside its data directory.
func eraseSystemData() {}
