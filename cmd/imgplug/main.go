// Command imgplug generates images, video, and speech through provider files.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/djyde/vibetoken-cli/internal/cli"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := cli.Execute(ctx, version)
	stop()
	os.Exit(code)
}
