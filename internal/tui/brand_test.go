package tui

import (
	"github.com/charmbracelet/colorprofile"
	"regexp"
	"strings"
	"testing"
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
