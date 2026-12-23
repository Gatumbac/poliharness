package tui

import (
	acad "github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/review"
	"github.com/charmbracelet/x/ansi"
	"strings"
)

func (m model) statusBar(w int) []string {
	if m.screen != local || m.temporary || (m.loading && !m.loadingHome()) || m.chat.ask != nil || m.chat.browsing || m.height < 6 || w < 12 {
		return nil
	}
	t, c, a := m.theme, m.chat, m.account
	if !m.canChat() && !(m.loadingHome() && m.chatConfigured()) {
		state := "IA sin configurar"
		if a.Active.ID != "" {
			state = "Selecciona un modelo"
			if !a.Present {
				state = "IA: requiere clave"
			}
		}
		return []string{t.tint(t.colors.secondary, ansi.Truncate(state, w, "…"))}
	}
	mode := c.request().Review.Mode
	scope, detail := "Consulta general", ""
	color := t.colors.secondary
	if mode == review.Academic || mode == review.Local {
		scope = "Sin autorizar"
		color = t.colors.warning
		granted := c.live != nil && c.live.ctx.Err() == nil && c.info.Mode == mode
		if mode == review.Academic {
			label := "Actividad"
			if m.data.Identity.Source == acad.Demo {
				label = "Demo"
			}
			title := c.title
			if title == "" {
				title = c.info.Assignment
			}
			detail = label
			if title != "" {
				detail += ": " + safeLabel(title)
			}
			if granted {
				scope = "Solo actividad"
				color = t.colors.cyan
				if c.info.Files {
					scope = "Actividad y carpeta"
				}
			}
		} else {
			detail = "Carpeta local"
			if granted && c.info.Files {
				scope = "Con carpeta"
				color = t.colors.cyan
				if c.info.Project != "" {
					detail = "Carpeta: " + safeLabel(c.info.Project)
				}
			}
		}
	}
	model := safeLabel(a.Model)
	left := safeLabel(a.Active.DisplayName) + " / " + model
	room := w - ansi.StringWidth(scope)
	if ansi.StringWidth(left)+2 > room {
		left = model
	}
	if ansi.StringWidth(left)+2 > room {
		left = ""
	}
	if left != "" {
		left = t.tint(t.colors.secondary, left) + strings.Repeat(" ", room-ansi.StringWidth(left))
	}
	lines := []string{left + t.tint(color, ansi.Truncate(scope, w, "…"))}
	if detail != "" {
		lines = append(lines, t.tint(t.colors.secondary, ansi.Truncate(detail, w, "…")))
	}
	return lines
}
