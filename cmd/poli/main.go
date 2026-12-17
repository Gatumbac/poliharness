package main

import (
	"context"
	"os"
	"os/signal"
	"time"

	"github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/cli"
	"github.com/Gatumbac/poliharness/internal/config"
	"github.com/Gatumbac/poliharness/internal/demo"
	"github.com/Gatumbac/poliharness/internal/workspace"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := cli.Run(ctx, os.Args[1:], os.Stdout, os.Stderr, cli.Dependencies{
		NewDemo: demo.New,
		Workspace: func() (*workspace.Service, error) {
			store, e := config.New(".")
			if e != nil {
				return nil, e
			}
			return workspace.New(store, ".", "demo", "demo")
		},
		Now:    time.Now,
		Source: func(t time.Time) academic.Source { return demo.NewCoursework(t) },
	})
	stop()
	os.Exit(code)
}
