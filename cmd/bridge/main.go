package main

import (
	"context"
	"fmt"
	"os"

	"github.com/lmboltenkov/ticktick-ews-bridge/internal/app"
	"github.com/lmboltenkov/ticktick-ews-bridge/internal/app/config"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "bridge: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	cfg, err := config.LoadFromEnv()
	if err != nil {
		return err
	}

	application, err := app.NewApplication(cfg, app.Dependencies{
		Stdout: os.Stdout,
		Stderr: os.Stderr,
	})
	if err != nil {
		return err
	}

	return application.Run(context.Background(), args)
}
