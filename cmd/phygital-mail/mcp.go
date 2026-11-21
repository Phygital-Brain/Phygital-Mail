package main

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/Phygital-Brain/phygital-mail/app"
	"github.com/Phygital-Brain/phygital-mail/mcpserver"
	"github.com/Phygital-Brain/phygital-mail/rpc"
	"github.com/Phygital-Brain/phygital-mail/rpcbind"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// mcpCmd runs `phygital-mail mcp [--data-dir DIR]`: an MCP server on stdin and
// stdout, bridged to the running Phygital Mail as the mcp role, until stdin closes
// or ctx ends. Without a running Phygital Mail it exits 2; losing it, 1.
func mcpCmd(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := newFlagSet("phygital-mail mcp", stderr)
	dataDir := fs.String("data-dir", "", "")
	if code, ok := parse(fs, args); !ok {
		return code
	}
	if fs.NArg() > 0 {
		fs.Usage()
		return 2
	}
	dir, err := dataDirOr(*dataDir)
	if err != nil {
		fmt.Fprintln(stderr, "phygital-mail:", err)
		return 1
	}
	c, err := rpc.Dial(dir, rpc.RoleMCP, "phygital-mail-mcp/"+app.Version, rpcbind.NewCodec())
	if err != nil {
		fmt.Fprintf(stderr, "phygital-mail mcp: Phygital Mail is not running, or its Local API is off (%v)\n", err)
		return 2
	}
	defer c.Close()
	// Phygital Mail quit or restarted (an update): end, so the host shows this server
	// stopped and can start it again, rather than every call failing.
	rctx, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() {
		select {
		case <-c.Done():
			cancel()
		case <-rctx.Done():
		}
	}()
	err = mcpserver.New(c, app.Version).Run(rctx, &mcp.IOTransport{Reader: io.NopCloser(stdin), Writer: nopWriteCloser{stdout}})
	select {
	case <-c.Done():
		if ctx.Err() == nil {
			fmt.Fprintln(stderr, "phygital-mail mcp: lost the connection to Phygital Mail (it quit or restarted)")
			return 1
		}
	default:
	}
	if err != nil && ctx.Err() == nil && !errors.Is(err, io.EOF) {
		fmt.Fprintln(stderr, "phygital-mail mcp:", err)
		return 1
	}
	return 0
}

type nopWriteCloser struct{ io.Writer }

func (nopWriteCloser) Close() error { return nil }
