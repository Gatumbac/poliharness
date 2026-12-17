package review

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/agent"
	"github.com/Gatumbac/poliharness/internal/demo"
	"github.com/Gatumbac/poliharness/internal/workspace"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type evaluator struct {
	calls    []agent.ToolCall
	findings []Finding
}

func (m evaluator) Complete(_ context.Context, r agent.CompletionRequest) (agent.CompletionResponse, error) {
	a := agent.Message{Role: agent.Assistant}
	if r.Messages[len(r.Messages)-1].Role == agent.User {
		a.Calls = m.calls
	} else {
		b, _ := json.Marshal(proposal{m.findings})
		a.Content = string(b)
	}
	return agent.CompletionResponse{Message: a}, nil
}
func TestScenarios(t *testing.T) {
	for _, research := range []bool{true, false} {
		root := t.TempDir()
		q := Request{Mode: Academic, Course: "programming", Assignment: "inventory-01"}
		refs := []Citation{{"inventory.go", 10, 14, ""}, {"inventory.go", 15, 23, ""}, {"README.md", 1, 2, ""}, {"inventory_test.go", 1, 12, ""}}
		files := map[string]string{"inventory.go": strings.Repeat("// inventory\n", 9) + "if quantity < 0 {\nreturn err\n}\n// valid\n// save\n" + strings.Repeat("// save records\n", 8) + "inventory = nil", "inventory_test.go": strings.Repeat("// test negative quantity\n", 12), "README.md": "Inventory\nProduct management"}
		if research {
			q.Course = "research"
			q.Assignment = "proposal-01"
			files = map[string]string{"proposal.md": "Commute and attendance\nResearch question\nHow does travel affect attendance?\nSample\n30 students\nMethod\nInterviews\nSurvey\nStatistics\n60 percent\nSource\nPrior survey"}
			refs = []Citation{{"proposal.md", 1, 3, ""}, {"proposal.md", 4, 8, ""}, {"proposal.md", 1, 12, ""}, {"proposal.md", 9, 12, ""}}
		}
		m := evaluator{calls: []agent.ToolCall{{ID: "task", Name: "get_assignment", Arguments: json.RawMessage("{}")}}}
		for path, body := range files {
			if e := os.WriteFile(filepath.Join(root, path), []byte(body), 0600); e != nil {
				t.Fatal(e)
			}
			m.calls = append(m.calls, agent.ToolCall{ID: path, Name: "read_file", Arguments: json.RawMessage(fmt.Sprintf(`{"path":%q}`, path))})
		}
		statuses := []Status{Satisfied, Partial, Missing, Unverified, Unknown}
		for i, status := range statuses {
			f := unresolved(fmt.Sprintf("R%d", i+1))
			f.Status = status
			if i < 4 {
				f.Evidence = []Citation{refs[i]}
			}
			m.findings = append(m.findings, f)
		}
		w, _ := workspace.New(links{}, root, "demo", "demo")
		now := time.Unix(0, 0)
		s, e := New(w, academic.New(demo.NewCoursework(now), now)).Open(t.Context(), q, Options{Offline: true, Files: true, Confirm: func(string, []string) bool { return true }, Agent: agent.Config{Provider: m}})
		if e != nil {
			t.Fatal(e)
		}
		defer s.Close()
		out, e := s.Evaluate(t.Context(), EvaluationRequest{})
		if e != nil || len(out.Findings) != 5 || out.Estimate != nil || len(out.Limitations) > 0 {
			t.Fatal(e, out.Limitations)
		}
		for i, status := range statuses {
			if out.Findings[i].Status != status {
				t.Fatal(i)
			}
		}
		m.findings[0].Evidence[0].End = 999
		out, e = s.Evaluate(t.Context(), EvaluationRequest{})
		if e != nil || out.Findings[0].Status != Unknown || len(out.Limitations) == 0 {
			t.Fatal("invented range")
		}
	}
}
