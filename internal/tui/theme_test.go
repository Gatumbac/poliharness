package tui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"image/color"
	"math"
	"testing"
)

func TestTheme(t *testing.T) {
	for _, p := range []colorprofile.Profile{colorprofile.ASCII, colorprofile.ANSI, colorprofile.ANSI256, colorprofile.TrueColor} {
		for _, off := range []bool{false, true} {
			var th = theme{noColor: off}
			msg := tea.ColorProfileMsg{Profile: p}
			want := !off && p >= colorprofile.ANSI
			if (th.update(msg) != nil) != want || th.update(msg) != nil || th.colored() {
				t.Fatal("unexpected background query")
			}
			for _, bg := range []color.Gray{{0}, {255}} {
				th.update(tea.BackgroundColorMsg{Color: bg})
				if th.colored() != want || want && th.isDark != (bg.Y == 0) {
					t.Fatal("wrong theme")
				}
			}
		}
	}
}

func TestReferenceContrast(t *testing.T) {
	for _, tc := range []struct {
		p  palette
		bg string
	}{{dark, "#101820"}, {light, "#FFFFFF"}} {
		a, b := luminance(tc.p.userFG), luminance(tc.p.userBG)
		if (max(a, b)+0.05)/(min(a, b)+0.05) < 4.5 {
			t.Fatal("user contrast")
		}
		for _, fg := range []string{tc.p.blue, tc.p.cyan, tc.p.secondary, tc.p.failure, tc.p.success, tc.p.warning} {
			a, b := luminance(fg), luminance(tc.bg)
			if (max(a, b)+0.05)/(min(a, b)+0.05) < 4.5 {
				t.Fatal(fg)
			}
		}
	}
}
func luminance(hex string) float64 {
	r, g, b, _ := lipgloss.Color(hex).RGBA()
	linear := func(channel uint32) float64 {
		v := float64(channel) / 65535
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return .2126*linear(r) + .7152*linear(g) + .0722*linear(b)
}
