package tui

import (
	"github.com/alecthomas/chroma/v2/quick"
	"regexp"
	"strings"
	"unicode"

	"charm.land/glamour/v2"
	g "charm.land/glamour/v2/ansi"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
)

// Owned by the UI loop. Never retain a sequence of growing stream snapshots.
type replyCache struct {
	t           theme
	width, size int
	replies     map[string]string
	partial     message
	preview     string
}

func (c *replyCache) render(t theme, w int, m message) string {
	if c == nil {
		c = &replyCache{}
	}
	if c.width != w || c.t != t || c.size > 2<<20 || len(c.replies) > 100 {
		*c = replyCache{width: w, t: t, replies: make(map[string]string)}
	}
	if m.kind == messageStream {
		if m == c.partial {
			return c.preview
		}
		c.partial = m
		c.preview = t.markdown(m.content, w, true)
		return c.preview
	}
	if result, ok := c.replies[m.content]; ok {
		return result
	}
	result := t.markdown(m.content, w, false)
	c.replies[m.content] = result
	c.size += len(m.content) + len(result)
	return result
}

func (t theme) renderer(w int) (*glamour.TermRenderer, error) {
	yes := true
	indent := uint(2)
	var s g.StyleConfig
	s.Heading.Bold = &yes
	s.Heading.BlockSuffix = "\n"
	s.H1.Color = &t.colors.cyan
	s.H2.Color = &t.colors.cyan
	s.Strong.Bold = &yes
	s.Emph.Italic = &yes
	s.BlockQuote.Indent = &indent
	s.BlockQuote.Color = &t.colors.secondary
	s.Item.BlockPrefix = "- "
	s.Enumeration.BlockPrefix = ". "
	s.List.LevelIndent = 2
	s.Link.Underline = &yes
	s.LinkText.Bold = &yes
	s.Code.Color = &t.colors.cyan
	s.HorizontalRule.Format = "\n"
	s.CodeBlock.Theme = "github"
	if t.isDark {
		s.CodeBlock.Theme = "monokai"
	}
	formatter := "terminal256"
	if t.profile == colorprofile.TrueColor {
		formatter = "terminal16m"
	}
	return glamour.NewTermRenderer(glamour.WithStyles(s), glamour.WithWordWrap(w), glamour.WithPreservedNewLines(), glamour.WithChromaFormatter(formatter))
}

var hyperlink = regexp.MustCompile("\x1b" + `\]8;[^\x07\x1b]*(?:\x07|\x1b\\)`)
var sgr = regexp.MustCompile("\x1b" + `\[[0-9;:]*m`)

