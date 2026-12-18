//go:build integration

package chatcompletions_test

import (
	"context"
	"crypto/rand"
	"errors"
	"github.com/Gatumbac/poliharness/internal/provider/builtin"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/agent"
	"github.com/Gatumbac/poliharness/internal/config"
	"github.com/Gatumbac/poliharness/internal/consent"
	"github.com/Gatumbac/poliharness/internal/credentials"
	cc "github.com/Gatumbac/poliharness/internal/provider/chatcompletions"
	"github.com/Gatumbac/poliharness/internal/tools"
	"github.com/Gatumbac/poliharness/internal/workspace"
)

// The suite is sequential. Count actual HTTP requests, including failed ones.
type budget struct {
	total, left int
	stopped     bool
	next        time.Time
}

func (b *budget) RoundTrip(req *http.Request) (*http.Response, error) {
	if b.stopped || b.total >= 15 || b.left <= 0 {
		return nil, errors.New("live request budget exhausted")
	}
	// Pace synthetic requests without assuming a particular project quota.
	if delay := time.Until(b.next); delay > 0 {
		select {
		case <-req.Context().Done():
			return nil, req.Context().Err()
		case <-time.After(delay):
		}
	}
	b.next = time.Now().Add(7 * time.Second)
	b.total++
	b.left--
	res, e := http.DefaultTransport.RoundTrip(req)
	if e != nil || res.StatusCode < 200 || res.StatusCode >= 300 {
		b.stopped = true
	}
	return res, e
}

type probe struct {
	t        *testing.T
	client   *cc.Client
	review   bool
	expected string
	seen     bool
}

func (p *probe) Target() consent.Target { return p.client.Target() }
func (p *probe) Complete(ctx context.Context, in agent.CompletionRequest) (agent.CompletionResponse, error) {
	start := time.Now()
	result, e := p.client.Complete(ctx, in)
	if e != nil {
		var status cc.StatusError
		if errors.As(e, &status) {
			p.t.Errorf("stage=provider http_status=%d", status.Code)
		} else {
			p.t.Error("stage=provider reason=completion_failed")
		}
		return result, e
	}
	if u := result.Usage; u != nil {
		p.t.Logf("duration=%v input=%d output=%d", time.Since(start), u.Input, u.Output)
	} else {
		p.t.Logf("duration=%v usage unavailable", time.Since(start))
	}
	if p.review {
		p.t.Logf("stage=completion tool_calls=%d response_bytes=%d", len(result.Message.Calls), len(result.Message.Content))
		return result, nil
	}
	for _, call := range result.Message.Calls {
		if p.seen || call.Name != p.expected {
			return agent.CompletionResponse{}, errors.New("unexpected tool")
		}
		p.seen = true
		p.t.Logf("tool=%s", p.expected)
	}
	return result, nil
}

type fixture struct{ title string }

func (f fixture) Task(ctx context.Context, c, id string) (academic.Detail, error) {
	return academic.Detail{Assignment: academic.Assignment{CourseID: c, ID: id, Title: f.title, Submission: academic.Submission{Status: "pending"}}, RubricStatus: "absent"}, ctx.Err()
}
func synthetic(t *testing.T, ctx context.Context) (workspace.Key, *workspace.Reader, string, string) {
	t.Helper()
	root := t.TempDir()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	name := "docs/" + rand.Text() + ".md"
	marker := rand.Text()
	if e := os.Mkdir(filepath.Join(root, "docs"), 0700); e != nil {
		t.Fatal("fixture directory")
	}
	for path, text := range map[string]string{"README.md": "Inventory", "inventory.go": "package inventory\n// CHECK_CODE: " + marker + "\n", "inventory_test.go": "package inventory", name: "Requirements"} {
		if os.WriteFile(filepath.Join(root, path), []byte(text), 0600) != nil {
			t.Fatal("fixture file")
		}
	}
	store, e := config.New(root)
	if e != nil {
		t.Fatal("fixture config")
	}
	w, e := workspace.New(store, root, "demo", "demo")
	if e != nil {
		t.Fatal("fixture workspace")
	}
	if w.Link(ctx, "sample", "inventory", []string{"."}, false) != nil {
		t.Fatal("fixture link")
	}
	links, _, e := w.Status(ctx)
	if e != nil || len(links) != 1 {
		t.Fatal("fixture status")
	}
	key := links[0].Key
	reader, e := w.Open(ctx, key, nil)
	if e != nil {
		t.Fatal("fixture reader")
	}
	t.Cleanup(func() { reader.Close() })
	return key, reader, name, marker
}
func liveClient(t *testing.T) (context.Context, *cc.Client, *budget) {
	t.Helper()
	if os.Getenv("POLI_LIVE_TESTS") != "1" || os.Getenv("CI") != "" {
		t.Skip("live checks disabled")
	}
	return configuredClient(t)
}

