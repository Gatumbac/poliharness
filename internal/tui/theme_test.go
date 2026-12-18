package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"image/color"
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
