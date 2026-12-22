package tui

import (
	tea "charm.land/bubbletea/v2"
	"context"
	a "github.com/Gatumbac/poliharness/internal/academic"
	at "github.com/Gatumbac/poliharness/internal/academictest"
	"github.com/Gatumbac/poliharness/internal/agent"
	"github.com/Gatumbac/poliharness/internal/credentials"
	"github.com/Gatumbac/poliharness/internal/demo"
	"github.com/Gatumbac/poliharness/internal/interaction"
	"github.com/Gatumbac/poliharness/internal/workspace"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

func panelData() interaction.Coursework {
	return interaction.Coursework{Identity: a.DemoIdentity(), Now: func() time.Time { return time.Date(2026, 12, 18, 15, 0, 0, 0, time.UTC) }, Source: func(n time.Time) a.Source { return demo.NewCoursework(n) }}
}
func TestPanel(t *testing.T) {
	m := model{ctx: t.Context(), workers: new(sync.WaitGroup), width: 80, height: 24, version: "dev"}
	m.data = panelData()
	m.screen = local
	m.saved = "demo"
	m.completed = true
	m.acceptPanel(m.ensurePanel()().(panelResult))
	gold := func(name string) {
		t.Helper()
		path := "testdata/golden/panel-" + name + ".txt"
		got := m.View().Content + "\n"
		if os.Getenv("UPDATE_POLI_GOLDEN") == "1" {
			if e := os.WriteFile(path, []byte(got), 0644); e != nil {
				t.Fatal(e)
			}
		}
		want, e := os.ReadFile(path)
		if e != nil || string(want) != got {
			t.Fatal(name, got)
		}
		for _, size := range [][2]int{{120, 40}, {80, 24}, {80, 16}, {60, 20}, {40, 16}, {32, 12}, {20, 6}} {
			v := m
			v.width, v.height = size[0], size[1]
			lines := strings.Split(v.View().Content, "\n")
			if len(lines) > v.height {
				t.Fatal(size)
			}
			for _, line := range lines {
				if ansi.StringWidth(line) > v.width {
					t.Fatal(line)
				}
			}
		}
	}
	gold("home")
	m.width = 120
	m.height = 40
	gold("wide")
	m.width = 80
	m.height = 24
	m.syncAction(nextTask)
	gold("detail")
	m.syncAction(rubricView)
	gold("rubric")
	m.syncAction(previous)
	m.syncAction(previous)
	m.syncAction(weekView)
	gold("week")
	m.height = 12
	m.focus = 4
	if got := m.View().Content; !strings.Contains(got, "Vencidas recientemente (2)") || !strings.Contains(got, "› Borrador") {
		t.Fatal(got)
	}
	m.height = 24
	m.focus = 0
	m.syncAction(previous)
	m.syncAction(coursesView)
	gold("courses")
	m.focus = 1
	m.syncAction(courseView)
	gold("course")
	m.syncAction(previous)
	m.syncAction(previous)
	m.syncAction(tasksView)
	gold("tasks")
	m.syncAction(filtersView)
	gold("filters")
	m.focus = 3
	m.syncAction(pickCourse)
	m.syncAction(filtersView)
	m.focus = 5
	m.syncAction(pickCategory)
	if len(m.rows()) != 0 {
		t.Fatal(m.rows())
	}
	gold("empty")
	m.syncAction(filtersView)
	gold("filtered")
	m.syncAction(resetFilters)
	if m.course != "" || m.category != 0 || m.screen != tasksView {
		t.Fatal("filters not reset")
	}
	m.syncAction(previous)
	m.snap.Links = []*a.Assignment{&m.snap.Tasks[0], nil}
	m.snap.Folder = "sample"
	m.syncAction(linksView)
	gold("links")
	m.syncAction(selectLink)
	gold("linked")
	m.snap.Tasks = nil
	gold("error")
	m.saved = ""
	gold("offline")
	m.account.Active.ID = "sample"
	m.account.Active.DisplayName = "Sample"
	m.account.Model = "alpha"
	m.account.Present = true
	gold("ai")
	m.syncAction(preview)
	gold("preview")
	m.syncAction(leavePreview)
	if m.active() {
		t.Fatal("preview persisted")
	}
	if strings.ContainsAny(safeLabel("a\x1b\r\n"), "\x1b\r\n") {
		t.Fatal("controls")
	}
}
func BenchmarkPanel(b *testing.B) {
	m := model{width: 80, height: 24}
	m.screen = local
	m.saved = "demo"
	m.data = panelData()
	m.snap = m.data.Load(b.Context(), true)
	b.ResetTimer()
	for b.Loop() {
		_ = m.View()
	}
}

func TestCanceledAndStalePanel(t *testing.T) {
	m := model{ctx: t.Context(), workers: new(sync.WaitGroup)}
	m.screen = local
	m.saved = "demo"
	m.data = panelData()
	old := m.ensurePanel()
	m.discard()
	m.loading = false
	current := m.ensurePanel()
	m.acceptPanel(old().(panelResult))
	if !m.loading || m.loaded {
		t.Fatal("accepted stale snapshot")
	}
	m.acceptPanel(current().(panelResult))
	calls := 0
	now := m.snap.Now.AddDate(0, 0, 3)
	m.data.Now = func() time.Time { calls++; return now }
	m.acceptPanel(m.rollover(false)().(panelResult))
	if calls != 1 || !m.snap.Now.Equal(now) {
		t.Fatal(calls, m.snap.Now)
	}
	m.syncAction(tasksView)
	m.syncAction(filtersView)
	m.focus = 2
	m.syncAction(pickCourse)
	m.focus = 1
	m.syncAction(detailView)
	if m.detail.CourseID != "programming" || m.detail.ID != "draft" {
		t.Fatal(m.detail.ID)
	}
	m.syncAction(previous)
	if m.focus != 1 || m.course != "programming" {
		t.Fatal("lost filter")
	}
}

func TestCampusLatePanel(t *testing.T) {
	m := model{ctx: t.Context(), workers: new(sync.WaitGroup)}
	m.screen = local
	d := panelData()
	d.Identity = a.Identity{Source: a.ESPOL, Account: "41"}
	d.Origin = a.ESPOLOrigin
	attachCampus(t, &m, d)
	late := m.ensurePanel()().(panelResult)
	old := m.lifetime
	d.Identity.Account = "42"
	client := attachCampus(t, &m, d)
	fresh := m.ensurePanel()().(panelResult)
	m.acceptPanel(late)
	if m.loaded || old.Err() == nil {
		t.Fatal("stale panel")
	}
	m.acceptPanel(fresh)
	if !m.loaded || !strings.Contains(m.panelPage().body, "Aula Virtual Espol") {
		t.Fatal("missing panel")
	}
	client.expired = true
	r := m.fetch(nil)().(panelResult)
	m.acceptPanel(r)
	if m.snap.Service != nil || m.data.Source != nil || m.active() || m.campusStatus.State != interaction.Expired {
		t.Fatal("expired data retained")
	}
}

func TestSummaryCardWordWrapAndCampusHeader(t *testing.T) {
	now := time.Date(2026, 12, 21, 17, 27, 0, 0, time.UTC)
	due := time.Date(2026, 12, 23, 7, 0, 0, 0, time.UTC)
	task := a.Assignment{
		ID:       "1",
		CourseID: "c1",
		Title:    "Vídeo: Paxos vs Raft: Have we reached consensus on distributed consensus?",
		Due:      &due,
	}
	m := model{
		width:  80,
		height: 30,
	}
	m.campusStatus = interaction.AcademicStatus{State: interaction.Connected, Stored: true}
	m.data = interaction.Coursework{
		Identity: a.Identity{Source: a.ESPOL, Account: "42"},
		Origin:   a.ESPOLOrigin,
	}
	m.snap = interaction.Snapshot{
		Overview: a.Overview{
			Now:     now,
			Courses: []a.Course{{ID: "c1", Name: "SISTEMAS DISTRIBUIDOS Y COMPUTACIÓN EN LA NUBE - II PAO 2026"}},
			Tasks:   []a.Assignment{task},
			Pending: 1,
			Next:    &task,
		},
	}
	card := m.summaryCard()
	if strings.Contains(card, "on d │") || strings.Contains(card, "│ istributed") {
		t.Fatalf("summaryCard split word across lines:\n%s", card)
	}
	if !strings.Contains(card, "distributed") {
		t.Fatalf("summaryCard lost word:\n%s", card)
	}
	m.loaded = true
	m.data.Source = func(time.Time) a.Source { return demo.NewCoursework(now) }
	text := m.chatText()
	if strings.Contains(text, "Aula Virtual Espol.\n") {
		t.Fatalf("duplicate campus label in chatText:\n%s", text)
	}
}

type campusAccess struct {
	a.Source
	restricted bool
}

func (c *campusAccess) ListAssignments(ctx context.Context, id string) ([]a.Assignment, error) {
	if c.restricted && id == "research" {
		return nil, a.ErrForbidden
	}
	return c.Source.ListAssignments(ctx, id)
}

type campusLinks struct {
	workspace.LinkStore
	root string
}

func (l campusLinks) Load(context.Context) ([]workspace.Link, error) {
	return []workspace.Link{{Key: workspace.Key{Workspace: l.root, Source: a.ESPOL, Account: "42", Course: "research", Assignment: "proposal-01"}}}, nil
}
func TestPartialPanelRecovery(t *testing.T) {
	m := model{ctx: t.Context(), workers: new(sync.WaitGroup), width: 100, height: 35}
	m.screen = local
	m.completed = true
	d := panelData()
	d.Identity = a.Identity{Source: a.ESPOL, Account: "42"}
	d.Origin = a.ESPOLOrigin
	src := &campusAccess{Source: d.Source(d.Now())}
	d.Source = func(time.Time) a.Source { return src }
	root := t.TempDir()
	d.Workspace = func() (*workspace.Service, error) { return workspace.New(campusLinks{root: root}, root, a.ESPOL, "42") }
	attachCampus(t, &m, d)
	defer m.disconnectCampus(false)
	refreshPanel := func() { m.acceptPanel(m.fetch(nil)().(panelResult)) }
	refreshPanel()
	if m.linked == nil {
		t.Fatal("missing link")
	}
	src.restricted = true
	refreshPanel()
	if m.linked != nil || len(m.snap.Links) != 1 || m.snap.Coverage.Loaded != 2 {
		t.Fatal("unavailable link reused")
	}
	for _, body := range []string{m.linear(), m.View().Content} {
		if !strings.Contains(body, "2 de 3") || strings.Contains(body, "Pendientes en total") {
			t.Fatal(body)
		}
	}
	m.screen = coursesView
	row := m.panelPage().choices[0].label
	if !strings.Contains(row, "Acceso restringido") || strings.Contains(row, "Pendientes: 0") {
		t.Fatal(row)
	}
	m.screen = local
	m.contextMenu()
	if !strings.Contains(m.chat.ask.text, "2 de 3") || len(m.chat.ask.options) != 3+len(m.snap.Tasks) || m.chat.index != 0 {
		t.Fatal("expected only loaded tasks and cancellation selected")
	}
	m.endChat()
	src.restricted = false
	refreshPanel()
	if m.linked == nil || m.snap.Coverage.Partial() || strings.Contains(m.linear(), "2 de 3") {
		t.Fatal("stale coverage")
	}
}

func TestIndependentPanel(t *testing.T) {
	m := model{ctx: t.Context(), workers: new(sync.WaitGroup), width: 100, height: 35}
	m.completed = true
	m.factory = func() (*agent.Agent, error) { panic("unexpected agent construction") }
	m.screen = local
	d := panelData()
	d.Identity = a.Identity{Source: a.ESPOL, Account: "private-account"}
	d.Origin = a.ESPOLOrigin
	clocks, sources := 0, 0
	clock := d.Now
	d.Now = func() time.Time { clocks++; return clock() }
	d.Source = func(now time.Time) a.Source { sources++; return at.New(now) }
	attachCampus(t, &m, d)
	defer m.disconnectCampus(false)
	m.acceptPanel(m.fetch(nil)().(panelResult))
	if len(m.snap.Tasks) != 6 {
		t.Fatal("missing coursework")
	}
	service := m.snap.Service
	m.screen = tasksView
	for _, body := range []string{m.linear(), m.View().Content} {
		if !strings.Contains(body, "Informe") || strings.Contains(body, d.Identity.Account) {
			t.Fatal("unexpected activity output")
		}
	}
	m.acceptPanel(m.fetch(&m.snap.Tasks[0])().(panelResult))
	if clocks != 1 || sources != 1 || m.snap.Service != service || m.detail.ID != "report" {
		t.Fatal("detail did not reuse snapshot")
	}
	m.acceptPanel(m.fetch(nil)().(panelResult))
	if clocks != 2 || sources != 1 || m.snap.Service == service {
		t.Fatal("refresh did not replace snapshot")
	}
}

type panelClient struct {
	a.Source
	expired, blocked bool
}

func (c *panelClient) Close() {}
func (c *panelClient) ListCourses(ctx context.Context) ([]a.Course, error) {
	if c.blocked {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	if c.expired {
		return nil, a.ErrExpired
	}
	return c.Source.ListCourses(ctx)
}
func (c *panelClient) GetDetail(ctx context.Context, x, y string) (a.Detail, error) {
	task, e := c.GetAssignment(ctx, x, y)
	return a.Detail{Assignment: task}, e
}
func (c *panelClient) GetRubric(context.Context, string, string) (a.Rubric, error) {
	return a.Rubric{}, a.ErrUnavailable
}
func attachCampus(t *testing.T, m *model, d interaction.Coursework) *panelClient {
	if m.session != nil {
		m.session.Close()
	}
	c := &panelClient{Source: d.Source(time.Time{})}
	m.session = interaction.NewAcademicSession(new(credentials.AcademicMemoryStore), func(context.Context, string) (interaction.AcademicClient, a.Identity, error) {
		return c, d.Identity, nil
	})
	t.Cleanup(m.session.Close)
	g, e := m.session.BeginLogin(m.ctx, []byte("test"))
	if e != nil || m.session.CommitLogin(m.ctx, g, false) != nil {
		t.Fatal("login", e)
	}
	m.useCoursework(d)
	return c
}

type countedCampus struct {
	a.Source
	calls   int
	failure error
}

func (s *countedCampus) ListCourses(ctx context.Context) ([]a.Course, error) {
	s.calls++
	if s.failure != nil {
		return nil, s.failure
	}
	return s.Source.ListCourses(ctx)
}

func TestCampusFreshness(t *testing.T) {
	m := model{ctx: t.Context(), workers: new(sync.WaitGroup)}
	m.screen = local
	m.useCoursework(panelData())
	d := panelData()
	now := d.Now()
	src := &countedCampus{Source: d.Source(now)}
	d.Now = func() time.Time { return now }
	d.Source = func(time.Time) a.Source { return src }
	d.Identity = a.Identity{Source: a.ESPOL, Account: "42"}
	d.Origin = a.ESPOLOrigin
	attachCampus(t, &m, d)
	m.acceptPanel(m.ensurePanel()().(panelResult))
	at := m.snap.FetchedAt
	if at.IsZero() || m.snap.Next == nil || m.ensurePanel() != nil {
		t.Fatal("initial load")
	}
	next := m.snap.Next
	now = next.Due.Add(time.Minute)
	m.rollover(false)
	if m.snap.Next == next || m.snap.FetchedAt != at || src.calls != 1 {
		t.Fatal("deadline projection")
	}
	now = now.Add(24 * time.Hour)
	m.rollover(false)
	if !m.snap.Now.Equal(now) || src.calls != 1 {
		t.Fatal("local rollover")
	}
	m.linked = next
	if m.chat.request().Review.Mode != "general" {
		t.Fatal("implicit academic context")
	}
	m.syncAction(preview)
	m.syncAction(leavePreview)
	if m.snap.FetchedAt != at || !m.active() || src.calls != 1 {
		t.Fatal("preview")
	}
	src.failure = a.ErrUnavailable
	m.syncAction(refresh)
	if m.snap.FetchedAt != at || m.stale == "" || m.snap.Tasks == nil {
		t.Fatal("lost last good snapshot")
	}
	src.failure = nil
	m.syncAction(refresh)
	if m.stale != "" || !m.snap.FetchedAt.Equal(now) || src.calls != 3 {
		t.Fatal("retry")
	}
	old := m.snap.Service
	late := m.fetch(nil)()
	m.cancelPanel()
	m.acceptPanel(late.(panelResult))
	if m.snap.Service != old || m.stale == "" {
		t.Fatal("late refresh")
	}
	src.failure = a.ErrForbidden
	m.syncAction(refresh)
	if m.snap.Tasks != nil || m.linked != nil || m.stale != "" {
		t.Fatal("restricted snapshot retained")
	}
}

func TestCampusCachedRevision(t *testing.T) {
	for _, previewing := range []bool{false, true} {
		m := model{ctx: t.Context(), workers: new(sync.WaitGroup)}
		m.screen = local
		d := panelData()
		m.useCoursework(d)
		d.Identity = a.Identity{Source: a.ESPOL, Account: "41"}
		d.Origin = a.ESPOLOrigin
		store := new(credentials.AcademicMemoryStore)
		m.session = interaction.NewAcademicSession(store, func(context.Context, string) (interaction.AcademicClient, a.Identity, error) {
			return &panelClient{Source: d.Source(d.Now())}, d.Identity, nil
		})
		t.Cleanup(m.session.Close)
		g, err := m.session.BeginLogin(m.ctx, []byte("fixture"))
		if err != nil || m.session.CommitLogin(m.ctx, g, true) != nil {
			t.Fatal("login")
		}
		m.useCoursework(d)
		m.acceptPanel(m.ensurePanel()().(panelResult))
		if m.snap.Next == nil {
			t.Fatal("empty fixture")
		}
		if previewing {
			m.syncAction(preview)
		}
		m.chat.draft = "private"
		old, _ := store.Load(m.ctx)
		if err := store.Delete(m.ctx, old.Revision); err != nil {
			t.Fatal(err)
		}
		if previewing {
			m.leaveDemo()
		} else {
			updated, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
			m = updated.(model)
		}
		if m.snap.Service != nil || m.suspended != nil || m.lifetime != nil || m.chat.draft != "" {
			t.Fatal("stale academic state")
		}
	}
}

func TestAcademicNavigationAndUnicode(t *testing.T) {
	m := model{ctx: t.Context(), workers: new(sync.WaitGroup), width: 60, height: 18, version: "dev"}
	m.data = panelData()
	m.screen = local
	m.saved = "demo"
	m.completed = true
	m.acceptPanel(m.ensurePanel()().(panelResult))
	m.syncAction(tasksView)
	m.focus = 2
	want := m.rows()[2]
	m.syncAction(detailView)
	if m.detail.ID != want.ID || m.detail.CourseID != want.CourseID {
		t.Fatal("wrong assignment")
	}
	m.syncAction(previous)
	if m.focus != 2 || m.screen != tasksView {
		t.Fatal("lost focus")
	}
	want.Title = strings.Repeat("Árbol 界 ", 40)
	for _, width := range []int{32, 40, 59, 60, 100} {
		m.width = width
		label := m.taskLabel(want)
		if width >= 60 && !strings.Contains(strings.Split(label, "\n")[0], date(want.Due, m.snap.Now)) {
			t.Fatal(label)
		}
		if !strings.Contains(label, "…") || !strings.Contains(label, date(want.Due, m.snap.Now)) || !strings.Contains(label, m.status(want)) {
			t.Fatal(label)
		}
	}
}

func TestRubricReadingKeys(t *testing.T) {
	m := model{ctx: t.Context(), workers: new(sync.WaitGroup), width: 80, height: 16}
	m.data = panelData()
	m.screen = local
	m.saved = "demo"
	m.completed = true
	m.acceptPanel(m.ensurePanel()().(panelResult))
	m.syncAction(nextTask)
	instructions := strings.Repeat("Line\n", 100)
	m.detail.Instructions = &instructions
	focus := m.focus
	next, cmd := m.Update(tea.MouseWheelMsg{Button: tea.MouseWheelDown})
	shifted := next.(model)
	if cmd != nil || shifted.scroll != 3 || shifted.focus != focus || shifted.screen != detailView {
		t.Fatal("wheel changed action")
	}
	m.syncAction(rubricView)
	m.detail.Rubric.Criteria[0].Description = "4. Léxico"
	m.detail.Rubric.Criteria[0].LongDescription = strings.Repeat("contenido ", 500)
	press := func(code rune) {
		t.Helper()
		next, cmd := m.Update(tea.KeyPressMsg{Code: code})
		if cmd != nil {
			t.Fatal("unexpected command")
		}
		m = next.(model)
	}
	got := m.View().Content
	if !strings.Contains(got, "4. Léxico") || strings.Contains(got, "1. 4.") || strings.Contains(got, "› Volver") || criterionTitle(0, "Texto") != "1. Texto" {
		t.Fatal(got)
	}
	press(tea.KeyDown)
	if m.scroll != 1 {
		t.Fatal(m.scroll)
	}
	press(tea.KeyUp)
	press(tea.KeyPgDown)
	if m.scroll != m.pageSize()-1 {
		t.Fatal(m.scroll)
	}
	press(tea.KeyPgUp)
	if m.scroll != 0 {
		t.Fatal(m.scroll)
	}
	press(tea.KeyEnd)
	if !strings.Contains(m.View().Content, "100%") {
		t.Fatal(m.View().Content)
	}
	press(tea.KeyHome)
	press(tea.KeyEnter)
	if m.scroll != 0 || m.screen != rubricView {
		t.Fatal("unexpected navigation")
	}
	press(tea.KeyEsc)
	if m.screen != detailView {
		t.Fatal("lost activity")
	}
}

func TestAcademicListBoundaries(t *testing.T) {
	m := model{ctx: t.Context(), workers: new(sync.WaitGroup), width: 100, height: 14}
	m.data = panelData()
	m.screen = local
	m.saved = "demo"
	m.completed = true
	m.acceptPanel(m.ensurePanel()().(panelResult))
	m.syncAction(weekView)
	old := m.snap.Week.Overdue[0]
	date := m.snap.Week.Start.AddDate(-3, 0, 0)
	old.Due = &date
	old.ID = "old"
	m.snap.Week.Overdue = append(m.snap.Week.Overdue, old)
	rows := m.rows()
	if rows[len(rows)-1].ID != "old" || !a.Today.Matches(rows[0], m.snap.Now) {
		t.Fatal("week order")
	}
	m.syncAction(previous)
	m.syncAction(tasksView)
	name := "MATERIA DE EJEMPLO – II PAO 2026"
	for i := range m.snap.Courses {
		m.snap.Courses[i].Name = name
	}
	m.focus = 5
	got := m.View().Content
	if !strings.Contains(got, name) || strings.Contains(got, "·") {
		t.Fatal(got)
	}
	lines := visibleOptions([]string{"one", "metadata", "two", "metadata", "three", "metadata"}, []int{0, 2, 4}, nil, nil, 2, 1, 6, 5)
	if len(lines) != 4 || lines[0] != "two" {
		t.Fatal(lines)
	}
	m.course = "missing"
	m.focus = 0
	next, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd != nil || next.(model).screen != tasksView || strings.Contains(m.View().Content, "Enter") {
		t.Fatal("empty selection")
	}
}

func TestRatingHierarchy(t *testing.T) {
	points := 0.5
	r := a.Rating{Description: "En desarrollo", Points: &points, LongDescription: strings.Repeat("Una explicación extensa. ", 6)}
	for _, colors := range []palette{light, dark} {
		m := model{width: 40, height: 16, theme: theme{known: true, profile: colorprofile.TrueColor, colors: colors}}
		got := m.ratingBlock(r)
		if !strings.Contains(got, m.theme.tint(colors.cyan, m.theme.emphasis("  En desarrollo"))) {
			t.Fatal(got)
		}
		lines := strings.Split(ansi.Strip(got), "\n")
		if len(lines) < 3 || !strings.HasSuffix(lines[0], "0.5 puntos") {
			t.Fatal(lines)
		}
		for _, line := range lines[1:] {
			if !strings.HasPrefix(line, "    ") || ansi.StringWidth(line) > 36 {
				t.Fatal(lines)
			}
		}
		m.theme.noColor = true
		if got := m.ratingBlock(r); !strings.Contains(got, "Nivel: En desarrollo") || got != ansi.Strip(got) {
			t.Fatal(got)
		}
	}
}

func TestCourseOrderAndStatusFilter(t *testing.T) {
	m := model{ctx: t.Context(), workers: new(sync.WaitGroup), width: 80, height: 24}
	m.data = panelData()
	m.screen = local
	m.saved = "demo"
	m.completed = true
	m.acceptPanel(m.ensurePanel()().(panelResult))
	m.syncAction(coursesView)
	m.focus = 1
	m.syncAction(courseView)
	if rows := m.rows(); len(rows) != 3 || rows[0].ID != "tests" || rows[2].ID != "inventory-01" {
		t.Fatal("course order")
	}
	m.syncAction(detailView)
	if m.detail.ID != "tests" {
		t.Fatal("wrong first item")
	}
	m.syncAction(previous)
	next, _ := m.Update(tea.KeyPressMsg{Code: 'f', Text: "f"})
	m = next.(model)
	if !m.courseFilters() || strings.Contains(m.View().Content, "Todas las materias") {
		t.Fatal(m.View().Content)
	}
	m.focus = int(a.Overdue)
	m.syncAction(m.page().choices[m.focus].target)
	if rows := m.rows(); len(rows) != 2 || rows[0].ID != "draft" || rows[1].ID != "inventory-01" {
		t.Fatal("overdue order")
	}
	m.syncAction(filtersView)
	m.syncAction(resetFilters)
	if m.course != "programming" || m.category != 0 || len(m.rows()) != 3 {
		t.Fatal("lost course")
	}
	m.syncAction(previous)
	m.syncAction(previous)
	m.syncAction(tasksView)
	rows := m.rows()
	if rows[len(rows)-1].Due != nil {
		t.Fatal("undated activity must come last")
	}
	m.course = "programming"
	if strings.Count(m.View().Content, "Programación") != 1 {
		t.Fatal(m.View().Content)
	}
}

func TestWideRubricReadingWidth(t *testing.T) {
	m := model{width: 160, height: 40}
	lines := strings.Split(m.ratingBlock(a.Rating{Description: "Excelente", LongDescription: strings.Repeat("Texto extenso ", 30)}), "\n")
	for _, line := range lines[1:] {
		if ansi.StringWidth(line) > 94 {
			t.Fatal(line)
		}
	}
}
