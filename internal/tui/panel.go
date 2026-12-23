package tui

import (
	tea "charm.land/bubbletea/v2"
	"context"
	"errors"
	"fmt"
	a "github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/credentials"
	"github.com/Gatumbac/poliharness/internal/demo"
	"github.com/Gatumbac/poliharness/internal/interaction"
	"github.com/charmbracelet/x/ansi"
	"slices"
	"strings"
	"time"
	"unicode"
)

const (
	preview screen = 10 + iota
	coursesView
	courseView
	tasksView
	filtersView
	pickCourse
	pickCategory
	weekView
	detailView
	rubricView
	linksView
	selectLink
	skipLink
	refresh
	nextTask
	linkedTask
	leavePreview
	retryDetail
)

type dashboard struct {
	stale                                  string
	data                                   interaction.Coursework
	snap                                   interaction.Snapshot
	temporary, loading, panelError, loaded bool
	detailForbidden                        bool
	linked                                 *a.Assignment
	detail                                 a.Detail
}
type panelResult struct {
	id       uint64
	snapshot interaction.Snapshot
	detail   a.Detail
	task     bool
	err      error
}

func (m model) active() bool {
	if !m.data.Identity.Valid(m.data.Origin) {
		return false
	}
	if m.data.Identity.Source == a.ESPOL {
		return m.lifetime != nil && m.lifetime.Err() == nil
	}
	return m.temporary || m.saved == a.Demo && !m.connected()
}
func (m model) onPanel() bool {
	switch m.screen {
	case local, coursesView, courseView, tasksView, filtersView, weekView, detailView, rubricView, linksView:
		return m.data.Now != nil
	}
	return false
}
func (m *model) ensurePanel() tea.Cmd {
	if m.screen == local && !m.temporary && m.connected() && m.lifetime == nil && m.service != nil && m.service.CampusPanel != nil {
		access, err := m.session.Access()
		if err == nil {
			m.dashboard = dashboard{data: m.service.CampusPanel(access)}
			m.access = access
			m.lifetime = access.Lifetime
		}
	}
	if m.onPanel() && m.active() && !m.loaded && !m.loading {
		return m.fetch(nil)
	}
	return nil
}
func (m *model) fetch(task *a.Assignment) tea.Cmd {
	m.discard()
	m.loading = true
	if m.campusPanel() {
		m.notice = ""
	}
	m.panelError = false
	m.detailForbidden = false
	ctx, cancel := context.WithCancel(m.academicContext())
	m.cancel = cancel
	data, tmp, service := m.data, m.temporary, m.snap.Service
	r := panelResult{id: m.id, task: task != nil}
	done := make(chan panelResult, 1)
	m.workers.Go(func() {
		if task == nil {
			r.snapshot = data.Load(ctx, tmp)
		} else {
			r.detail, r.err = service.Task(ctx, task.CourseID, task.ID)
		}
		done <- r
	})
	return m.withSpinner(func() tea.Msg { return <-done })
}
func (m *model) acceptPanel(r panelResult) {
	if !m.loading || r.id != m.id {
		return
	}
	if !m.checkCampus() {
		return
	}
	if errors.Is(r.err, context.Canceled) || errors.Is(r.snapshot.Error, context.Canceled) {
		m.loading = false
		m.discard()
		return
	}
	if errors.Is(r.err, a.ErrExpired) || errors.Is(r.snapshot.Error, a.ErrExpired) {
		m.disconnectCampus(true)
		return
	}
	m.loading = false
	m.discard()
	if !r.task {
		m.focus = 0
		m.scroll = 0
	}
	if r.task {
		if r.err != nil {
			m.panelError = true
			m.detailForbidden = errors.Is(r.err, a.ErrForbidden)
			return
		}
		m.detail = r.detail
		m.visit(detailView)
		m.focus = 0
		m.scroll = 0
		return
	}
	if m.campusPanel() && m.snap.Tasks != nil && recoverable(r.snapshot) {
		m.snap.Recalculate(m.data.Now().In(m.snap.Now.Location()))
		m.stale = "No pudimos actualizar tus datos."
		return
	}
	m.stale = ""
	m.detail = a.Detail{}
	first := !m.loaded
	if m.campusPanel() {
		m.notice = ""
		if !first && r.snapshot.Error == nil && !r.snapshot.Coverage.Partial() {
			m.notice = "Datos actualizados."
		}
	}
	m.loaded = true

	old := m.linked
	m.snap = r.snapshot
	m.linked = nil
	for _, t := range m.snap.Links {
		if t != nil && (len(m.snap.Links) == 1 && old == nil || old != nil && old.CourseID == t.CourseID && old.ID == t.ID) {
			m.linked = t
		}
	}
	if first && m.snap.Tasks != nil && len(m.snap.Links) > 1 {
		m.visit(linksView)
	}
}
func (m model) rows() []a.Assignment {
	var rows []a.Assignment
	if m.screen == weekView {
		for _, g := range m.weekGroups() {
			rows = append(rows, g.tasks...)
		}
		return rows
	}
	for _, t := range m.snap.Tasks {
		if (m.course == "" || t.CourseID == m.course) && a.Filter(m.category).Matches(t, m.snap.Now) {
			rows = append(rows, t)
		}
	}
	// Sort only the displayed copy. Equal deadlines retain the source order.
	slices.SortStableFunc(rows, func(x, y a.Assignment) int {
		if x.Due == nil && y.Due == nil {
			return 0
		}
		if x.Due == nil {
			return 1
		}
		if y.Due == nil {
			return -1
		}
		return y.Due.Compare(*x.Due)
	})

	return rows
}
func (m *model) panelAction(target screen) (tea.Cmd, bool) {
	if target == home || target == leavePreview || target == previous && m.temporary && m.screen == local {
		if m.temporary {
			m.leaveDemo()
			m.navigation = navigation{position: position{screen: local}}
			return nil, true
		}
		return nil, false
	}
	if target == setup && m.temporary {
		m.leaveDemo()
		m.navigation = navigation{position: position{screen: local}}
	}
	if !m.onPanel() {
		return nil, false
	}
	m.panelError = false
	m.detailForbidden = false
	if target == previous && m.screen == local {
		return nil, true
	}
	switch target {
	case preview:
		if m.campusPanel() {
			previous := m.dashboard
			m.suspended = &previous
			m.dashboard = dashboard{data: m.base}
		}
		if m.data.Source == nil {
			m.data.Identity = a.DemoIdentity()
			m.data.Source = func(now time.Time) a.Source { return demo.NewCoursework(now) }
		}
		m.focus = 0
		m.temporary = true
		return m.fetch(nil), true
	case refresh:
		m.navigation = navigation{position: position{screen: local}}
		return m.fetch(nil), true
	case retryDetail:
		return m.fetch(&m.detail.Assignment), true
	case linkedTask:
		return m.fetch(m.linked), true
	case nextTask:
		return m.fetch(m.snap.Next), true
	case detailView:
		rows := m.rows()
		return m.fetch(&rows[m.focus]), true
	case selectLink:
		m.linked = m.snap.Links[m.focus]
		m.visit(previous)
		m.focus = 0
	case skipLink:
		m.linked = nil
		m.visit(previous)
		m.focus = 0
	case courseView:
		id := m.snap.Courses[m.focus].ID
		m.visit(courseView)
		m.course = id
	case resetFilters:
		m.visit(previous)
		m.focus, m.scroll, m.category = 0, 0, 0
		if m.screen != courseView {
			m.course = ""
		}
	case pickCourse, pickCategory:
		i := m.focus
		m.visit(previous)
		m.focus = 0
		m.scroll = 0
		if target == pickCourse {
			m.course = ""
			if i > 0 {
				m.course = m.snap.Courses[i-1].ID
			}
		} else {
			m.category = i
			if m.screen != courseView {
				m.category -= 1 + len(m.snap.Courses)
			}
		}
	case filtersView, coursesView, tasksView, weekView, linksView, rubricView:
		m.visit(target)
	default:
		return nil, false
	}
	return nil, true
}
func safeLabel(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return ' '
		}
		return r
	}, s)
}
func (m model) courseName(id string) string {
	for _, c := range m.snap.Courses {
		if c.ID == id {
			return safeLabel(c.Name)
		}
	}
	return "Todas"
}
func date(t *time.Time, now time.Time) string {
	if t == nil {
		return "Sin fecha de entrega"
	}
	if t.Year() == now.Year() && t.YearDay() == now.YearDay() {
		return "Hoy " + t.Format("15:04")
	}
	return t.Format("02/01/2006 15:04")
}
func (m model) status(t a.Assignment) string {
	return interaction.AssignmentStatus(t, m.snap.Now)
}
func (m model) accountLine() string {
	p := m.account
	if p.Active.ID == "" {
		return "IA: Sin configurar"
	}
	model := safeLabel(p.Model)
	if model == "" {
		model = "Sin seleccionar"
	}
	s := "Proveedor: " + safeLabel(p.Active.DisplayName) + "    Modelo: " + model
	if !p.Present {
		s += "    Requiere clave"
	}
	return s
}
func (m model) summaryCard() string {
	s := m.snap
	title := "Tu semana"
	lines := []string{fmt.Sprintf("Materias: %d    Pendientes en total: %d    Hoy: %d", len(s.Courses), s.Pending, s.Today)}
	next, empty := "Próxima entrega", "No hay próximas entregas con fecha."
	if s.Coverage.Partial() {
		lines = []string{fmt.Sprintf("Pendientes encontrados: %d    Hoy: %d", s.Pending, s.Today)}
		next = "Próxima entrega disponible"
		empty = "No encontramos próximas entregas en las materias consultadas."
	} else if s.Error != nil {
		return m.academicFailure()
	}
	unknown := 0
	for _, task := range s.Tasks {
		if task.Submission.Unconfirmed() {
			unknown++
		}
	}
	if unknown > 0 {
		if s.Coverage.Partial() {
			lines = append(lines, fmt.Sprintf("Estados sin confirmar: %d", unknown))
		} else {
			lines[0] = fmt.Sprintf("Materias: %d  Pendientes: %d  Hoy: %d  Sin confirmar: %d", len(s.Courses), s.Pending, s.Today, unknown)
		}
	}
	if t := m.linked; t != nil {
		title = "Tu trabajo actual"
		lines = []string{safeLabel(t.Title), m.courseName(t.CourseID), m.status(*t), date(t.Due, s.Now)}
	} else if t := s.Next; t != nil {
		lines = append(lines, next, m.courseName(t.CourseID), safeLabel(t.Title)+"    "+date(t.Due, s.Now))
	} else {
		lines = append(lines, empty)
	}
	if s.Coverage.Partial() {
		lines = append(lines, strings.Split(m.coverageMessage(), "\n")...)
	}
	return m.card(title, lines)
}

