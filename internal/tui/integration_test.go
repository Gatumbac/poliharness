package tui

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type probe struct {
	editor    textarea.Model
	page      viewport.Model
	indicator spinner.Model
	quit      key.Binding
	ready     chan struct{}
}

func newProbe() *probe {
	p := &probe{editor: textarea.New(), page: viewport.New(viewport.WithWidth(40), viewport.WithHeight(1)), indicator: spinner.New(), quit: key.NewBinding(key.WithKeys("esc")), ready: make(chan struct{})}
	p.editor.Focus()
	p.page.SetContent("one\ntwo")
	return p
}

func (p *probe) Init() tea.Cmd {
	return func() tea.Msg { close(p.ready); return nil }
}

func (p *probe) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch m := msg.(type) {
	case tea.WindowSizeMsg:
		p.page.SetWidth(m.Width)
		p.editor.SetWidth(m.Width)
	case tea.KeyPressMsg:
		switch {
		case key.Matches(m, p.quit):
			return p, tea.Quit
		case m.Code == tea.KeyDown:
			p.page.ScrollDown(1)
		default:
			p.editor, cmd = p.editor.Update(m)
		}
	case spinner.TickMsg:
		p.indicator, cmd = p.indicator.Update(m)
	}
	return p, cmd
}

func (p *probe) View() tea.View {
	return tea.NewView(lipgloss.NewStyle().PaddingLeft(1).Render(p.indicator.View() + p.page.View() + "\n" + p.editor.View()))
}

func TestComponents(t *testing.T) {
	p := newProbe()
	p.Update(tea.WindowSizeMsg{Width: 32, Height: 10})
	p.Update(tea.KeyPressMsg{Code: 'ñ', Text: "ñ"})
	p.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	before := p.indicator.View()
	_, tick := p.Update(p.indicator.Tick())
	if tick == nil || before == p.indicator.View() {
		t.Fatal("spinner did not advance")
	}
	if p.page.Width() != 32 || p.editor.Value() != "ñ" || !strings.Contains(p.View().Content, "two") {
		t.Fatal("unexpected layout or keyboard state")
	}
}

func TestProgram(t *testing.T) {
	for _, interrupt := range []bool{false, true} {
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		p := newProbe()
		program := tea.NewProgram(p, tea.WithContext(ctx), tea.WithInput(nil), tea.WithOutput(io.Discard), tea.WithoutRenderer(), tea.WithoutSignalHandler())
		done := make(chan error, 1)
		go func() { _, e := program.Run(); done <- e }()
		select {
		case <-p.ready:
		case <-ctx.Done():
			cancel()
			t.Fatal("startup timeout")
		}
		if interrupt {
			cancel()
		} else {
			program.Send(tea.KeyPressMsg{Code: tea.KeyEsc})
		}
		select {
		case err := <-done:
			cancel()
			if interrupt && !errors.Is(err, tea.ErrProgramKilled) || !interrupt && err != nil {
				t.Fatalf("interrupt=%v: %v", interrupt, err)
			}
		case <-time.After(6 * time.Second):
			cancel()
			t.Fatal("shutdown timeout")
		}
	}
}

func BenchmarkView(b *testing.B) {
	p := newProbe()
	for b.Loop() {
		p.View()
	}
}
func BenchmarkUpdate(b *testing.B) {
	p := newProbe()
	for b.Loop() {
		p.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	}
}
