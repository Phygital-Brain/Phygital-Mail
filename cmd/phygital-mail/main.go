// Command phygital-mail is the Phygital Mail desktop app, its headless server and the
// command-line client of its Local API (see run).
//
// Release builds take the version Settings › About and --version show from
// mygo.config.ts, which `mygo build` packages with the app.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/Phygital-Brain/phygital-mail/app"
	"github.com/egoist/mygo"
)

// main turns SIGINT and SIGTERM (Ctrl-C on Windows) into cancelling run's ctx.
func main() {
	inMain = true
	if v := mygo.App.Version(); v != "" {
		app.Version = v
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := run(ctx, os.Args[1:], os.Stdin, os.Stdout, os.Stderr)
	stop()
	closeVault() // locks the data again, unless another Phygital Mail process still uses it
	os.Exit(code)
}
