package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
)

// "Delete all my data" (Settings › Security) in two steps. The interface
// asks the backend to delete every keychain entry (core.Service.EraseSecrets),
// writes the erase marker beside the data directory and relaunches, stopping
// its backend even under Always keep receiving. The next start, before
// anything opens the directory, finds the marker and deletes the rest
// (eraseIfAsked). Deleting at start, not on the way out, is what makes it safe:
// no process holds the data any more, and a step that fails is tried again
// at the next start, because the marker goes last.

// erasing is set once the user confirmed: the quit under way stops the
// backend for good (replaceBackend), not only when the interface started it.
var erasing atomic.Bool

// eraseMarker is the file that asks the next start to delete dir: beside dir,
// never in it, so it outlives an encrypted folder that will not open.
func eraseMarker(dir string) string { return filepath.Clean(dir) + ".erase" }

// EraseAllData is app.Platform's: it deletes the keychain entries through
// the backend, then leaves the files to the next start. On an error nothing
// else happened and the app keeps running. Blocks: call it off the UI thread.
func (p *platform) EraseAllData() error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if err := p.svc.EraseSecrets(ctx); err != nil {
		return err
	}
	if err := os.WriteFile(eraseMarker(p.dataDir), nil, 0o600); err != nil {
		return err
	}
	p.onUI(func() {
		erasing.Store(true)
		mygo.App.Relaunch()
	})
	return nil
}

// eraseIfAsked deletes dir when its erase marker is there: on macOS the locked
// folder's image and Keychain key first (eraseLocked), then dir, then, for the
// default directory, what the system keeps for the app (eraseSystemData).
// Then the marker. A failure leaves the marker for the next start.
func eraseIfAsked(dir string, stderr io.Writer) {
	marker := eraseMarker(dir)
	if _, err := os.Stat(marker); err != nil {
		return
	}
	err := eraseLocked(dir)
	if err == nil {
		err = os.RemoveAll(dir)
	}
	if err != nil {
		fmt.Fprintln(stderr, "phygital-mail: delete all data:", err)
		return
	}
	if singleInstance(dir) {
		eraseSystemData()
	}
	if err := os.Remove(marker); err != nil {
		fmt.Fprintln(stderr, "phygital-mail: delete all data:", err)
	}
}

// dataPathOr is dataDirOr's directory without opening it: the path
// eraseIfAsked checks before anything else touches the data.
func dataPathOr(dir string) (string, error) {
	if dir != "" {
		return filepath.Abs(dir)
	}
	return defaultDataPath()
}
