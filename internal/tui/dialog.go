package tui

import (
	tea "charm.land/bubbletea/v2"
	"context"
	"errors"
	a "github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/agent"
	"github.com/Gatumbac/poliharness/internal/interaction"
	"github.com/Gatumbac/poliharness/internal/provider"
	"github.com/Gatumbac/poliharness/internal/review"
	"github.com/Gatumbac/poliharness/internal/tools"
	"github.com/Gatumbac/poliharness/internal/workspace"
	"strings"
	"time"
)

type decision struct {
	links      *linkMenu
	picker     bool
	targets    []reviewTarget
	linkedOnly bool
	warning    string
	query      string
	text       string
	options    []string
	answer     chan int
	approval   bool
}
type chatEvent struct {
	linear   bool
	owner    *dialog
	ask      *decision
	activity string
	failed   bool
	opened   bool
	delta    string
	result   interaction.Result
	done     bool
	err      error
	info     interaction.SessionInfo
}

// One worker owns Open, every turn, and Close. Channel identity separates
// sessions. Only one receive command is outstanding during a turn.
type dialog struct {
	origin       *navigation
	deferred     *chatEvent
	ctx          context.Context
	cancel       context.CancelFunc
	events       chan chatEvent
	questions    chan interaction.Turn
	closed       chan struct{}
	assessment   bool
	instructions string
}

func (d *dialog) wait() tea.Msg {
	if d.deferred != nil {
		e := *d.deferred
		d.deferred = nil
		return e
	}
	select {
	case e := <-d.events:
		// Coalesce adjacent deltas without moving a decision or result ahead of text.
		if e.delta != "" {
			timer := time.NewTimer(50 * time.Millisecond)
			defer timer.Stop()
			var b strings.Builder
			b.WriteString(e.delta)
			for b.Len() < 512<<10 {
				select {
				case next := <-d.events:
					if next.delta == "" {
						d.deferred = &next
						e.delta = b.String()
						return e
					}
					b.WriteString(next.delta)
				case <-timer.C:
					e.delta = b.String()
					return e
				case <-d.ctx.Done():
					return e
				}
			}
			e.delta = b.String()
		}
		return e
	case <-d.ctx.Done():
		<-d.closed
		return chatEvent{owner: d, done: true, err: context.Canceled}
	}
}
func (d *dialog) emit(e chatEvent) {
	e.owner = d
	select {
	case d.events <- e:
	case <-d.ctx.Done():
	}
}
func (d *dialog) ask(ctx context.Context, text string, opts []string, approval bool) (int, error) {
	p := &decision{text: text, options: opts, answer: make(chan int, 1), approval: approval}
	d.emit(chatEvent{ask: p})
	select {
	case <-ctx.Done():
		return 0, ctx.Err()
	case i := <-p.answer:
		if i <= 0 {
			return 0, interaction.ErrDismissed
		}
		return i, nil
	}
}
func (d *dialog) Choose(ctx context.Context, s interaction.Selection) (int, error) {
	options := []string{"Cancelar"}
	for _, o := range s.Options {
		options = append(options, safeLabel(o.Name)+"    "+safeLabel(o.ID))
	}
	title := "Elige el vínculo que limita la lectura"
	if s.Kind == interaction.SelectTask {
		title = "Elige una actividad"
	}
	if s.Notice != "" {
		title += "\n" + s.Notice
	}
	i, e := d.ask(ctx, title, options, false)
	return i - 1, e
}
func (d *dialog) Instructions(context.Context) (string, error) { return d.instructions, nil }

// Missing credentials go through the existing isolated connections editor.
func (d *dialog) TemporaryKey(context.Context, provider.Info) (string, error) {
	return "", review.ErrModel
}

