package tui

import (
	tea "charm.land/bubbletea/v2"
	"context"
	"errors"
	"github.com/Gatumbac/poliharness/internal/demo"
	"github.com/Gatumbac/poliharness/internal/interaction"
	"github.com/charmbracelet/colorprofile"
	"io"
	"os"
	"sync"
)

// Preserve file capabilities for raw mode and cancelable reads. Ultraviolet
// consumes ordinary EOF without notifying the Bubble Tea event loop.
type terminalInput struct{ *os.File }

var errInputClosed = errors.New("terminal input closed")

func (in terminalInput) Read(p []byte) (int, error) {
	n, err := in.File.Read(p)
	if err == io.EOF {
		return n, errInputClosed
	}
	return n, err
}

func Run(ctx context.Context, in, out *os.File, noColor bool, version string, factory demo.Factory, c *interaction.Connections, data ...interaction.Coursework) error {
	ctx, cancel := context.WithCancel(ctx)
	var workers sync.WaitGroup

	opts := []tea.ProgramOption{tea.WithContext(ctx), tea.WithInput(terminalInput{in}), tea.WithOutput(out), tea.WithoutSignalHandler()}
	if noColor {
		opts = append(opts, tea.WithColorProfile(colorprofile.ASCII))
	}
	root := model{ctx: ctx, workers: &workers, factory: factory, version: version, theme: theme{noColor: noColor}, loader: loader{animated: true}}
	root.startSettings(c)
	if len(data) > 0 {
		root.useCoursework(data[0])
		root.initial = root.ensurePanel()
	}
	if root.session != nil {
		defer root.session.Close()
		if cmd := root.startCampus(); cmd != nil {
			root.initial = cmd
		}
	}
	defer c.Cancel()
	defer root.secret.clear()
	defer workers.Wait()
	defer cancel()
	// Leave one blank line between the shell prompt and the inline TUI header.
	_, _ = io.WriteString(out, "\n")
	_, err := tea.NewProgram(root, opts...).Run()
	if errors.Is(err, errInputClosed) {
		return nil
	}
	return err
}
