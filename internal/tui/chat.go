package tui

import (
	tea "charm.land/bubbletea/v2"
	a "github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/interaction"
	"github.com/Gatumbac/poliharness/internal/review"
	"github.com/charmbracelet/x/ansi"
	"github.com/rivo/uniseg"
	"strconv"
	"strings"
	"unicode/utf8"
)

const openChat screen = 28
const askActivity screen = 29

type conversation struct {
	linksOnly                             bool
	commands                              commandState
	markdown                              *replyCache
	reading                               bool
	reassessing                           bool
	assessing                             bool
	intent                                string
	report                                *review.Report
	browsing                              bool
	criterion                             int
	detail                                bool
	menu, pending, trimmed, multi, manual bool
	draft, notice, instructions           string
	streaming                             *strings.Builder
	cursor, index, scroll, bytes          int
	history                               []message
	noticeKind                            messageKind
	live                                  *dialog
	ask                                   *decision
	info                                  interaction.SessionInfo
	scope                                 interaction.Request
	title                                 string
}

func (m model) canChat() bool {
	return m.chatConfigured() && !m.busy && !m.loading
}

func (m model) chatConfigured() bool {
	return m.service != nil && m.account.Present && m.account.Model != "" && m.onPanel()
}
func (m model) writing() bool {
	return (m.canChat() || m.chat.linksOnly) && m.screen == local && !m.chat.menu
}
func (c conversation) request() interaction.Request {
	if c.scope.Review.Mode != "" {
		return c.scope
	}

	return interaction.Request{Review: review.Request{Mode: review.General}}
}
func activityRequest(t a.Assignment, files bool) interaction.Request {
	return interaction.Request{Files: files, Review: review.Request{Mode: review.Academic, Course: t.CourseID, Assignment: t.ID}}
}
func (m model) canReviewTasks() bool { return !m.campusPanel() || m.access.AllowsReview() }

