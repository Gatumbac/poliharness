package tui

import (
	tea "charm.land/bubbletea/v2"
	"context"
	"errors"
	"github.com/charmbracelet/colorprofile"
	"io"
	"os"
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

func Run(ctx context.Context, in, out *os.File, noColor bool, version string) error {
	opts := []tea.ProgramOption{tea.WithContext(ctx), tea.WithInput(terminalInput{in}), tea.WithOutput(out), tea.WithoutSignalHandler()}
	if noColor {
		opts = append(opts, tea.WithColorProfile(colorprofile.ASCII))
	}
	_, err := tea.NewProgram(model{version: version, theme: theme{noColor: noColor}}, opts...).Run()
	if errors.Is(err, errInputClosed) {
		return nil
	}
	return err
}
