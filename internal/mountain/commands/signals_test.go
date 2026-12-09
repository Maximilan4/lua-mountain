//go:build unix

package commands

import (
	"context"
	"errors"
	"os"
	"syscall"
	"testing"
	"time"
)

func TestRunWithShutdownSignalsCancelsServerContext(t *testing.T) {
	process, err := os.FindProcess(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	for _, signal := range []os.Signal{os.Interrupt, syscall.SIGTERM} {
		t.Run(signal.String(), func(t *testing.T) {
			parent, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			serverErr := errors.New("server stopped")
			err := runWithShutdownSignals(parent, func(ctx context.Context) error {
				if err := process.Signal(signal); err != nil {
					return err
				}
				<-ctx.Done()
				if ctx.Err() != context.Canceled {
					return ctx.Err()
				}
				return serverErr
			})
			if !errors.Is(err, serverErr) {
				t.Errorf("runWithShutdownSignals() = %v, want %v", err, serverErr)
			}
		})
	}
}