func (m *model) decide(i int) tea.Cmd {
	c := &m.chat
	p := c.ask
	if p == nil || i < 0 || i >= len(p.options) {
		return nil
	}
	c.ask = nil
	c.index = 0
	c.scroll = 0
	if p.answer != nil {
		p.answer <- i
		return m.withSpinner(c.live.wait)
	}
	if p.links != nil {
		m.chooseLink(p, i)
		return nil
	}
	intent := c.intent
	if i == 0 {
		c.intent = ""
		return nil
	}
	if n := i - (len(p.options) - len(p.targets)); n >= 0 {
		if t := m.resolveTarget(p.targets[n]); t != nil {
			return m.pickActivity(*t)
		}
		c.intent = ""
		c.notice = "Actividad no disponible. Usa /refresh."
		return nil
	}
	if intent != "" {
		i++
	}
	if intent == "" && (i == 1 && c.request().Review.Mode == review.General || i == 2 && c.request().Review.Mode == review.Local) {
		return nil
	}

	if i == 1 {
		m.setScope(interaction.Request{Review: review.Request{Mode: review.General}}, "Consulta general")
	} else {
		m.setScope(interaction.Request{Review: review.Request{Mode: review.Local}}, "Carpeta local")
		m.saveDraft()
		m.chat.draft = ""
		m.chat.cursor = 0
		m.chat.manual = true
		m.chat.intent = intent
	}
	return nil
}
func (m *model) pickActivity(t a.Assignment) tea.Cmd {
	if !m.canReviewTasks() {
		return nil
	}
	intent := m.chat.intent
	if intent == "" && m.draftKey(m.chat.request()) == m.draftKey(activityRequest(t, true)) {
		m.chat.menu = false
		return nil
	}
	m.setScope(activityRequest(t, true), safeLabel(t.Title))
	if intent != "" {
		return m.chatLine(intent)
	}
	return nil
}
func (m *model) setScope(q interaction.Request, title string) {
	m.saveDraft()
	m.endChat()
	m.navigation = navigation{position: position{screen: local}}
	m.chat.scope = q
	m.chat.title = title
	m.restoreDraft()
}
func (c *conversation) insert(s string) {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	if !utf8.ValidString(s) || strings.Join(cleanLines(s), "\n") != s || len(s)+len(c.draft) > 4096 {
		c.notice = "Texto no admitido. Usa hasta 4096 bytes sin caracteres de control."
		return
	}
	c.commands = commandState{}
	c.draft = c.draft[:c.cursor] + s + c.draft[c.cursor:]
	c.cursor += len(s)
}
func (m *model) chatLine(line string) tea.Cmd {
	if m.campusPanel() {
		m.rollover(false)
	}
	c := &m.chat
	line = strings.TrimSpace(line)
	c.noticeKind = messageNotice
	c.notice = ""
	c.scroll = 0
	c.reading = false
	if c.manual && !strings.HasPrefix(line, "/") {
		if line == "" && c.intent != "" {
			c.notice = "Escribe los requisitos para evaluar tu trabajo."
			return nil
		}
		c.manual = false
		c.instructions = line
		m.restoreDraft()
		if c.intent != "" {
			intent := c.intent
			c.intent = ""
			return m.chatLine(intent)
		}
		return nil
	}
	if line == "" {
		return nil
	}
	if c.manual && strings.HasPrefix(line, "/") {
		c.intent = ""
		c.manual = false
	}
	if c.linksOnly && line != "/link" && line != "/links" && line != "/unlink" && line != "/exit" && line != "/quit" {
		m.endChat()
		m.notice = "Usa /link, /links o /unlink para gestionar los vínculos."
		return nil
	}
	switch line {
	case "/exit", "/quit":
		m.endChat()
		m.exiting = true
		return tea.Quit
	case "/cancel":
		m.endChat()
		m.chat.notice = "Consulta cancelada."
	case "/link", "/links", "/unlink":
		m.openLinks(line)
	case "/context":
		c.manual = false
		m.contextMenu()
	case "/new":
		delete(m.drafts, m.draftKey(c.request()))
		m.endChat()
		m.restoreDraft()
		m.chat.notice = "Nueva conversación."
	case "/help":
		c.notice = commandHelp()
	case "/status":
		if c.live == nil {
			c.notice = "Sin autorización vigente."
		} else {
			c.notice = scopeText(c.info) + "\nAutorización vigente para esta sesión."
		}
	case "/home", "/back":
		c.manual = false
		c.menu = true
	case "/connections":
		return m.route(setup)
	case "/models":
		m.endChat()
		m.visit(setup)
		return m.accountAction(changeModel)
	case "/demo":
		c.notice = "Comando desconocido. Escribe /help para consultar los comandos."
		return nil
	case "/refresh":
		if m.active() {
			return m.route(refresh)
		}
		c.notice = "Conecta Aula Virtual Espol desde /connections."
		return nil
	case "/courses", "/tasks", "/week":
		if m.snap.Tasks == nil && !(line == "/courses" && m.snap.Courses != nil) {
			if m.snap.Error != nil {
				c.notice = m.academicFailure()
				return nil
			}
			c.notice = "Conecta Aula Virtual Espol desde /connections."
			return nil
		}
		return m.route(map[string]screen{"/courses": coursesView, "/tasks": tasksView, "/week": weekView}[line])
	default:
		if line == "/report" || strings.HasPrefix(line, "/report ") {
			return m.openReport(line)
		}
		turn := interaction.ParseTurn(line)
		if turn.Kind == interaction.Assessment {
			switch c.request().Review.Mode {
			case review.General:
				c.intent = line
				if t := m.currentLink(); t != nil && c.live == nil {
					return m.pickActivity(*t)
				}
				m.contextMenu()
				return nil
			case review.Academic:
				if c.live != nil && !c.info.Files {
					c.notice = "Para una evaluación formal, inicia una nueva conversación (/new) y autoriza la carpeta."
					return nil
				}
			case review.Local:
				if c.instructions == "" {
					if c.live != nil {
						m.setScope(c.scope, c.title)
					}
					c.intent = line
					c.manual = true
					return nil
				}
			}
		} else if strings.HasPrefix(line, "//") {
			line = line[1:]
			turn.Question = line
		} else if strings.HasPrefix(line, "/") {
			c.notice = "Comando desconocido. Escribe /help."
			return nil
		}
		return m.submitChat(line, turn)
	}
	return nil
}
func (m *model) chatKey(k tea.KeyPressMsg) tea.Cmd {
	c := &m.chat
	key := k.String()
	if key == "ctrl+d" {
		m.endChat()
		m.exiting = true
		return tea.Quit
	}
	if p := m.commandPopup(); p != nil {
		if handled, cmd := m.commandKey(p, key); handled {
			return cmd
		}
	}
	if key == "backspace" || key == "enter" {
		c.commands = commandState{}
	}
	if c.browsing && key != "ctrl+c" {
		m.reportKey(key)
		return nil
	}
	if key == "esc" || key == "ctrl+c" {
		if c.pending {
			c.live.cancel()
			c.notice = "Cancelando…"
			if c.ask != nil {
				c.ask = nil
				return c.live.wait
			}
			return nil
		}
		if c.ask != nil {
			return m.decide(0)
		}
		if key == "ctrl+c" {
			m.endChat()
			m.exiting = true
			return tea.Quit
		}
		if c.manual || c.linksOnly {
			m.endChat()
			return nil
		}
		c.menu = true
		return nil
	}
	if m.width < 20 || m.contentHeight() < 6 {
		return nil
	}
	if c.ask != nil && c.ask.picker {
		return m.pickerKey(key, k.Text)
	}
	if m.navigateText(key, true) {
		return nil
	}
	if p := c.ask; p != nil {
		switch key {
		case "up", "shift+tab":
			c.scroll = 0
			c.index = (c.index + len(p.options) - 1) % len(p.options)
		case "down", "tab":
			c.scroll = 0
			c.index = (c.index + 1) % len(p.options)
		case "enter":
			if c.index != 0 && c.scroll < m.chatLimit() {
				c.scroll = min(m.chatLimit(), c.scroll+max(1, m.contentHeight()-6))
				return nil
			}
			return m.decide(c.index)
		}
		return nil
	}
	if c.pending {
		return nil
	}
	switch key {
	case "tab", "shift+tab":
		if c.linksOnly {
			m.endChat()
			return nil
		}
		c.menu = !c.menu
	case "enter":
		line := c.draft
		c.draft = ""
		c.cursor = 0
		return m.chatLine(line)
	case "alt+enter", "shift+enter":
		c.insert("\n")
	case "left", "backspace":
		n := 0
		for g := uniseg.NewGraphemes(c.draft[:c.cursor]); g.Next(); {
			n = len(g.Str())
		}
		if key == "backspace" {
			c.draft = c.draft[:c.cursor-n] + c.draft[c.cursor:]
		}
		c.cursor -= n
	case "right", "delete":
		g := uniseg.NewGraphemes(c.draft[c.cursor:])
		g.Next()
		n := len(g.Str())
		if key == "delete" {
			c.commands = commandState{}
			c.draft = c.draft[:c.cursor] + c.draft[c.cursor+n:]
		} else {
			c.cursor += n
		}
	case "home":
		c.cursor = 0
	case "end":
		c.cursor = len(c.draft)
	case "up", "down":
		if c.live == nil && !c.manual && c.draft == "" {
			c.draft = m.suggestion()
			c.cursor = len(c.draft)
		}
	default:
		if k.Text != "" {
			c.insert(k.Text)
		}
	}
	return nil
}
func (m model) suggestion() string {
	switch m.chat.request().Review.Mode {
	case review.Academic:
		return "¿Qué me pide esta actividad?"
	case review.Local:
		return "¿Cómo está organizado mi trabajo?"
	}
	if m.currentLink() != nil {
		return "/review"
	}
	return "¿Cómo puedo organizar una investigación?"
}
func (m model) contextLabel() string {
	c := m.chat
	title := c.title
	if title == "" {
		title = "Consulta general"
	}
	q := c.request()
	if q.Review.Mode == review.Academic {
		if m.data.Identity.Source == a.Demo {
			title += " (demostración)"
		} else {
			title += " (" + m.data.Identity.Label() + ")"
		}
		if !q.Files || !c.info.Files {
			title += "\nArchivos: Sin acceso"
		} else {
			title += "\nCon carpeta"
		}
	}
	return "Contexto: " + title
}

