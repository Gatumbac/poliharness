package tui

import (
	"github.com/charmbracelet/x/ansi"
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
	return "Carpeta: " + name
}

func (m model) folderRows() []string {
	if m.workingFolder == "" || m.screen != local || m.height < 12 || m.width < 20 || m.chat.ask != nil || m.chat.browsing {
		return nil
	}
	return []string{m.theme.tint(m.theme.colors.secondary, ansi.Truncate(m.workingFolder, fit(m.width, m.height).width, "…"))}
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