func (m model) card(title string, lines []string) string {
	if m.width < 60 || m.height < 18 {
		return title + "\n" + strings.Join(lines, "\n")
	}
	box := max(24, fit(m.width, m.height).width)
	inner := box - 4
	out := "╭─ " + title + " " + strings.Repeat("─", max(1, box-5-ansi.StringWidth(title))) + "╮"
	for _, line := range lines {
		wrapped := ansi.Hardwrap(ansi.Wordwrap(line, inner, ""), inner, false)
		for _, part := range strings.Split(wrapped, "\n") {
			out += "\n│ " + part + strings.Repeat(" ", max(0, inner-ansi.StringWidth(part))) + " │"
		}
	}
	return out + "\n╰" + strings.Repeat("─", box-2) + "╯"
}

// Refresh before using stale menu indices. A rollover can reorder the demo.
func (m *model) rollover(force bool) tea.Cmd {
	if !m.onPanel() || m.loading || m.busy || m.snap.Tasks == nil {
		return nil
	}
	old := m.snap.Now
	now := m.data.Now().In(old.Location())
	due := m.snap.Next
	if !force && old.Year() == now.Year() && old.YearDay() == now.YearDay() && (due == nil || !due.Due.Before(now)) {
		return nil
	}
	if m.campusPanel() {
		if force {
			return m.route(refresh)
		}
		m.snap.Recalculate(now)
		m.notice = ""
		m.navigation = navigation{position: position{screen: local}}
		return func() tea.Msg { return panelResult{} }
	}
	clock := m.data.Now
	m.data.Now = func() time.Time { return now }
	cmd := m.route(refresh)
	m.data.Now = clock
	return cmd
}