func (m model) chatText() string { return m.chatBody(0) }
func (m model) chatBody(w int) string {
	c := m.chat
	if c.ask != nil {
		text := c.ask.text
		if w > 0 {
			lines := strings.Split(text, "\n")
			lines[0] = m.theme.emphasis(lines[0])
			if c.ask.approval {
				for i, line := range lines[1:] {
					label, value, ok := strings.Cut(line, ": ")
					if ok && !strings.HasPrefix(label, " ") {
						lines[i+1] = m.theme.emphasis(label+":") + " " + value
						if label == "Proveedor" || label == "Carpeta" || label == "Archivos" {
							lines[i+1] = "\n" + lines[i+1]
						}
					}
				}
			}
			text = strings.Join(lines, "\n")
		}
		if m.width < 40 || len(c.ask.options) > m.contentHeight()-9 || ansi.StringWidth(c.ask.options[c.index])+2 > fit(m.width, m.height).width {
			return text + "\nSelección: " + c.ask.options[c.index]
		}
		return text
	}
	if c.browsing {
		if w > 0 && c.detail {
			return m.criterionDetail()
		}
		if w > 0 && !c.detail {
			text, _ := m.reportIndex(w)
			return text
		}
		return c.reportText()
	}
	if w > 0 && m.loadingHome() {
		return m.homeProgress()
	}
	s := m.campusHome()
	if w == 0 {
		s += m.contextLabel()
	} else {
		s = strings.TrimSuffix(s, "\n")
		if len(c.history) > 0 && m.message == "" && m.notice == "" && m.stale == "" {
			s = ""
		}
	}
	if len(c.history) == 0 {
		if m.active() && m.snap.Error != nil {
			s = m.academicFailure() + "\n" + s
		}
		if m.campusStatus.State == interaction.Expired {
			s = "La sesión de Aula Virtual Espol expiró. Genera un nuevo token en https://aulavirtual.espol.edu.ec/profile/settings y vuelve a conectarte.\n" + s
		}
		if m.active() && m.snap.Tasks != nil {
			if m.campusPanel() {
				s = m.summaryCard() + "\n" + s
			} else {
				s = m.summaryCard() + "\n" + m.data.Identity.Label() + ".\n" + s
			}
		}
		suggestion := m.suggestion()
		hint := "↑  " + suggestion
		if suggestion == "/review" {
			hint = "/review  Revisar esta actividad con tu carpeta"
		}
		if w == 0 {
			s += "\n" + m.accountLine() + "\n\n" + hint
		} else if c.draft == "" && !c.manual {
			s = strings.TrimSuffix(s, "\n")
			s += "\n\n" + m.theme.tint(m.theme.colors.secondary, hint)
		} else if m.contentHeight() >= 24 {
			s = strings.TrimSuffix(s, "\n") + "\n\n"
		}
	}
	if c.trimmed {
		s += "\nSe ocultaron mensajes anteriores."
	}
	if len(c.history) > 0 {
		s += "\n\n" + m.theme.renderTranscript(c.history, w, c.markdown)
	}
	if c.streaming != nil {
		s += "\n\n" + m.theme.renderTranscript([]message{{messageStream, c.streaming.String()}}, w, c.markdown)
	}
	if c.notice != "" {
		notice := c.notice
		if c.pending && c.ask == nil {
			notice = m.statusLine(notice)
		} else if w > 0 {
			kind := messageNotice
			if c.noticeKind == messageError {
				kind = messageError
			}
			notice = m.theme.transcript([]message{{kind, notice}}, w)
		}
		s += "\n\n" + notice
	}
	if c.manual {
		if c.intent != "" {
			s += "\nEscribe los requisitos de tu trabajo."
		} else {
			s += "\nInstrucciones del trabajo (opcional)"
		}
	}
	if w > 0 {
		return strings.TrimLeft(s, "\n")
	}
	return s
}
func (m model) chatLines() ([]string, []string) {
	c := m.chat
	w := max(1, fit(m.width, m.height).width)
	wrap := func(s string) []string { return strings.Split(ansi.Hardwrap(s, w, false), "\n") }
	var footer []string
	bar := m.statusBar(w)
	if c.ask != nil {
		hint := m.theme.hints(w, shortcut{"↑ ↓", "elegir"}, shortcut{"Enter", "confirmar"}, shortcut{"Esc", "cancelar"})
		count := strconv.Itoa(c.index+1) + "/" + strconv.Itoa(len(c.ask.options)) + "    "
		if ansi.StringWidth(count+hint) > w {
			count = ""
		}
		footer = []string{m.theme.option(c.ask.options[c.index], true), count + hint}
		if m.contentHeight() >= 14 && len(c.ask.options) <= m.contentHeight()-9 {
			footer = nil
			for i, opt := range c.ask.options {
				footer = append(footer, m.theme.option(opt, i == c.index))
			}
			footer = append(footer, hint)
		}
	} else if c.browsing {
		footer = []string{m.theme.hints(w, shortcut{"↑ ↓", "elegir criterio"}, shortcut{"Enter", "ver detalle"}, shortcut{"Esc", "volver"})}
		if len(c.report.Findings) == 0 {
			footer = []string{m.theme.hints(w, shortcut{"Esc", "volver"})}
		} else if c.detail && len(c.report.Findings) == 1 {
			footer = []string{m.theme.hints(w, shortcut{"Esc", "volver"})}
		} else if c.detail {
			footer = []string{m.theme.hints(w, shortcut{"← →", "cambiar criterio"}, shortcut{"Esc", "volver"})}
		}
	} else if c.pending {
		footer = append(bar, m.theme.cancelHint(w))
	} else {
		footer = append(m.composeRows(w, len(bar)), bar...)
		footer = append(footer, m.theme.hints(w, shortcut{"Tab", "para abrir el menú"}, shortcut{"/context", "cambiar contexto"}, shortcut{"/help", "ver ayuda"}))
	}
	if m.loadingHome() {
		footer[len(footer)-1] = m.theme.cancelHint(w)
	}
	text := m.chatBody(w)
	if (c.ask != nil || c.browsing || len(c.history) == 0 && c.streaming == nil) && !strings.HasPrefix(text, "╭") {
		text = ansi.Wordwrap(text, w, "")
	}
	return wrap(text), footer
}
func (m model) chatLimit() int {
	body, footer := m.chatLines()
	return windowFor(len(body), m.contentHeight()-m.folderHeight()-len(footer)-1-m.bottomMargin(), 0).limit
}

