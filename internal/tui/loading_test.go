package tui

import (
	"charm.land/bubbles/v2/spinner"
	a "github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/interaction"
	"strings"
	"testing"
	"time"
)

func TestLoadingHidesPoliciesChoice(t *testing.T) {
	m := model{
		navigation: navigation{position: position{screen: local}},
		settings:   settings{service: &interaction.Connections{}},
		dashboard: dashboard{
			loading: true,
			data: interaction.Coursework{
				Identity: a.Identity{Source: a.ESPOL},
				Now:      time.Now,
			},
		},
	}
	p := m.page()
	if len(p.choices) != 0 {
		t.Fatalf("expected no choices while loading, got %+v", p.choices)
	}
	if !strings.Contains(p.body, "Consultando Aula Virtual Espol…") {
		t.Fatalf("unexpected loading body: %q", p.body)
	}
	if strings.Contains(p.body, "(error)") {
		t.Fatalf("zero-value spinner produced error output: %q", p.body)
	}
}

func TestSpinnerLifecycleAndElapsed(t *testing.T) {
	now := time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)
	m := model{
		navigation: navigation{position: position{screen: local}},
		dashboard:  dashboard{loading: true},
		loader:     loader{animated: true, clock: func() time.Time { return now }},
	}

	cmd := m.startSpinner()
	if cmd == nil {
		t.Fatal("expected initial spinner tick command")
	}
	if !m.spinning {
		t.Fatal("expected spinning to be true")
	}
	before := m.statusLine("Consultando…")
	if strings.Contains(before, "s)") {
		t.Fatalf("elapsed should not show before 2s: %q", before)
	}

	// Advance clock by 3s and process a spinner tick.
	now = now.Add(3 * time.Second)
	next, tickCmd := m.Update(m.spin.Tick())
	m = next.(model)
	if tickCmd == nil {
		t.Fatal("expected follow-up tick while loading")
	}
	after := m.statusLine("Consultando…")
	if after == before {
		t.Fatalf("expected spinner frame to advance, still %q", after)
	}
	if !strings.Contains(after, "(3s)") {
		t.Fatalf("expected elapsed seconds after 3s, got %q", after)
	}

	// Stop work and verify tick terminates cleanly.
	m.loading = false
	m.syncSpinner()
	if m.spinning {
		t.Fatal("expected spinning to stop once idle")
	}
	next, tickCmd = m.Update(spinner.TickMsg{})
	m = next.(model)
	if tickCmd != nil {
		t.Fatal("expected nil cmd when receiving stale spinner tick while idle")
	}
}

func TestChatSpinnerStopsOnAskAndStreamDelta(t *testing.T) {
	d := &dialog{ctx: t.Context(), events: make(chan chatEvent, 1), closed: make(chan struct{})}
	m := model{
		navigation: navigation{position: position{screen: local}},
		chat: conversation{
			live:    d,
			pending: true,
			notice:  "Consultando…",
		},
	}
	if !m.activeWork() {
		t.Fatal("expected activeWork while chat turn is pending with notice")
	}
	if cmd := m.startSpinner(); cmd == nil {
		t.Fatal("expected spinner tick for pending chat turn")
	}

	// Arrival of SSE delta clears notice and stops spinner.
	m.chatResult(chatEvent{owner: d, delta: "Hola"})
	if m.activeWork() {
		t.Fatal("expected activeWork to be false once SSE streaming starts")
	}
	if m.spinning {
		t.Fatal("expected spinner to stop once SSE streaming starts")
	}

	// Reset and test authorization prompt pausing the spinner.
	m.chatResult(chatEvent{owner: d, delta: " mundo"})
	if m.chat.streaming.String() != "Hola mundo" {
		t.Fatal("lost stream content")
	}
	m.chat.streaming = nil
	m.chat.notice = "Consultando…"
	m.startSpinner()
	m.chatResult(chatEvent{owner: d, ask: &decision{text: "Autorizar", options: []string{"Cancelar", "OK"}}})
	if m.activeWork() || m.spinning {
		t.Fatal("expected spinner to pause while authorization prompt is shown")
	}
}

func TestStartupKeepsWordmarkVisible(t *testing.T) {
	m := model{
		navigation: navigation{position: position{screen: local}},
		width:      90,
		height:     30,
		dashboard: dashboard{
			loading: true,
			data: interaction.Coursework{
				Identity: a.Identity{Source: a.ESPOL},
				Now:      time.Now,
			},
		},
	}
	view := m.View().Content
	if !strings.Contains(view, "██████╗") {
		t.Fatalf("expected POLI wordmark to stay visible during panel loading, got:\n%s", view)
	}
	if !strings.Contains(view, "Consultando Aula Virtual Espol…") {
		t.Fatalf("expected loading status in view, got:\n%s", view)
	}
}

func TestPlainModeOmitsSpinnerGlyphs(t *testing.T) {
	m := model{
		navigation: navigation{position: position{screen: local}},
		dashboard:  dashboard{loading: true},
	}
	got := m.statusLine("Consultando Aula Virtual Espol…")
	if got != "Consultando Aula Virtual Espol…" {
		t.Fatalf("expected plain status without spinner frame, got %q", got)
	}
}
