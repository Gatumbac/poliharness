package tui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"image/color"
)

type palette struct{ blue, cyan, shadow, secondary, userBG, userFG, failure, success, warning string }

var (
	dark  = palette{"#60A5FA", "#22D3EE", "#1E3A5F", "#94A3B8", "#1E293B", "#F1F5F9", "#F87171", "#4ADE80", "#FBBF24"}
	light = palette{"#1D4ED8", "#0E7490", "#94A3B8", "#475569", "#E2E8F0", "#0F172A", "#B91C1C", "#15803D", "#92400E"}
)

type theme struct {
	profile                           colorprofile.Profile
	requested, known, isDark, noColor bool
	colors                            palette
}

func (t *theme) update(msg tea.Msg) tea.Cmd {
	if t.noColor {
		return nil
	}
	switch v := msg.(type) {
	case tea.ColorProfileMsg:
		t.profile = v.Profile
		if t.profile >= colorprofile.ANSI && !t.requested {
			t.requested = true
			return tea.RequestBackgroundColor
		}
	case tea.BackgroundColorMsg:
		if v.Color != nil && t.requested {
			t.known = true
			t.isDark = v.IsDark()
			t.colors = light
			if t.isDark {
				t.colors = dark
			}
		}
	}
	return nil
}

func (t theme) colored() bool { return !t.noColor && t.known && t.profile >= colorprofile.ANSI }
func (t theme) paint(c color.Color, s string) string {
	if !t.colored() {
		return s
	}
	return lipgloss.NewStyle().Foreground(t.profile.Convert(c)).Render(s)
}

func (t theme) tint(hex, s string) string {
	if !t.colored() {
		return s
	}
	return t.paint(lipgloss.Color(hex), s)
}
