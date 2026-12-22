package tui

import (
	a "github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/interaction"
	"github.com/charmbracelet/colorprofile"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestBrand(t *testing.T) {
	for _, p := range []colorprofile.Profile{colorprofile.ANSI, colorprofile.ANSI256, colorprofile.TrueColor} {
		for _, colors := range []palette{dark, light} {
			th := theme{known: true, profile: p, colors: colors}
			logo := th.wordmark()
			if !strings.Contains(logo, "\x1b[") || regexp.MustCompile("\x1b\\[[0-9;:]*m").ReplaceAllString(logo, "") != mark {
				t.Fatal("invalid wordmark")
			}
		}
	}
}

func TestBrandNoMiddleDotsAndConciseHome(t *testing.T) {
	now := time.Date(2026, 12, 22, 11, 16, 0, 0, time.UTC)
	m := model{
		navigation: navigation{position: position{screen: local}},
		settings:   settings{saved: a.ESPOL},
		campusUI: campusUI{
			campusStatus: interaction.AcademicStatus{State: interaction.Connected, Stored: true},
		},
		dashboard: dashboard{
			data: interaction.Coursework{Identity: a.Identity{Source: a.ESPOL}, Now: func() time.Time { return now }},
			snap: interaction.Snapshot{FetchedAt: now},
		},
	}
	home := m.campusHome()
	if strings.Contains(home, "·") {
		t.Fatalf("home status must not contain middle dot: %q", home)
	}
	if strings.Contains(strings.ToLower(home), "token guardado") {
		t.Fatalf("home status should omit redundant token saved label: %q", home)
	}
	if !strings.Contains(home, "Aula Virtual Espol: Conectada    Actualizado: 11:16") {
		t.Fatalf("unexpected concise home status: %q", home)
	}

	m.campusStatus.Temporary = true
	tempHome := m.campusHome()
	if !strings.Contains(tempHome, "Conectada (solo esta sesión)") || strings.Contains(tempHome, "·") {
		t.Fatalf("unexpected temporary home status: %q", tempHome)
	}

	for _, sc := range []screen{setup, manage, catalog, academic} {
		m.screen = sc
		body := m.accountPage().body
		if strings.Contains(body, "·") {
			t.Fatalf("screen %d contains middle dot: %q", sc, body)
		}
	}
}