func configuredClient(t *testing.T) (context.Context, *cc.Client, *budget) {
	t.Helper()
	name, model, key, e := credentials.Environment()
	r, err := builtin.Registry()
	if err != nil {
		t.Fatal(err)
	}
	baseURL, err := r.BaseURL(name)
	if e != nil || err != nil || !r.ValidModel(name, model) {
		t.Fatal("expected explicit development provider and model")
	}
	b := &budget{}
	client, e := cc.New(cc.Config{Provider: name, BaseURL: baseURL, Model: model, APIKey: key, HTTPClient: &http.Client{Transport: b}, DisableRetries: true})
	if e != nil {
		t.Fatal("invalid development credentials")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	t.Cleanup(cancel)
	t.Cleanup(func() {
		t.Logf("provider=%s model=%s requests=%d remaining=%d stopped=%t", name, model, b.total, b.left, b.stopped)
	})
	return ctx, client, b
}

func TestLiveClientConfiguration(t *testing.T) {
	t.Setenv("POLI_ENV_FILE", filepath.Join(t.TempDir(), "config"))
	if err := os.WriteFile(os.Getenv("POLI_ENV_FILE"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("POLI_API_KEY", "synthetic")
	for _, tc := range []struct{ name, model, base string }{
		{"deepseek", "test-model", "https://api.deepseek.com"},
		{"openrouter", "vendor/test", "https://openrouter.ai/api/v1"},
	} {
		t.Setenv("POLI_PROVIDER", tc.name)
		t.Setenv("POLI_MODEL", tc.model)
		_, client, b := configuredClient(t)
		target := client.Target()
		if target.Provider != tc.name || target.Model != tc.model || target.Endpoint != tc.base+"/chat/completions" || b.total != 0 {
			t.Fatal("unexpected live client configuration")
		}
	}
}

// Use an explicit selector so a broad test pattern cannot combine paid suites.
func TestLiveReview(t *testing.T) {
	var s scenario
	var limit int
	switch os.Getenv("POLI_LIVE_REVIEW") {
	case "proposal":
		s, limit = proposalCase, 8
	case "inventory":
		s, limit = inventoryCase, 10
	case "":
		t.Skip("select a single live review")
	default:
		t.Fatal("invalid live review selection")
	}
	ctx, client, b := liveClient(t)
	b.left = limit
	runReview(ctx, t, s, &probe{t: t, client: client, review: true}, checkReport)
}

func TestReviewBudget(t *testing.T) {
	for _, status := range []int{200, 401, 403, 429, 503} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(status) }))
		b := &budget{left: 1}
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, server.URL, nil)
		if err != nil {
			t.Fatal("local request")
		}
		start := time.Now()
		res, err := b.RoundTrip(req)
		server.Close()
		if err != nil {
			t.Fatal("loopback failed")
		}
		res.Body.Close()
		if b.total != 1 || b.left != 0 || b.stopped != (status != 200) || b.next.Before(start.Add(7*time.Second)) {
			t.Fatal("incorrect request accounting")
		}
		if _, err = b.RoundTrip(req); err == nil || b.total != 1 {
			t.Fatal("exceeded request limit")
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	b := &budget{left: 1, next: time.Now().Add(time.Minute)}
	if _, err := b.RoundTrip(httptest.NewRequestWithContext(ctx, "GET", "/", nil)); err != context.Canceled || b.total != 0 {
		t.Fatal("ignored cancellation during pacing")
	}
}

