package tui

import (
	"errors"
	"fmt"
	a "github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/interaction"
	"strings"
)

var categories = []string{"Todas", "Pendientes", "Vencidas", "Para hoy", "Entregadas", "Sin fecha"}

func (m model) panelPage() page {
	s := m.snap
	p := page{}
	add := func(label string, target screen) { p.choices = append(p.choices, choice{label, target}) }
	if m.inline && m.loadingHome() {
		return page{body: m.homeProgress()}
	}
	if m.loading {
		if m.data.Identity.Source == a.ESPOL {
			return page{body: m.statusLine("Consultando Aula Virtual Espol…")}
		}
		return page{body: m.statusLine("Consultando datos de demostración…")}
	}
	switch m.screen {
	case local:
		if !m.active() {
			p.body = "Empieza con un ejemplo"
			if m.account.Active.ID != "" {
				p.body = "Tu espacio de estudio"
			}
			p.body = m.campusHome() + p.body + "\nConsulta materias simuladas o prueba una revisión de ejemplo."
			add("Explorar el panel de demostración", preview)
			add("Probar una revisión de ejemplo", example)
			add("Configurar conexiones", setup)
			add("Ver comandos disponibles", commands)
		} else {
			if s.Tasks == nil {
				p.body = "No pudimos consultar las actividades de demostración."
				if m.data.Identity.Source == a.ESPOL {
					p.body = m.academicFailure()
					if m.stale != "" {
						p.body = m.stale
					}
				}
				add("Volver a intentar", refresh)
			} else {
				p.body = m.summaryCard() + "\n" + m.data.Identity.Label() + ". Actualizados a las " + s.Now.Format("15:04") + "."
				if m.campusPanel() {
					line := "Aula Virtual Espol: " + m.connectionState(m.campusHomeLabel())
					if m.stale == "" && !s.FetchedAt.IsZero() {
						stamp := "    Actualizado: " + s.FetchedAt.Format("15:04")
						if m.inline {
							stamp = m.theme.tint(m.theme.colors.secondary, stamp)
						}
						line += stamp
					} else if f := m.freshness(); f != "" {
						if m.inline {
							f = m.theme.tint(m.theme.colors.warning, f)
						}
						line += "\n" + f
					}
					p.body = m.summaryCard() + "\n" + line
				}
				if m.canChat() && !m.inline {
					p.body += "\n" + m.contextLabel()
				}
				if s.LinkError {
					p.body += "\nNo pudimos consultar los vínculos de esta carpeta."
				} else if len(s.Links) > 0 {
					p.body += "\nCarpeta vinculada: " + safeLabel(s.Folder)
					if s.Inherited {
						p.body += " (carpeta superior)"
					}
					if m.linked != nil {
						add("Ver detalles de la actividad", linkedTask)
					} else if len(s.Links) == 1 {
						p.body += "\nActividad vinculada no disponible."
					}
					if len(s.Links) > 1 {
						add("Elegir actividad vinculada", linksView)
					}
				} else if !m.temporary && !m.canChat() {
					p.body += "\nCarpeta actual sin vínculos."
				}
				if m.linked == nil && s.Next != nil {
					label := "Ver próxima entrega"
					if s.Coverage.Partial() {
						label += " disponible"
					}
					add(label, nextTask)
				}
				add("Consultar mi semana", weekView)
				add("Ver actividades", tasksView)
			}
			if s.Courses != nil {
				add("Ver materias", coursesView)
			}
			if m.temporary {
				add("Salir del panel de demostración", leavePreview)
			} else {
				add("Configurar conexiones", setup)
				add("Probar una revisión de ejemplo", example)
			}
			if s.Tasks != nil {
				add("Actualizar datos", refresh)
			}
		}
		if m.linkShortcut() {
			p.body += "\n/link vincular    /links consultar    /unlink desvincular"
		}
		if !m.inline || m.temporary {
			p.body += "\n" + m.accountLine()
		}
		if m.notice != "" {
			p.body += "\n" + m.notice
		}
	case linksView:
		p.body = "Actividades vinculadas\nElige con cuál quieres trabajar."
		for _, t := range s.Links {
			if t == nil {
				add("Actividad no disponible. Volver a intentar", refresh)
				continue
			}
			add(safeLabel(t.Title)+"    "+m.courseName(t.CourseID), selectLink)
		}
		add("Continuar sin seleccionar", skipLink)
	case coursesView:
		p.body = "Mis materias"
		for _, c := range s.Courses {
			n, pending, unknown := 0, 0, 0
			for _, t := range s.Tasks {
				if t.CourseID == c.ID {
					n++
					if a.Pending.Matches(t, s.Now) {
						pending++
					}
					if t.Submission.Unconfirmed() {
						unknown++
					}
				}
			}
			label := safeLabel(c.Name)
			if reason := s.Coverage.Reason(c.ID); reason != "" {
				label += "\n" + interaction.CourseReason(reason)
			} else if s.Tasks != nil {
				if m.inline {
					count := fmt.Sprintf("%d actividades", n)
					if n == 1 {
						count = "1 actividad"
					}
					count = m.theme.tint(m.theme.colors.secondary, count)
					if pending > 0 {
						v := fmt.Sprintf("%d pendientes", pending)
						if pending == 1 {
							v = "1 pendiente"
						}
						count += "    " + m.theme.tint(m.theme.colors.warning, v)
					}
					if unknown > 0 {
						count += fmt.Sprintf("    %d sin confirmar", unknown)
					}
					add(label+"\n"+count, courseView)
					continue
				}
				label += fmt.Sprintf("\nActividades: %d    Pendientes: %d", n, pending)
				if unknown > 0 {
					label += fmt.Sprintf("    Sin confirmar: %d", unknown)
				}
			}
			add(label, courseView)
		}
		if len(s.Courses) == 0 {
			p.body += "\nNo hay materias disponibles."
		}
	case filtersView:
		prior := m.history[len(m.history)-1]
		p.body = "Filtrar actividades\nMateria: " + m.courseName(prior.course) + "    Estado: " + categories[prior.category]
		scoped := prior.screen == courseView
		if m.inline {
			p.body = "Filtrar actividades"
			if scoped {
				p.body += "\n" + m.courseName(prior.course)
			}
		}
		filter := func(label string, target screen, current bool) {
			if m.inline && current {
				label += "  " + m.theme.tint(m.theme.colors.success, "✓ Actual")
			}
			add(label, target)
		}
		if !scoped {
			filter("Todas las materias", pickCourse, prior.course == "")
			for _, c := range s.Courses {
				label := safeLabel(c.Name)
				if reason := s.Coverage.Reason(c.ID); reason != "" {
					label += "    " + interaction.CourseReason(reason)
				}
				filter(label, pickCourse, c.ID == prior.course)
			}
		}
		for i, label := range categories {
			if !m.inline {
				label = "Estado: " + label
			}
			filter(label, pickCategory, i == prior.category)
		}
		if m.canResetFilters() {
			add("Restablecer filtros", resetFilters)
		}
	case courseView, tasksView, weekView:
		switch m.screen {
		case courseView:
			p.body = m.courseName(m.course)
			for _, c := range s.Courses {
				if c.ID == m.course && c.Code != "" {
					p.body += "    " + safeLabel(c.Code)
				}
			}
			p.body += "\nEstado: " + categories[m.category]
		case tasksView:
			p.body = "Mis actividades\nMateria: " + m.courseName(m.course) + "    Estado: " + categories[m.category]
		case weekView:
			p.body = "Mi semana\n" + s.Week.Start.Format("02/01/2006") + " al " + s.Week.End.AddDate(0, 0, -1).Format("02/01/2006")
		}
		headings := m.groupHeadings()
		for i, t := range m.rows() {
			if m.inline {
				add(m.taskLabel(t), detailView)
				continue
			}
			label := safeLabel(t.Title) + "    " + date(t.Due, s.Now)
			label += "\n" + m.status(t)
			if m.screen != courseView && m.course == "" {
				label += "    " + m.courseName(t.CourseID)
			}
			if heading := headings[i]; heading != "" {
				label = heading + "    " + label
			}
			add(label, detailView)
		}
		if reason := s.Coverage.Reason(m.course); reason != "" && m.screen != weekView {
			p.body += "\n" + interaction.CourseReason(reason)
			add("Volver a intentar", refresh)
		} else if s.Tasks == nil {
			p.body += "\nActividades no disponibles."
			if m.data.Identity.Source == a.ESPOL {
				p.body = m.academicFailure()
				if m.stale != "" {
					p.body = m.stale
				}
			}
			add("Volver a intentar", refresh)
		} else if len(p.choices) == 0 {
			if s.Coverage.Partial() {
				p.body += "\nNo encontramos actividades en las materias consultadas para esta vista."
			} else {
				if m.inline && (m.screen == tasksView && m.course != "" || m.category != 0) {
					p.body += "\nNo hay actividades con estos filtros."
				} else {
					p.body += "\nNo hay actividades en esta vista."
				}
			}
		}
		if m.screen == tasksView || m.screen == courseView {
			add("Filtrar actividades", filtersView)
		}
	case detailView:
		if m.canChat() && m.canReviewTasks() {
			add("Preguntar sobre esta actividad", askActivity)
			if m.inline {
				add("Revisar mi trabajo (requiere archivos)", reviewActivity)
			} else {
				add("Revisar mi trabajo", reviewActivity)
			}
		}
		d := m.detail
		p.body = safeLabel(d.Title) + "\n" + m.courseName(d.CourseID) + "\nEstado: " + m.status(d.Assignment) + "\nEntrega: " + date(d.Due, s.Now)
		if m.inline {
			both := d.Due != nil && d.Lock != nil && d.Lock.Equal(*d.Due)
			width := 8
			if both || d.Unlock != nil {
				width = 17
			}
			field := func(k, v string) string { return fmt.Sprintf("\n%-*s  %s", width, k+":", v) }
			p.body = safeLabel(d.Title) + "\n" + m.theme.tint(m.theme.colors.secondary, m.courseName(d.CourseID)) + "\n" + field("Estado", m.academicStatus(d.Assignment))
			label := "Entrega"
			if both {
				label = "Entrega y cierre"
			}
			p.body += field(label, date(d.Due, s.Now))
			if d.Unlock != nil {
				p.body += field("Disponible desde", date(d.Unlock, s.Now))
			}
			if d.Lock != nil && !both {
				p.body += field("Cierre", date(d.Lock, s.Now))
			}
		} else {
			if d.Unlock != nil {
				p.body += "\nDisponible desde: " + date(d.Unlock, s.Now)
			}
			if d.Lock != nil {
				p.body += "\nCierre: " + date(d.Lock, s.Now)
			}
		}
		if d.Instructions != nil {
			heading := "Instrucciones"
			if m.inline {
				heading = m.theme.emphasis(heading)
			}
			p.body += "\n\n" + heading + "\n" + strings.Join(cleanLines(*d.Instructions), "\n")
		} else {
			p.body += "\nInstrucciones no disponibles."
		}
		if d.Rubric != nil {
			add(fmt.Sprintf("Consultar rúbrica (%d criterios)", len(d.Rubric.Criteria)), rubricView)
		} else {
			p.body += "\n" + map[string]string{"absent": "El detalle de la actividad no incluye una rúbrica.", "unsupported": "Esta fuente no permite consultar rúbricas.", "forbidden": "No tienes acceso a la rúbrica.", "unavailable": "No pudimos consultar la rúbrica."}[d.RubricStatus]
			if d.RubricStatus == "unavailable" {
				add("Volver a intentar", retryDetail)
			}
		}
	case rubricView:
		p.body = "Rúbrica de la actividad\n" + safeLabel(m.detail.Title)
		if note := interaction.RubricNotice(m.detail.Rubric); note != "" {
			p.body += "\n" + note
		}
		for i, c := range m.detail.Rubric.Criteria {
			criterion := criterionTitle(i, c.Description)
			if m.inline {
				if i > 0 {
					p.body += "\n"
				}
				criterion = m.theme.emphasis(criterion)
			}
			p.body += "\n\n" + criterion
			if c.LongDescription != "" {
				description := safeLabel(c.LongDescription)
				if m.inline {
					description = indentRubric(description, m.rubricWidth(), 2)
				}
				p.body += "\n" + description
			}
			for j, r := range c.Ratings {
				if m.inline {
					if j > 0 || c.LongDescription != "" {
						p.body += "\n"
					}
					p.body += "\n" + m.ratingBlock(r)
					continue
				}
				p.body += "\n  " + safeLabel(r.Description)
				if r.Points != nil {
					p.body += fmt.Sprintf("    %g puntos", *r.Points)
				}
				if r.LongDescription != "" {
					p.body += "\n    " + safeLabel(r.LongDescription)
				}
			}
		}
	}
	if m.canChat() && m.screen == local {
		add("Conversar con Poli", openChat)
	}
	if m.screen != local {
		if s.Coverage.Partial() && m.screen != detailView && m.screen != rubricView {
			coverage := m.coverageMessage()
			if m.inline {
				coverage = m.theme.tint(m.theme.colors.warning, coverage)
			}
			p.body += "\n" + coverage
		}
		if m.campusPanel() && m.inline {
			title, rest, _ := strings.Cut(p.body, "\n")
			color := m.theme.colors.secondary
			if m.stale != "" {
				color = m.theme.colors.warning
			}
			p.body = title + "\n" + m.theme.tint(color, m.freshness())
			if rest != "" {
				p.body += "\n" + rest
			}
		} else if m.campusPanel() {
			p.body = m.freshness() + "\n" + p.body
		}
		p.body = m.data.Identity.Label() + "\n" + p.body
		p.choices = append(p.choices, goBack)
	}
	if m.detailForbidden {
		p.body = "No tienes acceso a esta actividad.\n" + p.body
	} else if m.panelError {
		p.body = "Consulta interrumpida o no disponible. Vuelve a intentarlo.\n" + p.body
	}
	return p
}
func cleanLines(s string) []string {
	lines := strings.Split(s, "\n")
	for i := range lines {
		lines[i] = safeLabel(lines[i])
	}
	return lines
}

func (m model) academicFailure() string {
	if errors.Is(m.snap.Error, a.ErrForbidden) {
		return "Acceso restringido. Revisa tus permisos en Aula Virtual Espol."
	}
	return "No pudimos consultar Aula Virtual Espol. Inténtalo de nuevo."
}
func (m model) coverageMessage() string {
	c := m.snap.Coverage
	lines := []string{interaction.CoverageNotice(c)}
	for _, issue := range c.Issues {
		lines = append(lines, m.courseName(issue.CourseID)+": "+interaction.CourseReason(issue.Reason)+".")
	}
	return strings.Join(lines, "\n")
}