func scopeText(s interaction.Approval) string {
	t := s.Target
	text := "Consulta general"
	if s.Mode == review.Local {
		text = "Consulta local"
	}
	if s.Mode == review.Academic {
		text = "Cuenta: " + safeLabel(s.Source) + "\nMateria: " + safeLabel(s.Course) + "\nActividad: " + safeLabel(s.Assignment)
	}
	if s.Files {
		text += "\nCarpeta: " + safeLabel(s.Project) + "\nAlcance de lectura:"
		for _, p := range s.Paths {
			if p == "." {
				p = "Toda la carpeta permitida (.)"
			}
			text += "\n  " + safeLabel(p)
		}
	} else {
		text += "\nArchivos: Sin acceso"
	}
	return text + "\nProveedor: " + safeLabel(t.Provider) + "\nModelo: " + safeLabel(t.Model) + "\nDestino: " + safeLabel(t.Endpoint)
}
func (d *dialog) Authorize(ctx context.Context, s interaction.Approval) (interaction.Decision, error) {
	title := "Autorizar conversación"
	if d.assessment {
		title = "Autorizar evaluación"
	}
	text := title + "\n\n" + scopeText(s) + "\n\nPoli enviará tus preguntas y la conversación al proveedor."
	if s.Mode == review.Academic {
		text += " Podrá incluir la actividad, sus fechas, instrucciones y la rúbrica."
	}
	if s.Files {
		if s.Mode == review.Academic {
			text += " Si eliges incluir la carpeta, Poli podrá leer y enviar fragmentos de archivos nuevos o modificados dentro del alcance indicado."
		} else {
			text += " Poli podrá leer y enviar fragmentos de archivos nuevos o modificados dentro del alcance indicado."
		}
	}
	text += " Pueden incluir datos personales. El proveedor puede cobrar por el uso."
	opts := []string{"Cancelar", "Autorizar esta sesión"}
	if s.Mode == review.Academic {
		opts = []string{"Cancelar", "Solo actividad"}
		if s.Files {
			opts = append(opts, "Actividad y carpeta")
			if d.assessment {
				text += "\nPara evaluar tu trabajo, elige Actividad y carpeta. Solo actividad permite consultar la consigna."
			}
		}
		text += " Comparte solo contenido que tengas permiso de enviar."
	}
	i, e := d.ask(ctx, text, opts, true)
	if i == 1 && s.Mode == review.Local || i == 2 && s.Mode == review.Academic && s.Files {
		return interaction.WithFiles, e
	}
	if i == 1 {
		return interaction.WithoutFiles, e
	}
	return interaction.Cancel, e
}
func (d *dialog) run(co *interaction.Coordinator, q interaction.Request) {
	defer close(d.closed)
	note := func(s string) { d.emit(chatEvent{activity: s}) }
	h := interaction.Hooks{
		Retry:  func() { note("Reintentando la consulta…") },
		OnText: func(s string) { d.emit(chatEvent{delta: s}) },
		Activity: func(v tools.Activity) {
			s := map[string]string{"get_assignment": "Actividad consultada", "read_file": "Archivo leído: " + safeLabel(v.Path), "search_files": "Búsqueda realizada", "list_files": "Archivos enumerados"}[v.Operation]
			if v.Failed {
				s = "No se pudo completar la consulta."
			} else if v.Partial {
				s += " (resultado parcial)"
			}
			d.emit(chatEvent{activity: s, failed: v.Failed})
		}}
	session, e := co.Open(d.ctx, q, d, h)
	if e != nil {
		d.emit(chatEvent{done: true, err: e})
		return
	}
	defer session.Close()
	d.emit(chatEvent{opened: true, info: session.Info()})
	for {
		select {
		case <-d.ctx.Done():
			return
		case turn := <-d.questions:
			r, err := session.Run(d.ctx, turn)
			d.emit(chatEvent{done: true, result: r, err: err, info: session.Info()})
			if err != nil && !errors.Is(err, interaction.ErrFilesRequired) {
				return
			}
		}
	}
}

