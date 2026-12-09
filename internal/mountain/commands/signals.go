package commands

import (
	"context"
	"log/slog"
	"os"
	"syscall"

	"github.com/Maximilan4/sigman"

	"lua-mountain/internal/mountain/logging"
)

func runWithShutdownSignals(parent context.Context, run func(context.Context) error) error {
	ctx, cancel := context.WithCancel(parent)
	signals := []os.Signal{os.Interrupt, syscall.SIGTERM}
	manager := sigman.New(
		sigman.Signals(signals...),
		sigman.Logger(slog.NewLogLogger(logging.DefaultLogger.Handler(), slog.LevelDebug)),
	)
	defer manager.Close()

	if err := manager.Add(func(context.Context, os.Signal, *sigman.Sigman) error {
		cancel()
		return nil
	}, signals...); err != nil {
		cancel()
		return err
	}

	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		_ = manager.Wait(ctx)
	}()
	defer func() {
		cancel()
		<-stopped
	}()

	return run(ctx)
}
