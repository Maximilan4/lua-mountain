package server

import (
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	slogecho "github.com/samber/slog-echo/v2"

	"lua-mountain/internal/mountain/logging"
)

type (
	Config struct {
		Address string `yaml:"address"`
		Port    string `yaml:"port"`
	}
)

func Init() *echo.Echo {
	e := echo.NewWithConfig(echo.Config{Logger: logging.DefaultLogger})

	e.Use(
		slogecho.New(logging.DefaultLogger),
		middleware.RequestID(),
		middleware.Recover(),
	)

	return e
}