func (m model) academicContext() context.Context {
	if !m.temporary && m.lifetime != nil {
		return m.lifetime
	}
	return m.ctx
}

func (m *model) useCoursework(data interaction.Coursework) {
	if data.Identity.Source == a.Demo {
		m.base = data
	}
	if m.lifetime != nil {
		m.disconnectCampus(false)
	}
	if data.Identity.Source == a.ESPOL {
		if m.session == nil {
			return
		}
		access, err := m.session.Access()
		if err != nil || access.Identity != data.Identity {
			return
		}
		m.access = access
		m.lifetime = access.Lifetime
		data.Source = func(time.Time) a.Source { return access.Source }
		m.campusStatus, _ = m.session.Status(m.ctx)
	}
	m.data = data
}

func (m *model) disconnectCampus(expired bool) {
	if m.session != nil {
		m.campusStatus, _ = m.session.Status(m.ctx)
	}
	m.discard()
	m.drafts = nil
	m.endChat()
	m.access = interaction.AcademicAccess{}
	m.lifetime = nil

	if expired && m.campusStatus.State != interaction.Expired {
		m.notice = "La conexión cambió en otra terminal. Revisa tu cuenta en Conexiones."
	} else if expired {
		m.notice = "La sesión de Aula Virtual Espol expiró. Genera un nuevo token en https://aulavirtual.espol.edu.ec/profile/settings y vuelve a conectarte."
	}
	m.suspended = nil
	m.dashboard = dashboard{data: m.base}
	if m.data.Now == nil {
		m.data.Now = time.Now
	}
	m.navigation = navigation{}
	m.screen = local
}

