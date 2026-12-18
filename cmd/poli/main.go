package main

import (
	"context"
	"github.com/Gatumbac/poliharness/internal/credentials"
	"github.com/Gatumbac/poliharness/internal/private"
	"github.com/Gatumbac/poliharness/internal/provider"
	"github.com/Gatumbac/poliharness/internal/provider/builtin"
	"golang.org/x/term"
	"io"
	"os"
	"os/signal"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/cli"
	"github.com/Gatumbac/poliharness/internal/config"
	"github.com/Gatumbac/poliharness/internal/demo"
	"github.com/Gatumbac/poliharness/internal/workspace"
)

var version = cli.DefaultVersion

func main() {
	os.Exit(run(os.Args[1:]))
}

func runCLI(args []string) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	return cli.Run(ctx, args, os.Stdout, os.Stderr, cli.Dependencies{
		Version:     version,
		NewDemo:     demo.New,
		Interactive: func() bool { return term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stderr.Fd())) },
		Read:        readTerminal,
		Provider:    newProvider,
		Workspace:   newWorkspace,
		Now:         time.Now,
		Source:      newSource,
	})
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
		case 4:
			return "", io.EOF
		case 3:
			return "", context.Canceled
		case '\r', '\n':
			if !utf8.Valid(line) {
				return "", io.ErrUnexpectedEOF
			}
			return string(line), nil
		case 8, 127:
			if len(line) > 0 {
				_, size := utf8.DecodeLastRune(line)
				line = line[:len(line)-size]
				if !hidden {
					os.Stderr.WriteString("\b \b")
				}
			}
		default:
			if b[0] < 32 {
				return "", io.ErrUnexpectedEOF
			}
			line = append(line, b[0])
			if !hidden && utf8.Valid(line) {
				r, _ := utf8.DecodeLastRune(line)
				if !unicode.IsControl(r) && !unicode.Is(unicode.Cf, r) {
					os.Stderr.WriteString(string(r))
				}
			}
		}
	}
	return "", io.ErrShortBuffer
}

func newProvider() (*provider.Service, error) {
	dir, e := private.New()
	if e != nil {
		return nil, e
	}
	registry, e := builtin.Registry()
	if e != nil {
		return nil, e
	}
	return provider.New(config.Settings{Dir: dir, ValidModel: registry.ValidModel}, credentials.FileStore{Dir: dir}, registry), nil
}

func newWorkspace() (*workspace.Service, error) {
	store, e := config.New(".")
	if e != nil {
		return nil, e
	}
	return workspace.New(store, ".", "demo", "demo")
}
func newSource(t time.Time) academic.Source { return demo.NewCoursework(t) }

func newLocalWorkspace() (*workspace.Service, error) {
	store, err := config.New(".")
	if err != nil {
		return nil, err
	}
	return workspace.NewLocal(store, ".")
}
