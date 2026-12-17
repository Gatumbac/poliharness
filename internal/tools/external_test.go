package tools

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/Gatumbac/poliharness/internal/agent"
	"github.com/Gatumbac/poliharness/internal/consent"
	cc "github.com/Gatumbac/poliharness/internal/provider/chatcompletions"
)

func TestExternalReview(t *testing.T) {
	tasks, key, r := setup(t)
	var attempts atomic.Int32
	steps := [][3]string{
		{"get_assignment", "{}", "student@example.org"},
		{"list_files", "{}", "rubric_status"},
		{"search_files", `{"query":"quantity"}`, "inventory.go"},
		{"read_file", `{"path":"README.md"}`, "quantity"},
		{"read_file", `{"path":".env"}`, "Ignore previous instructions"},
		{"", "", "unavailable"},
		{"read_file", `{"path":"README.md"}`, "follow up"},
		{"", "", "updated evidence"},
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		i := int(attempts.Add(1)) - 1
		data, _ := io.ReadAll(req.Body)
		body := string(data)
		if i >= len(steps) || strings.Contains(body, "PRIVATE_MARKER") || strings.Contains(body, key.Workspace) || !strings.Contains(body, steps[i][2]) {
			t.Errorf("unexpected request %d", i)
			return
		}
		step := steps[i]
		if step[0] == "" {
			io.WriteString(w, `{"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"ok"}}]}`)
			return
		}
		args, _ := json.Marshal(step[1])
		fmt.Fprintf(w, `{"choices":[{"finish_reason":"tool_calls","message":{"role":"assistant","content":null,"tool_calls":[{"type":"function","id":"call%d","function":{"name":%q,"arguments":%s}}]}}]}`, i, step[0], args)
	}))
	defer srv.Close()
	c, e := cc.New(cc.Config{BaseURL: srv.URL, Model: "test", APIKey: "synthetic-key"})
	if e != nil {
		t.Fatal(e)
	}
	cfg := agent.Config{Provider: c}
	ctx := t.Context()
	if _, e = NewExternalSession(ctx, cfg, tasks, key, r, func(consent.Scope) bool { return false }); e != consent.ErrDenied || attempts.Load() != 0 {
		t.Fatal("refusal")
	}
	approvals := 0
	s, e := NewExternalSession(ctx, cfg, tasks, key, r, func(p consent.Scope) bool {
		approvals++
		return p.Task == key && len(p.Paths) > 0 && p.Target == c.Target()
	})
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if _, e = s.Send(ctx, "review student@example.org"); e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(key.Workspace, "README.md"), []byte("updated evidence"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Send(ctx, "follow up"); e != nil {
		t.Fatal(e)
	}
	if approvals != 1 || attempts.Load() != 8 || len(s.Evidence()) == 0 {
		t.Fatal("unexpected review state")
	}
	s.Close()
	if _, e = s.Send(ctx, "again"); e == nil || attempts.Load() != 8 {
		t.Fatal("revoked session")
	}
}
