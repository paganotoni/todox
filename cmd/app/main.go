package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"todox/internal"

	// sqlite3 driver
	_ "github.com/mattn/go-sqlite3"
	"go.leapkit.dev/core/env"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	if err := env.Load(); err != nil {
		slog.Error("error loading .env file", "error", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv := internal.New()
	slog.Info(fmt.Sprintf("> Starting todox at %s", srv.Addr()))
	if err := srv.ListenAndServe(ctx); err != nil {
		slog.Error("server exited with error", "error", err)
		os.Exit(1)
	}
}
