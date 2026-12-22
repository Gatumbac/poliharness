package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
)

func TestComposerSizes(t *testing.T) {
	m := chatModel(t, new(chatProvider))
	for _, size := range [][2]int{{120, 40}, {100, 30}, {80, 24}, {60, 20}, {40, 16}, {32, 12}, {20, 6}} {
		m.width, m.height = size[0], size[1]
		w := fit(m.width, m.height).width
		framed := m.width >= 40
		for _, draft := range []string{"", strings.Repeat("á界🙂 ", 40), strings.Repeat("first\nsecond\n", 12)} {
			m.chat.draft = draft
			for _, pos := range []int{0, len(draft) / 2, len(draft)} {
				m.chat.cursor = pos
				lines := m.composer(w)
				text := strings.Join(lines, "\n")
				if !strings.Contains(text, "▏") || strings.HasPrefix(text, "╭") != framed || len(lines) > 8 {
					t.Fatal(size, text)
				}
				for _, line := range lines {
					if width := ansi.StringWidth(line); width > w || framed && width != w {
						t.Fatal(size, width, line)
					}
				}
				if view := m.View().Content; strings.Count(view, "\n") >= m.height || !strings.Contains(view, "▏") {
					t.Fatal(size, view)
				}
			}
		}
	}
	m.chat.pending = true
	_, footer := m.chatLines()
	if strings.Contains(strings.Join(footer, ""), "▏") {
		t.Fatal(footer)
	}
}

func TestTranscriptRoles(t *testing.T) {
	history := []message{{messageUser, "Poli\nQuestion"}, {messageActivity, "One"}, {messageActivity, "Two"}, {messageAssistant, "Tú\nAnswer"}}
	for _, p := range []palette{light, dark} {
		for _, profile := range []colorprofile.Profile{colorprofile.ANSI, colorprofile.ANSI256, colorprofile.TrueColor} {
			th := theme{known: true, colors: p, profile: profile}
			if plain := th.transcript(history, 0); plain != "Tú\nPoli\nQuestion\n\nOne\n\nTwo\n\nPoli\nTú\nAnswer" {
				t.Fatal(plain)
			}
			rendered := th.transcript(history, 40)
			if !strings.Contains(ansi.Strip(rendered), "One\nTwo\n\nPoli\nTú\nAnswer") {
				t.Fatal(rendered)
			}
			for i, line := range strings.Split(rendered, "\n") {
				shaded := i < 3 && profile >= colorprofile.ANSI256
				if hasBackground(line) != shaded || shaded && ansi.StringWidth(line) != 40 {
					t.Fatalf("%q", line)
				}
			}
			th.noColor = true
			if strings.Contains(th.transcript(history, 40), "\x1b") {
				t.Fatal("color disabled")
			}
		}
	}
}

func TestColoredChatWrap(t *testing.T) {
	m := chatModel(t, new(chatProvider))
	m.theme = theme{known: true, profile: colorprofile.TrueColor, colors: dark}
	m.chat.record(messageUser, strings.Repeat("synthetic ", 12))
	m.chat.record(messageAssistant, "Done")
	body, _ := m.chatLines()
	count := 0
	for _, line := range body {
		if hasBackground(line) {
			count++
			if ansi.StringWidth(line) != 72 {
				t.Fatalf("%q", line)
			}
		}
	}
	if count != 3 {
		t.Fatal(body)
	}
}

func hasBackground(line string) bool {
	return strings.Contains(line, ";48;") || strings.Contains(line, "\x1b[48;")
}
