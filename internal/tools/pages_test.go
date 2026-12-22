package tools

import (
	"context"
	"encoding/json"
	"github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/agent"
	"github.com/Gatumbac/poliharness/internal/workspace"
	"strings"
	"testing"
)

func TestAssignmentPages(t *testing.T) {
	text := strings.Repeat("á😀 <& ", 6000)
	c := academic.Criterion{ID: "A", LongDescription: text, Ratings: []academic.Rating{{Description: text}}}
	d := academic.Detail{Assignment: academic.Assignment{Instructions: &text}, Rubric: &academic.Rubric{Criteria: []academic.Criterion{c}}}
	for _, section := range []string{"instructions", "rubric"} {
		var got strings.Builder
		offset, fragment := 0, 0
		for i := 0; i < 100; i++ {
			a := map[string]json.RawMessage{"section": []byte(encodePage(section)), "offset": []byte(encodePage(offset))}
			if fragment > 0 {
				a["fragment"] = []byte(encodePage(fragment))
			}
			out := assignmentPage(pageMap{"instructions": text}, d, a, outputLimit)
			var p struct {
				Instructions string
				Criterion    string `json:"criterion_json"`
				Next         int    `json:"next_offset"`
				Fragment     int    `json:"next_fragment"`
				Partial      bool
			}
			if len(out) > outputLimit || json.Unmarshal([]byte(out), &p) != nil {
				t.Fatal("bad page")
			}
			got.WriteString(p.Instructions + p.Criterion)
			if !p.Partial {
				break
			}
			offset, fragment = p.Next, p.Fragment
		}
		want := text
		if section == "rubric" {
			want = encodePage(c)
		}
		if got.String() != want {
			t.Fatal(section)
		}
	}
	text += "password=synthetic"
	if !strings.Contains(assignmentPage(pageMap{}, d, nil, outputLimit), "restricted") {
		t.Fatal("secret")
	}
}

func TestAssignmentPageDefaultsAndCoverage(t *testing.T) {
	text := strings.Repeat("abc ", 5000)
	c := academic.Criterion{ID: "C1", Description: "Rubric item"}
	d := academic.Detail{
		Assignment: academic.Assignment{Instructions: &text},
		Rubric:     &academic.Rubric{Criteria: []academic.Criterion{c}},
	}
	// Omitting offset defaults to 0 for both instructions and rubric.
	out := assignmentPage(pageMap{"instructions": text}, d, map[string]json.RawMessage{
		"section": []byte(`"instructions"`),
	}, outputLimit)
	if strings.Contains(out, `"error"`) || !strings.Contains(out, `"offset":0`) {
		t.Fatalf("expected default offset 0 for instructions, got %s", out)
	}
	rubricOut := assignmentPage(pageMap{"instructions": text}, d, map[string]json.RawMessage{
		"section": []byte(`"rubric"`),
	}, outputLimit)
	if strings.Contains(rubricOut, `"error"`) || !strings.Contains(rubricOut, `"C1"`) {
		t.Fatalf("expected default offset 0 for rubric, got %s", rubricOut)
	}
	// Invalid arguments must still be rejected.
	for _, bad := range []map[string]json.RawMessage{
		{"section": []byte(`"instructions"`), "offset": []byte(`-1`)},
		{"section": []byte(`"instructions"`), "offset": []byte(`0`), "fragment": []byte(`0`)},
		{"section": []byte(`"unknown"`)},
	} {
		if got := assignmentPage(pageMap{"instructions": text}, d, bad, outputLimit); got != invalid {
			t.Fatalf("expected invalid for %v, got %s", bad, got)
		}
	}
	// Re-reading an earlier page must not lose contiguous instruction coverage.
	var cov AssignmentCoverage
	var p1 struct {
		Instructions string
		Next         int `json:"next_offset"`
	}
	if err := json.Unmarshal([]byte(out), &p1); err != nil || p1.Next == 0 {
		t.Fatalf("unexpected first page: %v %+v", err, p1)
	}
	cov.record(out, &d)
	cov.record(out, &d) // duplicate read of offset 0
	page2 := assignmentPage(pageMap{"instructions": text}, d, map[string]json.RawMessage{
		"section": []byte(`"instructions"`),
		"offset":  []byte(encodePage(p1.Next)),
	}, outputLimit)
	cov.record(page2, &d)
	if cov.Instructions != len([]rune(text)) {
		t.Fatalf("expected full instruction coverage %d, got %d", len([]rune(text)), cov.Instructions)
	}
}