// Reserve space for the longer menu so Tab keeps the home card in place.
// At artwork widths the fixed home choices each occupy one row.
func (m model) menuSlack(width int) int {
	p := m.page()
	lines := strings.Count(ansi.Hardwrap(p.body, width, false), "\n") + 1
	rows := lines + len(p.choices)
	if m.loadingHome() {
		// Reserve the weekly card, connection line and standard campus menu.
		rows = 6 + 1 + 8
	}
	return m.contentHeight() - m.folderHeight() - 2 - m.bottomMargin() - len(m.statusBar(width)) - rows - 8
}

// A long reply opens at its question. Manual paging is measured from the
// top so incoming text and the return of the editor cannot move the reader.
func (m model) chatOffset(limit int) int {
	c := &m.chat
	if limit == 0 || c.ask != nil || c.browsing || c.reading {
		return min(c.scroll, limit)
	}
	if c.notice != "" || len(c.history) == 0 || (c.streaming == nil && c.history[len(c.history)-1].kind != messageAssistant && c.history[len(c.history)-1].kind != messageReply) {
		return limit
	}
	for i := len(c.history) - 1; i >= 0; i-- {
		if c.history[i].kind != messageUser {
			continue
		}
		if i == 0 {
			return 0
		}
		// Measure only earlier turns using the same wrapping as the live viewport.
		c.history = c.history[:i]
		c.streaming = nil
		before, _ := m.chatLines()
		return min(limit, len(before)+1)
	}
	return limit
}

