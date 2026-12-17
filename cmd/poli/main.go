package main

import (
	"context"
	"github.com/Gatumbac/poliharness/internal/credentials"
	"github.com/Gatumbac/poliharness/internal/private"
	"github.com/Gatumbac/poliharness/internal/provider"
	"github.com/Gatumbac/poliharness/internal/provider/gemini"
	"golang.org/x/term"
	"io"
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
		Read:    readTerminal,
		Provider: func() (*provider.Service, error) {
			dir, e := private.New()
			if e != nil {
				return nil, e
			}
			return provider.New(config.Settings{Dir: dir}, credentials.FileStore{Dir: dir}, gemini.New()), nil
		},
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

// Raw mode makes Ctrl+C observable even when the process handles SIGINT.
func readTerminal(hidden bool) (string, error) {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return "", io.EOF
	}
	state, e := term.MakeRaw(fd)
	if e != nil {
		return "", e
	}
	defer term.Restore(fd, state)
	var line []byte
	var b [1]byte
	for len(line) <= 4096 {
		if _, e = io.ReadFull(os.Stdin, b[:]); e != nil {
			return "", e
		}
		switch b[0] {
		case 3, 4:
			return "", context.Canceled
		case '\r', '\n':
			return string(line), nil
		case 8, 127:
			if len(line) > 0 {
				line = line[:len(line)-1]
				if !hidden {
					os.Stderr.WriteString("\b \b")
				}
			}
		default:
			if b[0] < 32 {
				return "", io.EOF
			}
			line = append(line, b[0])
			if !hidden {
				os.Stderr.Write(b[:])
			}
		}
	}
	return "", io.EOF
}
