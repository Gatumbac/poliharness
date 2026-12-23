package tui

import (
	tea "charm.land/bubbletea/v2"
	"context"
	"encoding/json"
	"fmt"
	a "github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/agent"
	"github.com/Gatumbac/poliharness/internal/consent"
	"github.com/Gatumbac/poliharness/internal/interaction"
	"github.com/Gatumbac/poliharness/internal/provider/chatcompletions"
	"github.com/Gatumbac/poliharness/internal/review"
	"github.com/Gatumbac/poliharness/internal/workspace"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

// Only the isolated PTY test process installs this transport.
type fakeTransport struct{}

func (fakeTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Host != "example.invalid" {
		return nil, fmt.Errorf("unexpected host")
	}
	return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(scriptedResponse(req)))}, nil
}

type fakeLinks struct{ workspace.LinkStore }

func (fakeLinks) Load(context.Context) ([]workspace.Link, error) { return nil, nil }

type chatProvider struct {
	leaked       bool
	answer       string
	retry        func()
	useTool      bool
	calls, tools int
	started      chan struct{}
}

func (p *chatProvider) OnRetry(f func()) { p.retry = f }
func (p *chatProvider) Target() consent.Target {
	return consent.Target{Provider: "fake4", Model: "alpha", Endpoint: "https://example.invalid/chat/completions"}
}
func (p *chatProvider) Complete(ctx context.Context, r agent.CompletionRequest) (agent.CompletionResponse, error) {
	p.calls++
	p.leaked = p.leaked || strings.Contains(fmt.Sprint(r), "campus-canary")
	if p.useTool && p.calls == 1 {
		p.retry()
		return agent.CompletionResponse{Message: agent.Message{Role: agent.Assistant, Calls: []agent.ToolCall{{ID: "call", Name: "get_assignment", Arguments: []byte("{}")}}}}, nil
	}
	p.tools = len(r.Tools)
	if p.answer != "" {
		return agent.CompletionResponse{Message: agent.Message{Role: agent.Assistant, Content: p.answer}}, nil
	}
	if p.started != nil {
		close(p.started)
		<-ctx.Done()
		return agent.CompletionResponse{}, ctx.Err()
	}
	return agent.CompletionResponse{Message: agent.Message{Role: agent.Assistant, Content: "Respuesta sintética"}}, nil
}
func chatModel(t testing.TB, p *chatProvider) *model {
	m := &model{ctx: t.Context(), workers: new(sync.WaitGroup), width: 80, height: 30, version: "dev"}
	m.screen = local
	m.completed = true
	m.data = panelData()
	m.service = fakeConnections()
	m.account.Active.ID = "fake4"
	m.account.Active.DisplayName = "Fake"
	m.account.Present = true
	m.account.Model = "alpha"
	snap := m.data.Load(t.Context(), true)
	dir := t.TempDir() + "/ensayo"
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	m.chatCoordinator = interaction.New(interaction.Dependencies{Workspace: func() (*workspace.Service, error) { return workspace.New(fakeLinks{}, dir, "demo", "demo") }, Academic: func() *a.Service { return snap.Service }, ReviewClient: func(context.Context, string) (agent.Provider, error) { return p, nil }})
	return m
}
func TestConversationModes(t *testing.T) {
	for _, tc := range []struct {
		mode  review.Mode
		files bool
		tools int
	}{{review.General, false, 0}, {review.Local, true, 3}, {review.Academic, false, 1}, {review.Academic, true, 4}} {
		t.Run(fmt.Sprint(tc.mode, tc.files), func(t *testing.T) {
			p := new(chatProvider)
			m := chatModel(t, p)
			defer m.endChat()
			m.chat.scope.Review.Mode = tc.mode
			if tc.mode == review.Academic {
				m.chat.scope = activityRequest(a.Assignment{CourseID: "research", ID: "proposal-01"}, true)
			}
			send := func(s string) {
				t.Helper()
				if err := m.plainTurn(s, io.Discard); err != nil {
					t.Fatal(err)
				}
			}
			send("Pregunta")
			if p.calls != 0 || m.chat.ask == nil || !m.chat.ask.approval {
				t.Fatal("approval missing")
			}
			if tc.mode == review.Academic {
				if tc.files {
					send("Actividad y carpeta")
				} else {
					send("Solo actividad")
				}
			} else {
				send("Autorizar esta sesión")
			}
			send("Otra pregunta")
			if p.calls != 2 || p.tools != tc.tools || m.chat.info.Files != tc.files {
				t.Fatal(p, m.chat.notice)
			}
			send("/status")
			send("/new")
			if p.calls != 2 || m.chat.live != nil || len(m.chat.history) != 0 {
				t.Fatal("session retained")
			}
		})
	}
}
func TestChatCancellation(t *testing.T) {
	p := &chatProvider{started: make(chan struct{})}
	m := chatModel(t, p)
	defer m.endChat()
	m.plainTurn("first", io.Discard)
	m.plainTurn("Cancelar", io.Discard)
	if p.calls != 0 {
		t.Fatal("sent after rejection")
	}
	m.plainTurn("retry", io.Discard)
	wait := m.decide(1)
	opened := wait().(chatEvent)
	if !opened.opened {
		t.Fatal("missing scope confirmation")
	}
	wait = m.chatResult(opened)
	select {
	case <-p.started:
	case <-time.After(time.Second):
		t.Fatal("not started")
	}
	if m.submitChat("duplicate", interaction.Turn{}) != nil {
		t.Fatal("double send")
	}
	m.chatKey(tea.KeyPressMsg{Code: tea.KeyEsc})
	m.chatResult(wait().(chatEvent))
	if m.chat.live != nil || p.calls != 1 || len(m.chat.history) != 0 {
		t.Fatal("stale result")
	}
}
func TestChatScreens(t *testing.T) {
	m := chatModel(t, new(chatProvider))
	defer m.endChat()
	chatGolden(t, m, "general")
	m.saved = "demo"
	m.snap = m.data.Load(t.Context(), true)
	m.linked = m.snap.Next
	m.chat.scope = activityRequest(*m.linked, false)
	chatGolden(t, m, "academic")
	m.chat.insert("Hola\n¿Qué piden?")
	chatGolden(t, m, "editor")
	m.chat.draft = ""
	m.chat.cursor = 0
	m.plainTurn("¿Qué piden?", io.Discard)
	chatGolden(t, m, "consent")
	m.width = 32
	m.height = 12
	chatGolden(t, m, "narrow")
	m.chat.index = 1
	if m.chatKey(tea.KeyPressMsg{Code: tea.KeyEnter}) != nil {
		t.Fatal("skipped consent")
	}
	m.width = 80
	m.height = 30
	m.plainTurn("Solo actividad", io.Discard)
	chatGolden(t, m, "reply")
	m.chatLine("/status")
	chatGolden(t, m, "status")
	m.chatLine("/context")
	chatGolden(t, m, "context")
}
func BenchmarkConversation(b *testing.B) {
	m := chatModel(b, new(chatProvider))
	for range 100 {
		m.chat.record(messageActivity, strings.Repeat("texto ", 90))
	}
	b.ResetTimer()
	for b.Loop() {
		_ = m.View()
	}
}

