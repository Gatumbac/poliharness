package main

import (
	"context"
	"github.com/Gatumbac/poliharness/internal/credentials"
	"github.com/Gatumbac/poliharness/internal/private"
	"github.com/Gatumbac/poliharness/internal/provider"
	"github.com/Gatumbac/poliharness/internal/provider/builtin"
	"github.com/muesli/cancelreader"
	"golang.org/x/term"
	"io"
	"os"
	"runtime/debug"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/cli"
	"github.com/Gatumbac/poliharness/internal/config"
	"github.com/Gatumbac/poliharness/internal/demo"
	"github.com/Gatumbac/poliharness/internal/interaction"
	"github.com/Gatumbac/poliharness/internal/lms/canvas"
	"github.com/Gatumbac/poliharness/internal/workspace"
)

var (
	version = cli.DefaultVersion
	commit  = ""
	date    = ""
)

func buildVersion() string {
	v := strings.TrimSpace(version)
	if v == "" {
		v = cli.DefaultVersion
	}
	c := strings.TrimSpace(commit)
	if v != cli.DefaultVersion {
		if c != "" {
			if len(c) > 7 {
				c = c[:7]
			}
			return v + " (" + c + ")"
		}
		return v
	}
	if c == "" {
		if info, ok := debug.ReadBuildInfo(); ok {
			var rev string
			var dirty bool
			for _, s := range info.Settings {
				switch s.Key {
				case "vcs.revision":
					rev = s.Value
				case "vcs.modified":
					dirty = s.Value == "true"
				}
			}
			if rev != "" {
				if len(rev) > 7 {
					rev = rev[:7]
				}
				c = rev
				if dirty {
					c += "-dirty"
				}
			}
		}
	}
	if c != "" {
		return v + " (" + c + ")"
	}
	return v
}

func main() {
	os.Exit(dispatch(os.Args[1:], authenticateCampus, openCampusSettings))
}

func authenticateCampus(ctx context.Context, token string) (interaction.AcademicClient, academic.Identity, error) {
	client, id, err := canvas.Authenticate(ctx, token)
	if err != nil {
		return nil, academic.Identity{}, err
	}
	return client, id, nil
}

func campusFactory(auth interaction.AcademicAuthenticator) func() (*interaction.AcademicSession, error) {
	if auth == nil {
		return nil
	}
	return func() (*interaction.AcademicSession, error) {
		dir, err := private.New()
		if err != nil {
			return nil, err
		}
		return interaction.NewAcademicSession(credentials.AcademicFileStore{Dir: dir}, auth), nil
	}
}

func runWithCampus(ctx context.Context, args []string, auth interaction.AcademicAuthenticator, openSettings func()) int {
	data := demoCoursework()
	return cli.Run(ctx, args, os.Stdout, os.Stderr, cli.Dependencies{
		OpenCampusSettings: openSettings,
		Accepted:           interaction.Accepted, Version: buildVersion(), Campus: campusFactory(auth),
		Preferred: func(ctx context.Context) (string, error) {
			dir, err := private.New()
			if err != nil {
				return "", err
			}
			p, err := config.LoadOnboarding(ctx, dir)
			return p.AcademicSource, err
		},
		SelectCampus: func(ctx context.Context, connected bool) error {
			dir, err := private.New()
			if err != nil {
				return err
			}
			return config.SelectAcademicSource(ctx, dir, connected)
		},
		NewDemo:        demo.New,
		Interactive:    func() bool { return term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stderr.Fd())) },
		Read:           func(hidden bool) (string, error) { return readTerminal(ctx, hidden) },
		Provider:       newProvider,
		LocalWorkspace: newLocalWorkspace, AccountWorkspace: func(id academic.Identity) (*workspace.Service, error) {
			return coursework(id, academic.ESPOLOrigin, nil).Workspace()
		}, Identity: data.Identity, Origin: data.Origin, Workspace: data.Workspace,
		Now:    data.Now,
		Source: data.Source,
	})
}

// Raw mode makes Ctrl+C observable even when the process handles SIGINT.
func readTerminal(ctx context.Context, hidden bool) (string, error) {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return "", io.EOF
	}
	reader, e := cancelreader.NewReader(os.Stdin)
	if e != nil {
		return "", e
	}
	defer reader.Close()
	done := make(chan struct{})
	stop := context.AfterFunc(ctx, func() { reader.Cancel(); close(done) })
	defer func() {
		if !stop() {
			<-done
		}
	}()
	state, e := term.MakeRaw(fd)
	if e != nil {
		return "", e
	}
	defer term.Restore(fd, state)
	line := make([]byte, 0, 4097)
	defer clear(line[:cap(line)])
	var b [1]byte
	for len(line) <= 4096 {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if _, e = io.ReadFull(reader, b[:]); e != nil {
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

func demoCoursework() interaction.Coursework {
	return coursework(academic.DemoIdentity(), "", func(t time.Time) academic.Source { return demo.NewCoursework(t) })
}
func coursework(id academic.Identity, origin string, source func(time.Time) academic.Source) interaction.Coursework {
	return interaction.Coursework{Identity: id, Origin: origin, Now: time.Now, Source: source, LocalWorkspace: newLocalWorkspace, Workspace: func() (*workspace.Service, error) {
		if !id.Valid(origin) {
			return nil, workspace.ErrDenied
		}
		store, e := config.New(".")
		if e != nil {
			return nil, e
		}
		return workspace.New(store, ".", id.Source, id.Account)
	}}
}

func newLocalWorkspace() (*workspace.Service, error) {
	store, err := config.New(".")
	if err != nil {
		return nil, err
	}
	return workspace.NewLocal(store, ".")
}
