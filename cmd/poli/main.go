package main

import (
	"context"
	"os"
	"os/signal"
	"time"

	"github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/cli"
	"github.com/Gatumbac/poliharness/internal/demo"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := cli.Run(ctx, os.Args[1:], os.Stdout, os.Stderr, cli.Dependencies{
		NewDemo: demo.New,
		Now:     time.Now,
		Source:  func(t time.Time) academic.Source { return demo.NewCoursework(t) },
	})
	stop()
	os.Exit(code)
}