func TestChatRetryAndScopeReduction(t *testing.T) {
	p := &chatProvider{useTool: true}
	m := chatModel(t, p)
	defer m.endChat()
	m.chat.scope = activityRequest(a.Assignment{CourseID: "research", ID: "proposal-01"}, true)
	for _, s := range []string{"Consulta", "Cancelar"} {
		if err := m.plainTurn(s, io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	if m.chat.live != nil || p.calls != 0 {
		t.Fatal("denial must close")
	}
	m.chat.scope = activityRequest(a.Assignment{CourseID: "research", ID: "proposal-01"}, false)
	m.plainTurn("Consulta", io.Discard)
	if m.chat.ask == nil || !strings.Contains(m.chat.ask.text, "Sin acceso") || p.calls != 0 {
		t.Fatal("missing revised scope")
	}
	if e := m.plainTurn("Solo actividad", io.Discard); e != nil {
		t.Fatal(e)
	}
	if p.tools != 1 || !strings.Contains(m.chatText(), "Actividad consultada") || !strings.Contains(m.chatText(), "Reintentando") {
		t.Fatal("missing activity")
	}
}
func TestChatBounds(t *testing.T) {
	m := chatModel(t, new(chatProvider))
	v, _ := m.Update(tea.PasteMsg{Content: "Dos\nlíneas"})
	m2 := v.(model)
	if m2.chat.pending || m2.chat.draft != "Dos\nlíneas" {
		t.Fatal("paste submitted")
	}
	m2.chat.insert(strings.Repeat("x", 4097))
	if m2.chat.draft != "Dos\nlíneas" || m2.chat.notice == "" {
		t.Fatal("oversized paste")
	}
	for range 110 {
		m2.chat.record(messageActivity, "hello")
	}
	if len(m2.chat.history) != 100 || !m2.chat.trimmed {
		t.Fatal("unbounded history")
	}
}

func TestDismissPendingConversation(t *testing.T) {
	p := new(chatProvider)
	m := chatModel(t, p)
	defer m.endChat()
	m.plainTurn("Question", io.Discard)
	if m.chat.ask == nil {
		t.Fatal("missing consent")
	}
	wait := m.chatKey(tea.KeyPressMsg{Code: tea.KeyEsc})
	m.chatResult(wait().(chatEvent))
	if m.chat.live != nil || p.calls != 0 {
		t.Fatal("dismissal sent data")
	}
	m.chatLine("/context")
	m.decide(2)
	if !m.chat.manual {
		t.Fatal("local instructions missing")
	}
	m.chatLine("Manual requirements")
	m.plainTurn("Local", io.Discard)
	if !strings.Contains(m.chatText(), "Toda la carpeta permitida") {
		t.Fatal("missing folder scope")
	}
	m.plainTurn("Cancelar", io.Discard)
	if p.calls != 0 {
		t.Fatal("rejection sent data")
	}
}

func BenchmarkComposer(b *testing.B) {
	m := chatModel(b, new(chatProvider))
	b.ResetTimer()
	for b.Loop() {
		m.chat.insert("á")
		m.chatKey(tea.KeyPressMsg{Code: tea.KeyBackspace})
		_ = m.View()
	}
}

func TestChatAdditionalViews(t *testing.T) {
	m := chatModel(t, new(chatProvider))
	defer m.endChat()
	m.chatLine("/context")
	m.decide(2)
	chatGolden(t, m, "local")
	m.chatLine("Instrucciones")
	m.plainTurn("Pregunta", io.Discard)
	if m.chat.ask == nil {
		t.Fatal("expected consent")
	}
	chatGolden(t, m, "scope")
	m.plainTurn("Cancelar", io.Discard)
	chatGolden(t, m, "cancel")
	m.chat.notice = chatError(agent.RateLimited)
	chatGolden(t, m, "error")
	m.chat.record(messageActivity, "Actividad consultada")
	m.chat.record(messageActivity, "Reintentando la consulta…")
	chatGolden(t, m, "activity")
}

func chatGolden(t *testing.T, m *model, name string) {
	t.Helper()
	path := "testdata/golden/chat-" + name + ".txt"
	s := m.View().Content + "\n"
	if os.Getenv("UPDATE_POLI_GOLDEN") == "1" {
		if e := os.WriteFile(path, []byte(s), 0644); e != nil {
			t.Fatal(e)
		}
	}
	b, e := os.ReadFile(path)
	if e != nil || string(b) != s {
		t.Fatal(name, s)
	}
}

func TestGraphemeNavigation(t *testing.T) {
	m := chatModel(t, new(chatProvider))
	for _, cluster := range []string{"a\u0301", "👍🏽", "🇪🇨", "中"} {
		m.chat.insert(cluster)
		for _, key := range []rune{tea.KeyLeft, tea.KeyRight, tea.KeyBackspace} {
			m.chatKey(tea.KeyPressMsg{Code: key})
			want := 0
			if key == tea.KeyRight {
				want = len(cluster)
			}
			if m.chat.cursor != want {
				t.Fatal(cluster, key)
			}
		}
		if m.chat.draft != "" {
			t.Fatal(cluster)
		}
	}
}
func TestResizePendingApprovalAndShutdown(t *testing.T) {
	p := new(chatProvider)
	m := chatModel(t, p)
	for range 20 {
		if err := m.plainTurn("question", io.Discard); err != nil {
			t.Fatal(err)
		}
		old := m.chat.live
		for _, d := range [][2]int{{0, 0}, {1, 1}, {19, 5}, {20, 6}, {24, 8}, {40, 30}, {80, 8}, {80, 24}} {
			m.width, m.height = d[0], d[1]
			_ = m.View()
			if m.chat.ask == nil || m.chat.index != 0 {
				t.Fatal(d)
			}
		}
		m.endChat()
		m.workers.Wait()
		select {
		case <-old.closed:
		default:
			t.Fatal("worker still running")
		}
		m.chatResult(chatEvent{owner: old, activity: "obsolete"})
		if len(m.chat.history) != 0 || p.calls != 0 {
			t.Fatal("stale state")
		}
	}
}

func BenchmarkSessionReset(b *testing.B) {
	p := new(chatProvider)
	m := chatModel(b, p)
	defer m.endChat()
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		for _, input := range []string{"question", "Autorizar esta sesión", "/new"} {
			if err := m.plainTurn(input, io.Discard); err != nil {
				b.Fatal(err)
			}
		}
		m.workers.Wait()
		if m.chat.live != nil || len(m.chat.history) != 0 || m.chat.report != nil {
			b.Fatal("private state retained")
		}
	}
}

func TestConnectedGeneralChat(t *testing.T) {
	p := new(chatProvider)
	m := chatModel(t, p)
	defer m.endChat()
	d := panelData()
	d.Identity = a.Identity{Source: a.ESPOL, Account: "42"}
	d.Origin = a.ESPOLOrigin
	attachCampus(t, m, d)
	m.syncAction(refresh)
	if !m.writing() || p.calls != 0 || len(m.snap.Tasks) == 0 {
		t.Fatal("connected home")
	}
	m.linked = &m.snap.Tasks[0]
	m.linked.Title = "campus-canary"
	for _, line := range []string{"Pregunta", "Autorizar esta sesión"} {
		if err := m.plainTurn(line, io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	if p.calls != 1 || p.tools != 0 || p.leaked || m.chat.info.Mode != review.General {
		t.Fatal("unexpected academic disclosure")
	}
}

func TestConnectedLocalIsolation(t *testing.T) {
	p := new(chatProvider)
	m := chatModel(t, p)
	defer m.endChat()
	for _, id := range []string{"41", "42", "41"} {
		d := panelData()
		d.Identity = a.Identity{Source: a.ESPOL, Account: id}
		d.Origin = a.ESPOLOrigin
		attachCampus(t, m, d)
		m.syncAction(refresh)
		m.linked = &m.snap.Tasks[0]
		m.linked.Title = "campus-canary-" + id
		m.chat.scope.Review.Mode = review.Local
		before := p.calls
		for _, line := range []string{"Pregunta", "Autorizar esta sesión", "Otra pregunta"} {
			if err := m.plainTurn(line, io.Discard); err != nil {
				t.Fatal(err)
			}
		}
		if p.calls != before+2 || p.tools != 3 || p.leaked || m.chat.info.Mode != review.Local {
			t.Fatal("local disclosure")
		}
		if err := m.session.Logout(m.ctx); err != nil {
			t.Fatal(err)
		}
		if m.checkCampus() || m.chat.live != nil || len(m.chat.history) != 0 || m.linked != nil || m.account.Model != "alpha" {
			t.Fatal("logout isolation")
		}
	}
}

type isolatedRetry struct {
	attempts int
	leaked   bool
}

func (r *isolatedRetry) RoundTrip(req *http.Request) (*http.Response, error) {
	defer req.Body.Close()
	data, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}
	r.attempts++
	var payload struct{ Tools []json.RawMessage }
	if json.Unmarshal(data, &payload) != nil || len(payload.Tools) != 0 {
		r.leaked = true
	}
	for _, marker := range []string{"campus-canary", "canvas-espol", "folder-canary"} {
		r.leaked = r.leaked || strings.Contains(string(data), marker)
	}
	status, body := 503, ""
	if r.attempts > 1 {
		status = 200
		req.Body = io.NopCloser(strings.NewReader(string(data)))
		body = scriptedResponse(req)
	}
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}, nil
}
func TestConnectedRetryIsolation(t *testing.T) {
	transport := new(isolatedRetry)
	client, err := chatcompletions.New(chatcompletions.Config{Provider: "fake4", BaseURL: "https://example.invalid", APIKey: "fixture", Model: "alpha", HTTPClient: &http.Client{Transport: transport}})
	if err != nil {
		t.Fatal(err)
	}
	m := chatModel(t, new(chatProvider))
	m.workingFolder = folderLabel("/tmp/folder-canary", nil)
	defer m.endChat()
	m.chatCoordinator = interaction.New(interaction.Dependencies{ReviewClient: func(context.Context, string) (agent.Provider, error) { return client, nil }})
	d := panelData()
	d.Identity = a.Identity{Source: a.ESPOL, Account: "41"}
	d.Origin = a.ESPOLOrigin
	attachCampus(t, m, d)
	m.syncAction(refresh)
	m.linked = &m.snap.Tasks[0]
	m.linked.Title = "campus-canary"
	for _, line := range []string{"Pregunta", "Autorizar esta sesión"} {
		if err := m.plainTurn(line, io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	if transport.attempts != 2 || transport.leaked {
		t.Fatal("unexpected transfer", transport.attempts)
	}
}

func TestLongAnswerHistory(t *testing.T) {
	p := &chatProvider{answer: "Inicio de respuesta\n" + strings.Repeat("Explicación sintética\n", 55) + "Última línea"}
	m := chatModel(t, p)
	defer m.endChat()
	m.width, m.height = 80, 20
	m.chat.scope.Review.Mode = review.General
	for _, input := range []string{"Primera pregunta", "Autorizar esta sesión", "Segunda pregunta"} {
		if err := m.plainTurn(input, io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	view := func() string { return m.View().Content }
	if got := view(); !strings.Contains(got, "Segunda pregunta") || !strings.Contains(got, "Inicio de respuesta") || strings.Contains(got, "Última línea") {
		t.Fatal(got)
	}
	m.chat.insert("borrador")
	for range 20 {
		m.chatKey(tea.KeyPressMsg{Code: tea.KeyPgUp})
	}
	if got := view(); !strings.Contains(got, "Primera pregunta") {
		t.Fatal(got)
	}
	for range 20 {
		m.chatKey(tea.KeyPressMsg{Code: tea.KeyPgDown})
	}
	if got := view(); !strings.Contains(got, "Última línea") || !strings.Contains(got, "borrador") || p.calls != 2 {
		t.Fatal(got, p.calls)
	}
}

func TestStreamingHistoryPosition(t *testing.T) {
	m := chatModel(t, new(chatProvider))
	c := &m.chat
	c.live = &dialog{ctx: t.Context()}
	c.pending = true
	c.record(messageUser, "Pregunta")
	chunk := strings.Repeat("Primera parte\n", 50)
	m.chatResult(chatEvent{owner: c.live, delta: chunk})
	if !strings.Contains(m.View().Content, "Pregunta") {
		t.Fatal("lost question")
	}
	m.chatKey(tea.KeyPressMsg{Code: tea.KeyPgDown})
	pos := c.scroll
	m.chatResult(chatEvent{owner: c.live, delta: "Final"})
	if pos == 0 || m.chatOffset(m.chatLimit()) != pos {
		t.Fatal("stream moved reader")
	}
	m.chatResult(chatEvent{owner: c.live, done: true, result: interaction.Result{Reply: chunk + "Final"}})
	if m.chatOffset(m.chatLimit()) != pos {
		t.Fatal("completion moved reader")
	}
}
