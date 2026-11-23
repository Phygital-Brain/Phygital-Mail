//go:build !darwin

package main

// The locked folder is macOS only; elsewhere the data directory is used as it is.
func lockedDataDir(base string) (string, error) { return base, nil }

func lockedDataPath(base string) string { return base }

func closeVault() {}
