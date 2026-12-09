package mountain

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/urfave/cli/v2"

	"lua-mountain/internal/mountain/logging"
	"lua-mountain/internal/mountain/repository"
)

func TestExplicitConfigSetsLogFormatAndLevel(t *testing.T) {
	for _, format := range []string{"text", "json"} {
		t.Run(format, func(t *testing.T) {
			defaultLogger, processLogger := logging.DefaultLogger, slog.Default()
			t.Cleanup(func() {
				logging.DefaultLogger = defaultLogger
				slog.SetDefault(processLogger)
			})
			dir := t.TempDir()
			configPath := filepath.Join(dir, "config.yaml")
			logPath := filepath.Join(dir, "mountain.log")
			config := fmt.Sprintf("logs:\n  format: %s\n  level: WARN\n  target: %q\n", format, logPath)
			if err := os.WriteFile(configPath, []byte(config), 0600); err != nil {
				t.Fatal(err)
			}
			flags := flag.NewFlagSet("mountain", flag.ContinueOnError)
			flags.String("config", configPath, "")
			if err := onBefore(cli.NewContext(Engine, flags, nil)); err != nil {
				t.Fatal(err)
			}

			ctx := context.WithValue(context.Background(), repository.RequestIdContextKey, "test-request")
			logger := logging.DefaultLogger.With(slog.String("storage", "nexus"))
			logger.InfoContext(ctx, "below minimum level")
			logger.WarnContext(ctx, "storage warning")

			data, err := os.ReadFile(logPath)
			if err != nil {
				t.Fatal(err)
			}
			wantID := "id=test-request"
			if format == "json" {
				wantID = `"id":"test-request"`
			}
			if output := string(data); !strings.Contains(output, "storage warning") || !strings.Contains(output, wantID) || strings.Contains(output, "below minimum level") {
				t.Errorf("unexpected %s log output: %s", format, output)
			}
		})
	}
}
