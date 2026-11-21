package main

import (
	"os"
	"path/filepath"
	"runtime"

	"github.com/egoist/mygo"
)

// productionDataDir is Phygital Mail's data directory: the system's per-user config
// directory joined with "Phygital Mail", except on Windows, where it is .phygital-mail in the
// home directory: an MSIX redirects what it creates under %APPDATA% into its
// private store, where the CLI and the Local API socket cannot reach it.
// It needs neither a running App nor a display.
func productionDataDir() (string, error) {
	mygo.App.SetName("Phygital Mail")
	if runtime.GOOS == "windows" {
		home, err := os.UserHomeDir()
		return filepath.Join(home, ".phygital-mail"), err
	}
	base, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return "", err
	}
	// On macOS the data lives in the locked folder (vault_darwin.go): an
	// encrypted disk image under base, opened with a key from the Keychain.
	return lockedDataDir(base)
}

func defaultDataDir() (string, error) {
	dir, err := productionDataDir()
	if mygo.IsDev() {
		dir += "-dev"
	}
	return dir, err
}

// singleInstance: a GUI on dir takes mygo's single-instance lock, which is
// per user, not per directory. Only the production directory does; a GUI on
// another one runs beside it, guarded by that directory's owner lock.
func singleInstance(dir string) bool {
	def, err := productionDataDir()
	return err == nil && filepath.Clean(def) == filepath.Clean(dir)
}

// externalDir is where an agent gateway such as magpie writes what Phygital Mail
// mirrors (ADR 0041): ~/.phygital-mail/external, one path on every system because the
// gateway's plugin cannot tell them apart. Only the default data directory
// reads it: another one is a test's or a second profile's.
func externalDir(dataDir string) string {
	def, err := defaultDataDir()
	home, herr := os.UserHomeDir()
	if err != nil || herr != nil || filepath.Clean(def) != filepath.Clean(dataDir) {
		return ""
	}
	return filepath.Join(home, ".phygital-mail", "external")
}