func (m model) chatView() tea.View {
	if m.width < 20 || m.contentHeight() < 6 {
		return tea.NewView(ansi.Truncate("Amplía la terminal o pulsa Esc", m.width, ""))
	}
	if m.chat.ask != nil && m.chat.ask.picker {
		return m.pickerView()
	}
	l := fit(m.width, m.height)
	body, footer := m.chatLines()
	bottom := m.bottomMargin()
	w := m.chatWindow(body, footer)
	n, limit, off := w.visible, w.limit, w.offset
	title := "PoliHarness"
	if limit == 0 && m.chat.ask == nil && m.width >= 40 {
		title = m.title(l.width)
	}
	if limit > 0 {
		label := "Historial"
		if m.chat.browsing {
			label = "Informe"
		} else if m.chat.ask != nil {
			label = "Permiso"
		}
		title = w.title(l.width, label, m.chat.lineKeys())
	}
	lines := []string{title}
	lines = append(lines, m.folderRows()...)
	if !m.chat.browsing && !m.chat.manual && m.chat.ask == nil && len(m.chat.history) == 0 && l.artwork && n >= len(body)+8 && m.menuSlack(l.width) >= 0 {
		logo := m.logo
		if logo == "" {
			logo = mark
		}
		lines = padTo(lines, len(lines)+min(n-len(body)-8, m.menuSlack(l.width))/2)
		lines = append(lines, centeredMark(logo, l.width)...)
	}
	lines = append(lines, body[off:min(len(body), off+n)]...)
	lines = padTo(lines, m.contentHeight()-bottom-len(footer))
	// Composer rows already fit the available cells, including both borders.
	composerStart := len(lines)
	composerEnd := composerStart
	if m.chat.ask == nil && !m.chat.browsing && !m.chat.pending {
		composerEnd += len(footer) - 1
	}
	lines = append(lines, footer...)
	if bottom > 0 && len(lines) < m.contentHeight() {
		lines = append(lines, "")
	}
	if p := m.commandPopup(); p != nil {
		m.drawCommands(p, lines, composerStart, l.width)
		w.limit = len(p.items) - p.size
	}
	indent := strings.Repeat(" ", l.margin)
	for i, s := range lines {
		if s != "" {
			if i < composerStart || i >= composerEnd {
				s = ansi.Truncate(s, l.width, "")
			}
			lines[i] = indent + s
		}
	}
	return w.view(lines)
}