func (m model) campusPanel() bool { return m.data.Identity.Source == a.ESPOL }
func (m *model) leaveDemo() {
	if m.suspended != nil {
		m.dashboard = *m.suspended
		m.suspended = nil
		m.checkCampus()
	} else {
		m.dashboard = dashboard{data: m.data}
	}
}
func (m *model) cancelPanel() {
	m.loading = false
	m.discard()
	if m.campusPanel() && m.screen == local {
		if m.lifetime != nil && m.lifetime.Err() != nil {
			m.disconnectCampus(true)
			return
		}
		m.loaded = true
		m.stale = "Consulta cancelada."
	} else {
		m.panelError = true
	}
}
func recoverable(s interaction.Snapshot) bool {
	if !errors.Is(s.Error, a.ErrUnavailable) && !errors.Is(s.Error, context.DeadlineExceeded) {
		return false
	}
	for _, issue := range s.Coverage.Issues {
		if issue.Reason != "unavailable" {
			return false
		}
	}
	return true
}
func (m model) freshness() string {
	if m.snap.FetchedAt.IsZero() {
		return m.stale
	}
	label := "Última consulta: " + m.snap.FetchedAt.Format("02/01/2006 15:04")
	if m.stale != "" {
		return m.stale + " " + label
	}
	return label
}

// checkCampus runs at interaction boundaries, never during rendering.
func (m *model) checkCampus() bool {
	if m.lifetime == nil {
		return true
	}
	err := m.access.Validate(m.ctx)
	if err == nil {
		return true
	}
	if m.secret != nil {
		m.abandonToken()
	}
	m.disconnectCampus(true)
	if !errors.Is(err, context.Canceled) && !errors.Is(err, credentials.ErrConflict) {
		m.notice = "No pudimos comprobar la credencial guardada. Vuelve a conectarte desde Conexiones."
	}
	return false
}