type changingTask int

func (c *changingTask) Task(ctx context.Context, course, id string) (academic.Detail, error) {
	*c++
	text := strings.Repeat("x", 20000)
	return academic.Detail{Assignment: academic.Assignment{ID: id, CourseID: course, Instructions: &text}}, nil
}
func TestPageSnapshot(t *testing.T) {
	var c changingTask
	step := 0
	provider := script(func(req agent.CompletionRequest) agent.Message {
		step++
		switch step % 3 {
		case 1:
			return reply(call("get_assignment", "{}"))
		case 2:
			return reply(call("get_assignment", `{"section":"instructions","offset":0}`))
		}
		return reply()
	})
	s, err := NewSession(agent.Config{Provider: provider}, &c, workspace.Key{Course: "a", Assignment: "b"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 2; i++ {
		if _, err = s.Send(t.Context(), "ask"); err != nil || int(c) != i {
			t.Fatal(err, c)
		}
	}
}

func TestRubricStatusThroughEngine(t *testing.T) {
	for _, status := range []string{"absent", "unsupported", "forbidden", "unavailable"} {
		t.Run(status, func(t *testing.T) {
			step := 0
			provider := script(func(req agent.CompletionRequest) agent.Message {
				step++
				switch step {
				case 1:
					return reply(call("get_assignment", "{}"))
				case 2:
					return reply(call("get_assignment", `{"section":"rubric"}`))
				case 3, 4:
					var page struct {
						Section  string
						Status   string `json:"rubric_status"`
						Criteria []academic.Criterion
						Error    string
					}
					out := req.Messages[len(req.Messages)-1].Content
					if json.Unmarshal([]byte(out), &page) != nil || page.Section != "rubric" || page.Status != status || page.Error != "" || page.Criteria == nil || len(page.Criteria) != 0 {
						t.Fatal(out)
					}
					if step == 3 {
						return reply(call("get_assignment", `{"section":"rubric","offset":0}`))
					}
				}
				return reply()
			})
			s, err := NewSession(agent.Config{Provider: provider}, selected{status}, workspace.Key{Course: "a", Assignment: "b"}, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			events := 0
			s.Activity = func(v Activity) {
				events++
				if v.Failed || v.Partial || v.Operation != "get_assignment" {
					t.Fatal(v)
				}
			}
			if _, err := s.Assess(t.Context(), "Synthetic assessment"); err != nil {
				t.Fatal(err)
			}
			cov := s.AssignmentCoverage()
			if events != 3 || step != 4 || !cov.Summary || len(cov.Criteria) != 0 {
				t.Fatal(events, step, cov)
			}
		})
	}
}

func TestMissingRubricRejectsInvalidPages(t *testing.T) {
	d := academic.Detail{RubricStatus: "absent"}
	for _, raw := range []string{`{"offset":1}`, `{"offset":-1}`, `{"fragment":1}`, `{"fragment":-1}`, `{"fragment":"0"}`, `{"offset":false}`} {
		var args map[string]json.RawMessage
		if err := json.Unmarshal([]byte(raw), &args); err != nil {
			t.Fatal(err)
		}
		args["section"] = json.RawMessage(`"rubric"`)
		if out := assignmentPage(pageMap{}, d, args, outputLimit); out != invalid {
			t.Fatal(raw, out)
		}
	}
}