func TestLive(t *testing.T) {
	if os.Getenv("POLI_LIVE_REVIEW") != "" {
		t.Skip("review selected")
	}
	ctx, client, b := liveClient(t)
	b.left = 1
	if !t.Run("Completion", func(t *testing.T) {
		p := probe{t: t, client: client}
		scope := consent.Scope{Task: workspace.Key{Source: "demo", Account: "demo", Course: "sample", Assignment: "text"}, Target: client.Target()}
		g, e := consent.Authorize(ctx, scope, func(consent.Scope) bool { return true })
		if e != nil {
			t.Fatal(e)
		}
		defer g.Revoke()
		bound, done, e := g.Bind(ctx, scope)
		if e != nil {
			t.Fatal(e)
		}
		defer done()
		r, e := p.Complete(bound, agent.CompletionRequest{Messages: []agent.Message{{Role: agent.User, Content: "Reply with exactly OK"}}})
		if e != nil || strings.TrimSpace(r.Message.Content) != "OK" {
			t.Fatal("completion failed")
		}
	}) {
		return
	}
	k, r, path, marker := synthetic(t, ctx)
	task := fixture{rand.Text()}
	type turn struct{ tool, prompt, want string }
	assignment := turn{"get_assignment", "Use get_assignment once. Return only the exact assignment title.", task.title}
	list := turn{"list_files", "Use list_files once. Return only the full relative path of the file in docs.", path}
	read := turn{"read_file", "Use read_file once on inventory.go lines 1 through 2. Return only the exact CHECK_CODE value.", marker}
	search := turn{"search_files", "Use search_files once for CHECK_CODE. Return only the exact value following CHECK_CODE: in the match.", marker}
	run := func(label string, reader *workspace.Reader, turns ...turn) {
		if b.stopped || ctx.Err() != nil {
			t.Fatal("live suite stopped")
		}
		t.Run(label, func(t *testing.T) {
			b.left = 2 * len(turns)
			p := &probe{t: t, client: client}
			session, e := tools.NewExternalSession(ctx, agent.Config{Provider: p, MaxTurns: 2}, task, k, reader, func(consent.Scope) bool { return true })
			if e != nil {
				t.Fatal("session setup")
			}
			for _, step := range turns {
				p.expected = step.tool
				p.seen = false
				result, e := session.Send(ctx, step.prompt)
				if e != nil || !p.seen || result.Turns != 2 {
					t.Fatalf("expected one %s call and a final answer", step.tool)
				}
				if !strings.Contains(result.Reply, step.want) || (label == "Conversation" && step.tool == "read_file" && !strings.Contains(result.Reply, task.title)) {
					t.Fatal("incorrect synthetic answer")
				}
				if step.tool == "search_files" || step.tool == "read_file" {
					found := false
					for _, ev := range session.Evidence() {
						if ev.Path == "inventory.go" && ((step.tool == "read_file" && ev.StartLine == 1) || (step.tool == "search_files" && ev.StartLine == 2)) && ev.EndLine == 2 && strings.Contains(ev.Excerpt, marker) {
							found = true
						}
					}
					if !found {
						t.Fatal("missing evidence")
					}
				}
			}
		})
	}
	run("AssignmentTool", nil, assignment)
	run("Workspace/List", r, list)
	run("Workspace/Read", r, read)
	run("Workspace/Search", r, search)
	run("Conversation", r, assignment, turn{"search_files", "Use search_files once for CHECK_CODE. Return just its file path.", "inventory.go"}, turn{"read_file", "Use read_file once on that file, lines 1 through 2. Return exactly two strings separated by a single space: the CHECK_CODE value then the exact assignment title from our first exchange.", marker})
}