func (m *model) submitChat(line string, turn interaction.Turn) tea.Cmd {
	c := &m.chat
	if c.pending || strings.TrimSpace(line) == "" {
		return nil
	}
	if c.live == nil {
		q := c.request()

		parent := m.ctx
		if q.Review.Mode == review.Academic {
			parent = m.academicContext()
		}
		ctx, cancel := context.WithCancel(parent)
		d := &dialog{ctx: ctx, cancel: cancel, events: make(chan chatEvent), questions: make(chan interaction.Turn, 1), closed: make(chan struct{}), assessment: turn.Kind == interaction.Assessment, instructions: c.instructions}
		c.live = d
		co := m.chatCoordinator
		if co == nil {
			service := m.snap.Service
			ws := m.data.Workspace
			var access *interaction.AcademicAccess
			if q.Review.Mode == review.Academic && m.campusPanel() {
				captured := m.access
				access = &captured
			} else if m.campusPanel() {
				service = nil
				ws = m.data.LocalWorkspace
			} else if q.Review.Mode == review.Local && m.data.LocalWorkspace != nil {
				ws = m.data.LocalWorkspace
			}
			co = interaction.New(interaction.Dependencies{Access: access, Workspace: ws, Academic: func() *a.Service { return service }, Provider: m.service.ConversationProvider})
		}
		m.workers.Go(func() { d.run(co, q) })
	}
	c.assessing = turn.Kind == interaction.Assessment
	c.reassessing = c.assessing && c.report != nil
	c.reading = false
	c.pending = true
	c.streaming = nil
	c.scroll = 0
	c.notice = "Consultando…"
	if turn.Kind == interaction.Assessment && c.request().Review.Mode == review.Academic {
		// A fresh assessment replaces the academic evidence and transcript.
		c.history = nil
		c.markdown = nil
		c.bytes = 0
		c.trimmed = false
	}
	c.record(messageUser, line)
	if turn.Kind == interaction.Assessment {
		c.report = nil
		c.notice = "Revisando el trabajo…"
	}
	c.live.questions <- turn
	return m.withSpinner(c.live.wait)
}
func (m *model) chatResult(e chatEvent) tea.Cmd {
	c := &m.chat
	if c.live != e.owner || !c.pending {
		return nil
	}
	if c.scope.Review.Mode == review.Academic && !m.checkCampus() {
		return nil
	}
	if c.live.ctx.Err() != nil && !e.done {
		return c.live.wait
	}
	if e.opened {
		c.info = e.info
		return c.live.wait
	}
	if e.done {
		if errors.Is(e.err, a.ErrExpired) && m.lifetime != nil {
			m.disconnectCampus(true)
			return nil
		}
		c.pending = false
		c.streaming = nil
		if c.markdown != nil {
			c.markdown.partial = message{}
			c.markdown.preview = ""
		}
		c.ask = nil
		c.notice = ""
		if !c.reading || e.err != nil || c.live.ctx.Err() != nil || e.result.Report != nil {
			c.scroll = 0
			c.reading = false
		}
		m.syncSpinner()
		if e.err != nil || c.live.ctx.Err() != nil {
			if c.live.ctx.Err() != nil {
				e.err = context.Canceled
			}
			msg := chatError(e.err)
			if errors.Is(e.err, interaction.ErrFilesRequired) {
				c.info = e.info
				c.noticeKind = messageError
				c.notice = msg
				return nil
			}
			if errors.Is(e.err, context.Canceled) || errors.Is(e.err, interaction.ErrDismissed) {
				m.restoreCanceled()
			} else {
				m.endChat()
				m.restoreDraft()
			}
			if !errors.Is(e.err, context.Canceled) {
				m.chat.noticeKind = messageError
			}
			m.chat.notice = msg
			return nil
		}
		c.info = e.info
		c.live.origin = nil
		if r := e.result.Report; r != nil {
			c.report = r
			if e.linear {
				c.record(messageAssistant, c.renderReport(0))
				c.notice = "/report  Ver criterios"
			} else {
				c.record(messageAssistant, c.reviewSummary())
				c.notice = "/report  Ver informe    /review  Volver a evaluar"
			}
		} else {
			c.record(messageReply, e.result.Reply)
		}
		return nil
	}
	if e.ask != nil {
		c.ask = e.ask
		c.index = 0
		c.scroll = 0
		m.syncSpinner()
		return nil
	}
	if e.delta != "" {
		c.notice = ""
		if c.streaming == nil {
			c.streaming = new(strings.Builder)
		}
		c.streaming.WriteString(cleanStream(e.delta))
		m.syncSpinner()
		return c.live.wait
	}
	kind := messageActivity
	if c.assessing && !e.failed && e.activity != "Reintentando la consulta…" {
		kind = messageReviewStep
		if c.streaming == nil {
			c.notice = "Preparando la evaluación…"
		}
	}
	if e.failed {
		kind = messageError
	}
	c.record(kind, e.activity)
	return c.live.wait
}

