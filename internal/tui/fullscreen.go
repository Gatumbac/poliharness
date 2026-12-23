package tui

import (
	"github.com/charmbracelet/x/ansi"
	"os"
	"path/filepath"
	"strings"
)

// The launch directory is display metadata, independent of the authorized root.
func folderLabel(dir string, err error) string {
	if err != nil || dir == "" {
		return "Carpeta no disponible"
	}
	name := strings.TrimSpace(safeLabel(filepath.Base(dir)))
	if name == "" || name == "." || name == ".." || filepath.IsAbs(name) {
		return "Carpeta no disponible"
	}
	if home, e := os.UserHomeDir(); e == nil && filepath.IsAbs(home) {
		if rel, e := filepath.Rel(home, dir); e == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			name = safeLabel(filepath.Join("~", rel))
		}
	}
	return "Carpeta: " + name
}

func (m model) loadingHome() bool {
	return m.screen == local && m.onPanel() && !m.temporary &&
		(m.startup && m.task == restoreCampus || m.loading && !m.loaded && m.campusPanel())
}

func (m model) homeProgress() string {
	text := "Consultando Aula Virtual Espol…"
	if m.task == restoreCampus {
		text = "Comprobando tu cuenta de Aula Virtual Espol…"
	}
	return m.card("Tu semana", []string{m.statusLine(text), "", "", ""})
}

func (m model) topMargin() int {
	if m.height >= 20 {
		return 1
	}
	return 0
}

func (m model) contentHeight() int { return m.height - m.topMargin() }

func (m model) folderHeight() int {
	if m.showFolder() {
		return 1
	}
	return 0
}

func (m model) showFolder() bool {
	return m.workingFolder != "" && m.screen == local && m.height >= 12 && m.width >= 20 && m.chat.ask == nil && !m.chat.browsing
}

func (m model) folderRows() []string {
	if !m.showFolder() {
		return nil
	}
	width := fit(m.width, m.height).width
	label := m.workingFolder
	if excess := ansi.StringWidth(label) - width; excess > 0 && strings.HasPrefix(label, "Carpeta: ~/") {
		label = ansi.TruncateLeft(label, excess+ansi.StringWidth("Carpeta: …"), "Carpeta: …")
	}
	return []string{m.theme.tint(m.theme.colors.secondary, ansi.Truncate(label, width, "…"))}
}

func padTo(lines []string, height int) []string {
	for len(lines) < height {
		lines = append(lines, "")
	}
	return lines
}

func centeredMark(logo string, width int) []string {
	rows := append(strings.Split(logo, "\n"), "", headline)
	for i, line := range rows {
		if line != "" {
			rows[i] = strings.Repeat(" ", max(0, (width-ansi.StringWidth(line))/2)) + line
		}
	}
	return rows
}
