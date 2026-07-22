package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"

	"github.com/minhngo248/ate-tui/internal/ateclient"
	"github.com/minhngo248/ate-tui/internal/config"
	"github.com/minhngo248/ate-tui/internal/ui"
	"github.com/minhngo248/ate-tui/internal/version"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "version" {
		fmt.Println(version.String())
		return
	}

	_, sourceFile, _, ok := runtime.Caller(0)
	if !ok {
		fmt.Fprintln(os.Stderr, "config error: cannot locate ate-tui source directory")
		os.Exit(1)
	}
	envPath := filepath.Join(filepath.Dir(sourceFile), ".env")

	cfg, err := config.Load(envPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "config error: %v\n", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	client, err := ateclient.New(ctx, cfg.GatewayURL, cfg.Token)
	if err != nil {
		fmt.Fprintf(os.Stderr, "client error: %v\n", err)
		os.Exit(1)
	}
	defer client.Close()

	if err := ui.New(client, cfg.RefreshInterval).Run(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "ui error: %v\n", err)
		os.Exit(1)
	}
}