func cleanStream(s string) string {
	parts := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	for i, p := range parts {
		parts[i] = safeLabel(p)
	}
	return strings.Join(parts, "\n")
}
func chatError(err error) string {
	switch {
	case errors.Is(err, workspace.ErrConflict):
		return "Elige solo la actividad o crea el vínculo correcto con poli link."
	case errors.Is(err, a.ErrForbidden):
		return "No tienes acceso a esta actividad."
	case errors.Is(err, review.ErrAssessment):
		return "No pude validar el informe. Vuelve a intentarlo con /review."
	case errors.Is(err, interaction.ErrFilesRequired):
		return "Puedes seguir preguntando aquí. Para una evaluación formal, inicia una nueva conversación (/new) y autoriza la carpeta."
	case errors.Is(err, interaction.ErrDismissed), errors.Is(err, context.Canceled):
		return "Consulta cancelada. Los datos ya enviados no se pueden retirar."
	case errors.Is(err, agent.AccessRejected), errors.Is(err, review.ErrModel):
		return "Revisa tu clave y el modelo en /connections."
	case errors.Is(err, agent.RateLimited):
		return "Alcanzaste el límite de solicitudes. Revisa tu cuota."
	case errors.Is(err, agent.TimedOut), errors.Is(err, context.DeadlineExceeded):
		return "Se agotó el tiempo de espera. Inténtalo de nuevo."
	case errors.Is(err, agent.ErrHistoryLimit):
		return "La conversación alcanzó su límite. Usa /new para comenzar otra."
	case errors.Is(err, agent.ErrMaxTurns):
		return "Se alcanzó el límite de pasos. Formula una pregunta más específica."
	case errors.Is(err, agent.Unavailable):
		return "El proveedor no está disponible. Inténtalo más tarde."
	}
	return "No pudimos completar la consulta. Revisa el contexto y los permisos."
}
func (m *model) endChat() {
	if d := m.chat.live; d != nil {
		d.cancel()
		<-d.closed
	}

	m.chat = conversation{}
	m.syncSpinner()
}
func (c *conversation) record(kind messageKind, s string) {
	s = strings.Join(cleanLines(s), "\n")
	if len(s) > 512<<10 {
		s = "El mensaje supera el límite de visualización."
		c.trimmed = true
	}
	if c.markdown == nil {
		c.markdown = &replyCache{}
	}
	c.history = append(c.history, message{kind, s})
	c.bytes += len(s)
	for len(c.history) > 100 || c.bytes > 512<<10 {
		c.bytes -= len(c.history[0].content)
		c.history[0] = message{}
		c.history = c.history[1:]
		c.trimmed = true
	}
}

// Recover navigation only. The canceled dialog and its authorization are gone.
func (m *model) restoreCanceled() {
	c := &m.chat
	origin := c.live.origin
	scope, title := c.scope, c.title
	m.saveDraft()
	m.endChat()
	m.chat.scope, m.chat.title = scope, title
	m.restoreDraft()
	if origin == nil {
		return
	}
	m.navigation = *origin
	m.chat.menu = true
	for _, task := range m.snap.Tasks {
		if task.ID == scope.Review.Assignment && task.CourseID == scope.Review.Course && m.detail.ID == task.ID && m.detail.CourseID == task.CourseID {
			return
		}
	}
	m.visit(previous)
	m.focus, m.scroll = 0, 0
	m.notice = "La actividad ya no está disponible."
}
