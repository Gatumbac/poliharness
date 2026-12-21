package canvas

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	a "github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/agent"
	"github.com/Gatumbac/poliharness/internal/cli"
	"github.com/Gatumbac/poliharness/internal/tools"
	"github.com/Gatumbac/poliharness/internal/workspace"
)

type observer struct {
	t     *testing.T
	calls int
}

func (o *observer) Complete(_ context.Context, r agent.CompletionRequest) (agent.CompletionResponse, error) {
	o.calls++
	m := agent.Message{Role: agent.Assistant}
	if o.calls == 1 {
		if len(r.Tools) != 1 || r.Tools[0].Name != "get_assignment" {
			o.t.Fatal("unexpected capabilities")
		}
		m.Calls = []agent.ToolCall{{ID: "selected", Name: "get_assignment", Arguments: json.RawMessage("{}")}}
	} else {
		out := r.Messages[len(r.Messages)-1].Content
		if !strings.Contains(out, "Fuentes") || !strings.Contains(out, "Completo") || strings.Contains(out, "2.5") || strings.Contains(out, "1.25") || strings.Contains(out, "private") {
			o.t.Fatal("unexpected disclosure")
		}
		m.Content = "Revisión local."
	}
	return agent.CompletionResponse{Message: m}, nil
}

func TestHiddenScaleConsumers(t *testing.T) {
	raw, e := os.ReadFile("testdata/rubrics/detail.json")
	if e != nil {
		t.Fatal(e)
	}
	data := bytes.Replace(raw, []byte("false"), []byte("true"), 1)
	c := fixture(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != assignments("1")+"/2" || r.URL.Query().Get("include[]") != "submission" {
			t.Error("unexpected detail request")
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(data)
	})
	now := time.Unix(0, 0)
	p := &observer{t: t}
	key := workspace.Key{Source: a.ESPOL, Account: "private", Course: "1", Assignment: "2"}
	s, e := tools.NewSession(agent.Config{Provider: p}, a.New(c, now), key, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if _, e = s.Send(t.Context(), "review"); e != nil || p.calls != 2 {
		t.Fatal("tool session")
	}
	deps := cli.Dependencies{Identity: a.Identity{Source: a.ESPOL, Account: key.Account}, Origin: a.ESPOLOrigin, Now: func() time.Time { return now }, Source: func(time.Time) a.Source { return c }}
	for _, suffix := range []string{"", " --json"} {
		var out, diag bytes.Buffer
		code := cli.Run(t.Context(), strings.Fields("tasks --course 1 --id 2"+suffix), &out, &diag, deps)
		body := out.String() + diag.String()
		if code != 0 || !strings.Contains(body, "Fuentes") || strings.Contains(body, "2.5") || strings.Contains(body, "1.25") || strings.Contains(body, key.Account) {
			t.Fatal("unsafe assignment output")
		}
	}
}
func TestRubricVariants(t *testing.T) {
	for _, tc := range []struct {
		fields                string
		graded, unknown, free bool
	}{
		{`"use_rubric_for_grading":false`, false, false, false},
		{`"rubric_settings":{}`, false, true, false},
		{`"use_rubric_for_grading":true,"rubric_settings":{"free_form_criterion_comments":true}`, true, false, true},
	} {
		raw := []byte("{" + tc.fields + `,"rubric":[{"id":"A","description":"Comentario","ratings":[]}]}`)
		r, status := embedded(raw)
		if status != "available" || r.Graded != tc.graded || r.GradingUnknown != tc.unknown || r.FreeForm != tc.free || r.CanEstimate() || r.Criteria[0].Points != nil {
			t.Fatal("qualitative rubric")
		}
	}
}
