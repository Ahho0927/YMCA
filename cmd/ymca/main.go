package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"ymca/internal/app"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	if err := app.Execute(ctx, os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", app.SafeError(err))
		os.Exit(app.ExitCode(err))
	}
}
