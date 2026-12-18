package tui

import (
	tea "charm.land/bubbletea/v2"
	"context"
	"errors"
	"io"
	"os"
	"testing"
	"time"
)

func TestTerminalEOF(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	w.Close()
	in := terminalInput{r}
	if _, err = in.Read(make([]byte, 1)); !errors.Is(err, errInputClosed) || in.Fd() != r.Fd() {
		t.Fatal("EOF or descriptor lost")
	}
}

func TestInputEndStopsProgram(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	w.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	_, err = tea.NewProgram(model{}, tea.WithContext(ctx), tea.WithInput(terminalInput{r}), tea.WithOutput(io.Discard), tea.WithoutRenderer(), tea.WithoutSignalHandler()).Run()
	if !errors.Is(err, errInputClosed) {
		t.Fatalf("unexpected shutdown: %v", err)
	}
}