func (t theme) markdown(raw string, w int, partial bool) (out string) {
	// Limit parsing work independently of transcript retention.
	if safe := cleanStream(raw); safe != raw {
		return safe
	}
	defer func() {
		if recover() != nil {
			out = raw
		}
	}()
	if len(raw) > 64<<10 || strings.Count(raw, "\n") > 2000 || strings.Contains(raw, "$$") || strings.Contains(raw, "\\[") || strings.Contains(raw, "\\(") {
		return raw
	}
	for _, line := range strings.Split(raw, "\n") {
		if strings.Count(line, ">") > 64 || len(line)-len(strings.TrimLeft(line, " ")) > 128 {
			return raw
		}
	}
	prose := min(w, 90)
	r, err := t.renderer(prose)
	if err != nil {
		return raw
	}
	lines := strings.Split(raw, "\n")
	var blocks []string
	flush := func(end int) {
		if end == 0 {
			return
		}
		text := strings.Join(lines[:end], "\n")
		lines = lines[end:]
		if strings.TrimSpace(text) == "" {
			return
		}
		if strings.Contains(text, "<") || strings.Contains(text, "&#") || strings.Count(text, "|") > 256 {
			blocks = append(blocks, text)
			return
		}
		result, err := r.Render(text)
		result = hyperlink.ReplaceAllString(result, "")
		rows := strings.Split(result, "\n")
		for i := range rows {
			rows[i] = strings.TrimRight(rows[i], " ")
			if strings.TrimSpace(ansi.Strip(rows[i])) == "" {
				rows[i] = ""
			}
		}
		result = strings.Join(rows, "\n")
		if err != nil {
			result = text
		}
		blocks = append(blocks, strings.Trim(result, "\n"))
	}
	for i := 0; i < len(lines); {
		line := strings.TrimSpace(lines[i])
		if strings.HasPrefix(line, "~~~") || strings.HasPrefix(line, "```") {
			marker := line[:len(line)-len(strings.TrimLeft(line, line[:1]))]
			flush(i)
			j := 1
			for j < len(lines) && !(strings.HasPrefix(strings.TrimSpace(lines[j]), marker) && strings.Trim(strings.TrimSpace(lines[j]), marker[:1]) == "") {
				j++
			}
			if j == len(lines) {
				break
			}
			code := strings.Join(lines[1:j], "\n")
			lang := strings.TrimSpace(line[len(marker):])
			switch lang {
			case "go", "python", "py", "javascript", "js", "sql":
				if t.colored() && len(code) < 8192 {
					var buf strings.Builder
					style := "github"
					if t.isDark {
						style = "monokai"
					}
					formatter := "terminal256"
					if t.profile == colorprofile.TrueColor {
						formatter = "terminal16m"
					}
					if quick.Highlight(&buf, code, lang, formatter, style) == nil && ansi.Strip(buf.String()) == code {
						code = buf.String()
					}
				}
			}
			blocks = append(blocks, ansi.Hardwrap(code, w, true))
			lines = lines[j+1:]
			i = 0
			continue
		}
		if i+1 < len(lines) && isTable(lines[i], lines[i+1]) {
			flush(i)
			end := 2
			for end < len(lines) && strings.Contains(lines[end], "|") {
				end++
			}
			if partial && end == len(lines) {
				break
			}
			blocks = append(blocks, t.replyTable(lines[:end], w))
			lines = lines[end:]
			i = 0
			continue
		}
		i++
		if partial && line == "" && i < len(lines) {
			flush(i)
			i = 0
		}
	}
	if len(lines) > 0 {
		if partial || strings.HasPrefix(strings.TrimSpace(lines[0]), "```") || strings.HasPrefix(strings.TrimSpace(lines[0]), "~~~") {
			blocks = append(blocks, strings.Join(lines, "\n"))
		} else {
			flush(len(lines))
		}
	}
	result := strings.Join(blocks, "\n\n")
	if len(result) > 1<<20 || strings.IndexFunc(sgr.ReplaceAllString(result, ""), func(r rune) bool { return r != '\n' && (unicode.IsControl(r) || unicode.Is(unicode.Cf, r)) }) >= 0 {
		return raw
	}
	if !t.colored() {
		return ansi.Strip(result)
	}
	var b strings.Builder
	writer := colorprofile.Writer{Forward: &b, Profile: t.profile}
	if _, err := writer.WriteString(result); err != nil {
		return raw
	}
	return b.String()
}

var divider = regexp.MustCompile(`^:?-+:?$`)

func cells(line string) []string {
	fields := strings.Split(strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(line), "|"), "|"), "|")
	for i, v := range fields {
		fields[i] = strings.TrimSpace(v)
	}
	return fields
}
func isTable(header, rule string) bool {
	if !strings.Contains(header, "|") || !strings.Contains(rule, "|") {
		return false
	}
	fields := cells(rule)
	if len(fields) != len(cells(header)) || len(fields) > 32 {
		return false
	}
	for _, v := range fields {
		if !divider.MatchString(v) {
			return false
		}
	}
	return true
}
func (t theme) replyTable(lines []string, w int) string {
	header := cells(lines[0])
	widths := make([]int, len(header))
	rows := [][]string{header}
	for _, line := range lines[2:] {
		row := cells(line)
		if len(row) != len(header) || strings.Contains(line, "\\|") {
			return strings.Join(lines, "\n")
		}
		rows = append(rows, row)
	}
	for _, row := range rows {
		for i, v := range row {
			widths[i] = max(widths[i], ansi.StringWidth(v))
		}
	}
	total := 2 * (len(header) - 1)
	for _, n := range widths {
		total += n
	}
	if len(lines)*len(lines[0]) > 256<<10 {
		return strings.Join(lines, "\n")
	}
	var result []string
	if total > w && len(rows) > 1 {
		for _, row := range rows[1:] {
			var fields []string
			for i, v := range row {
				fields = append(fields, t.emphasis(header[i])+": "+v)
			}
			result = append(result, strings.Join(fields, "\n"))
		}
		return ansi.Wordwrap(strings.Join(result, "\n\n"), w, "")
	}
	for j, row := range rows {
		var b strings.Builder
		for i, v := range row {
			b.WriteString(v)
			if i < len(row)-1 {
				b.WriteString(strings.Repeat(" ", widths[i]-ansi.StringWidth(v)+2))
			}
		}
		line := b.String()
		if j == 0 {
			line = t.emphasis(line)
		}
		result = append(result, line)
	}
	return strings.Join(result, "\n")
}
