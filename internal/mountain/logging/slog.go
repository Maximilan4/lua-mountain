package logging

import (
	"log/slog"
	"os"
	"strings"

	"github.com/Maximilan4/slogan"

	"lua-mountain/internal/mountain/repository"
)

type (
	Config struct {
		Target string     `yaml:"target"`
		Format string     `yaml:"format"`
		Level  slog.Level `yaml:"level"`
	}
)

var (
	DefaultLogger = slog.Default()
)

func Init(cfg *Config) error {
	var (
		err     error
		handler slog.Handler
		target  *os.File
	)

	if cfg.Target == "" {
		target = os.Stdout
	} else if target, err = os.OpenFile(cfg.Target, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600); err != nil {
		return err
	}

	switch strings.ToLower(cfg.Format) {
	case "json":
		handler = slogan.NewJSONHandler(target, &slog.HandlerOptions{
			Level: cfg.Level,
		}, repository.RequestIdContextKey)
	case "text":
		fallthrough
	default:
		handler = slogan.NewTextHandler(target, &slog.HandlerOptions{
			Level: cfg.Level,
		}, repository.RequestIdContextKey)
	}

	DefaultLogger = slog.New(handler)
	slog.SetDefault(DefaultLogger)
	return nil
}
