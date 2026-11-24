package main

import (
	"cmp"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Phygital-Brain/phygital-mail/app"
	"github.com/Phygital-Brain/phygital-mail/core/plugins"
)

const usage = `usage:
  phygital-mail [--data-dir DIR]                                the desktop app
  phygital-mail --headless [--data-dir DIR]                     serve the Local API without a window
  phygital-mail call [--data-dir DIR] METHOD [JSON_ARGS_ARRAY]  call the running Phygital Mail once
  phygital-mail mcp [--data-dir DIR]                            an MCP server on stdio for agents: read mail, write drafts
  phygital-mail dev-sync-db                                    replace the dev database from production (stop both first)
  phygital-mail --version
`

// run is the whole command: it returns the exit code, and ends what it
// started when ctx is cancelled. Usage errors exit 2.
func run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "dev-sync-db" {
		return devSyncDB(ctx, args[1:], stdout, stderr)
	}
	if len(args) > 0 && args[0] == "call" {
		return call(ctx, args[1:], stdout, stderr)
	}
	if len(args) > 0 && args[0] == "mcp" {
		return mcpCmd(ctx, args[1:], stdin, stdout, stderr)
	}
	if len(args) > 0 && args[0] == "plugin-host" { // a native plugin's process (core/plugins/native_host.go)
		return plugins.ServeNative(args[1:], stdin, stdout, stderr)
	}
	args = slices.DeleteFunc(slices.Clone(args), func(a string) bool { return strings.HasPrefix(a, "-psn_") }) // from macOS LaunchServices
	fs := newFlagSet("phygital-mail", stderr)
	isHeadless := fs.Bool("headless", false, "")
	uiStarted := fs.Bool(uiStartedFlag, false, "") // not in usage: the interface marks the backend it starts
	open := fs.String("open", app.OpenWindow, "")  // not in usage: what the backend starts the interface for (uiCmd)
	version := fs.Bool("version", false, "")
	dataDir := fs.String("data-dir", "", "")
	if code, ok := parse(fs, args); !ok {
		return code
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "phygital-mail: unknown command %q\n", fs.Arg(0))
		fs.Usage()
		return 2
	}
	if *version {
		fmt.Fprintln(stdout, "phygital-mail", app.Version)
		return 0
	}
	if path, err := dataPathOr(*dataDir); err == nil {
		eraseIfAsked(path, stderr) // before anything opens it: "Delete all my data" (erase.go)
	}
	dir, err := dataDirOr(*dataDir)
	if err != nil {
		fmt.Fprintln(stderr, "phygital-mail:", err)
		return 1
	}
	if *isHeadless {
		return headless(ctx, dir, stderr, *uiStarted)
	}
	return gui(ctx, dir, *open)
}

// openArg is what a launch's args ask the interface to open (--open, as run
// parses it), app.OpenWindow when nothing: a second launch hands them to the
// running interface (OnSecondInstance).
func openArg(args []string) string {
	for i, a := range args {
		name, v, eq := strings.Cut(strings.TrimLeft(a, "-"), "=")
		if name != "open" || !strings.HasPrefix(a, "-") {
			continue
		}
		if !eq && i+1 < len(args) {
			v = args[i+1]
		}
		return cmp.Or(v, app.OpenWindow)
	}
	return app.OpenWindow
}

func newFlagSet(name string, stderr io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { fmt.Fprint(stderr, usage) }
	return fs
}

// parse parses args; when it fails, code is the exit code (0 for -h).
func parse(fs *flag.FlagSet, args []string) (code int, ok bool) {
	err := fs.Parse(args)
	if errors.Is(err, flag.ErrHelp) {
		return 0, false
	}
	return 2, err == nil
}

// dataDirOr is dir made absolute and clean (a later change of working
// directory, or a copied MCP config, must not move it), or defaultDataDir
// if dir is empty.
func dataDirOr(dir string) (string, error) {
	if dir != "" {
		abs, err := filepath.Abs(dir)
		if err != nil {
			return "", err
		}
		// The locked folder's mount path, given by hand (the backend the
		// window starts, a copied MCP config): open the locked folder first,
		// or the data would be written, unencrypted, into the empty folder
		// under it.
		if def, err := productionDataPath(); err == nil && filepath.Clean(def) == abs {
			return productionDataDir()
		}
		return abs, nil
	}
	return defaultDataDir()
}
