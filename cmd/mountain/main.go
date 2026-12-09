package main

import (
	"context"
	"log"
	"os"

	"github.com/Maximilan4/sigman"

	"lua-mountain/internal/mountain"
)

var (
	version = "dev"
)

func main() {
	// sigman subscribes its default manager to signals during package initialization.
	// The serve command uses its own manager for SIGINT and SIGTERM.
	if err := sigman.Default().Close(); err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	mountain.Engine.Version = version
	if err := mountain.Start(ctx, os.Args); err != nil {
		log.Fatal(err)
	}
}
