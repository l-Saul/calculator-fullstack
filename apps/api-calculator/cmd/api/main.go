// Command api starts the calculator HTTP service.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/l-Saul/calculator-fullstack/apps/api-calculator/internal/config"
	"github.com/l-Saul/calculator-fullstack/apps/api-calculator/internal/httpapi"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	if err := run(logger); err != nil {
		logger.Error("server stopped with error", "error", err)
		os.Exit(1)
	}
}

// run wires the service and blocks until Ctrl+C or SIGTERM starts a
// graceful shutdown. It is separate from main so deferred calls run
// before os.Exit.
func run(logger *slog.Logger) error {
	cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	router := httpapi.NewRouter(logger, cfg.StaticDir)
	server := httpapi.NewServer(cfg.Addr(), router, logger)

	return server.Run(ctx)
}
