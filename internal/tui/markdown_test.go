package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
)

var replyTheme = theme{known: true, isDark: true, profile: colorprofile.TrueColor, colors: dark}

func TestReplyMarkdown(t *testing.T) {
	const sample = "### Goals\n\n**Metrics** and *values*\n\n1. First\n   - Nested\n\n> Source\n\n[Guide](https://example.org)\n\n|Criterion|Score|\n|---|---|\n|Complete documentation for the project|0.5|"
	for _, th := range []theme{replyTheme, {known: true, colors: light, profile: colorprofile.ANSI256}, {known: true, colors: light, profile: colorprofile.ANSI}, {noColor: true}} {
		for _, size := range [][2]int{{120, 40}, {80, 24}, {60, 20}, {40, 16}, {32, 12}} {
			w := fit(size[0], size[1]).width
			out := th.markdown(sample, w, false)
			plain := ansi.Strip(out)
			for _, v := range []string{"Goals", "Metrics", "Nested", "Source", "https://example.org", "Criterion", "0.5"} {
				if !strings.Contains(plain, v) {
					t.Fatalf("%v %q", size, out)
				}
			}
			if strings.ContainsAny(plain, "#*") || strings.Contains(out, "\x1b]") || th.colored() != (plain != out) {
				t.Fatalf("%v %q", size, out)
			}
			if size[0] == 32 && !strings.Contains(plain, "Score: 0.5") {
				t.Fatal(plain)
			}
		}
	}
	if !strings.Contains(replyTheme.markdown("**bold**", 80, false), "\x1b[1m") {
		t.Fatal("missing bold")
	}
	for _, kind := range []messageKind{messageUser, messageAssistant, messageError, messageActivity, messageNotice, messageReviewStep, messageReply} {
		w := 80
		if kind == messageReply {
			w = 0
		}
		if !strings.Contains(replyTheme.transcript([]message{{kind, "**literal**"}}, w), "**literal**") {
			t.Fatal(kind)
		}
	}
}
func TestReplyCodeAndStream(t *testing.T) {
	for lang, code := range map[string]string{"go": "func main() {\n    return\n}", "python": "print('**')", "javascript": "let n = 1", "sql": "SELECT 1", "unknown": "  **literal**"} {
		out := replyTheme.markdown("```"+lang+"\n"+code+"\n```", 60, false)
		if ansi.Strip(out) != code || (lang != "unknown" && out == code) {
			t.Errorf("%s %q", lang, out)
		}
	}
	c := new(replyCache)
	for _, tail := range []string{"**unfinished", "### Part", "```go\n  x\n\n  y", "A|B\n---|---\n1|2"} {
		raw := "**Ready**\n\n" + tail
		if got := c.render(theme{}, 40, message{messageStream, raw}); got != "Ready\n\n"+tail {
			t.Errorf("%q", got)
		}
	}
	for _, s := range []string{"\x1b]52;c;test\a\x1b[2J", "<script>test</script>", "&#27;[2J", strings.Repeat(">", 500), "\\[x_i\\]", strings.Repeat("x", 512<<10)} {
		if got := replyTheme.markdown(s, 32, false); got != cleanStream(s) {
			t.Fatalf("unsafe or changed fallback %d", len(s))
		}
	}
}
func BenchmarkReplyHistory(b *testing.B) {
	var h []message
	for i := range 100 {
		h = append(h, message{messageReply, fmt.Sprintf("**Result** %d", i)})
	}
	for _, mode := range []string{"literal", "cold", "cached"} {
		b.Run(mode, func(b *testing.B) {
			c := new(replyCache)
			history := append([]message(nil), h...)
			if mode == "literal" {
				for i := range history {
					history[i].kind = messageAssistant
				}
			}
			replyTheme.renderTranscript(history, 80, c)
			b.ReportAllocs()
			for b.Loop() {
				if mode == "cold" {
					c = new(replyCache)
				}
				replyTheme.renderTranscript(history, 80, c)
			}
		})
	}
}
