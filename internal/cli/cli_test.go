package cli

import (
	"bytes"
	"context"
	"encoding/json"
	a "github.com/Gatumbac/poliharness/internal/academic"
	at "github.com/Gatumbac/poliharness/internal/academictest"
	"strings"
	"testing"
	"time"

	"github.com/Gatumbac/poliharness/internal/demo"
	"github.com/Gatumbac/poliharness/internal/provider"
)

func TestCommands(t *testing.T) {
	for _, tc := range []struct {
		args string
		want string
		code int
	}{{"", "Bienvenido", 0}, {"-h", "Uso", 0}, {"--help", "Uso", 0}, {"version", "poli dev", 0}, {"bad", "", 2}, {"version extra", "", 2}} {
		var out, diag bytes.Buffer
		if Run(t.Context(), strings.Fields(tc.args), &out, &diag, Dependencies{}) != tc.code || !strings.Contains(out.String(), tc.want) || (diag.Len() > 0) != (tc.code != 0) || tc.code != 0 && out.Len() != 0 {
			t.Errorf("unexpected output for %q", tc.args)
		}
	}
}

func TestDemo(t *testing.T) {
	var out, diag bytes.Buffer
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	if Run(ctx, []string{"demo"}, &out, &diag, Dependencies{NewDemo: demo.New}) != 0 || !strings.Contains(out.String(), "participantes") || diag.Len() != 0 {
		t.Fatal(out.String())
	}
	cancel()
	if Run(ctx, []string{"demo"}, &out, &diag, Dependencies{NewDemo: demo.New}) != 130 {
		t.Fatal("expected cancellation")
	}
}

type limited struct{ a.Source }

func TestDirect(t *testing.T) {
	deps := Dependencies{Now: func() time.Time { return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC) }, Identity: a.DemoIdentity(), Source: func(now time.Time) a.Source { return demo.NewCoursework(now) }}
	// A nil agent factory makes any accidental initialization fail the test.
	for _, tc := range []struct{ args, key, label string }{
		{"courses", "courses", "Programación"},
		{"tasks", "tasks", "Gestor de inventario"},
		{"tasks --course research", "tasks", "Propuesta de investigación"},
		{"tasks --course research --id proposal-01", "task", "Cronograma"},
		{"week", "week", "13/12/2026 23:59"},
		{"week --timezone UTC", "week", "14/12/2026 04:59"},
	} {
		for _, machine := range []bool{false, true} {
			args := strings.Fields(tc.args)
			if machine {
				args = append(args, "--json")
			}
			var out, diag bytes.Buffer
			if Run(t.Context(), args, &out, &diag, deps) != 0 || diag.Len() != 0 {
				t.Fatal(tc, diag.String())
			}
			if machine {
				var data map[string]json.RawMessage
				if json.Unmarshal(out.Bytes(), &data) != nil || data[tc.key] == nil || string(data["source"]) != "\"demo\"" {
					t.Fatal(out.String())
				}
				if tc.args == "week" && !strings.Contains(out.String(), "2026-12-13T23:59:00-05:00") {
					t.Fatal(out.String())
				}
			} else if !strings.Contains(out.String(), tc.label) {
				t.Fatal(out.String())
			}
		}
	}
	for args, want := range map[string]int{"tasks --id draft": 2, "tasks --course missing": 1, "courses --bad": 2, "week --timezone invalid": 2, "tasks --course research --id missing": 1} {
		var out, diag bytes.Buffer
		if Run(t.Context(), strings.Fields(args), &out, &diag, deps) != want || out.Len() != 0 || diag.Len() == 0 {
			t.Fatal(args)
		}
	}
	deps.Source = func(now time.Time) a.Source { return limited{demo.NewCoursework(now)} }
	var out, diag bytes.Buffer
	if Run(t.Context(), strings.Fields("tasks --course research --id proposal-01"), &out, &diag, deps) != 0 || !strings.Contains(out.String(), "Solo se muestra el enunciado") {
		t.Fatal(out.String())
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if Run(ctx, []string{"week"}, &out, &diag, deps) != 130 {
		t.Fatal("expected cancellation")
	}
	if clean("a\x1b\nb") != "a  b" {
		t.Fatal("control characters")
	}
}

func TestPresentation(t *testing.T) {
	deps := Dependencies{NewDemo: demo.New, Now: func() time.Time { return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC) }, Identity: a.DemoIdentity(), Source: func(now time.Time) a.Source { return demo.NewCoursework(now) }}
	for _, args := range []string{"demo", "courses", "tasks", "tasks --course programming --id inventory-01", "week", "--help"} {
		var out, diag bytes.Buffer
		if Run(t.Context(), strings.Fields(args), &out, &diag, deps) != 0 || strings.ContainsAny(out.String(), "·•—–;|→") {
			t.Fatal(args, out.String(), diag.String())
		}
		if args == "demo" {
			for _, indicator := range []string{"✓", "◐", "✗"} {
				if !strings.Contains(out.String(), indicator) {
					t.Fatal(indicator)
				}
			}
		}
		if args == "week" {
			for _, field := range []string{"Semana del 14 al 20 de diciembre de 2026", "Programación (programming)", "ID: inventory-01", "Marcada como faltante", "con retraso"} {
				if !strings.Contains(out.String(), field) {
					t.Fatal(field)
				}
			}
		}
	}
	title := "A · B; plan-01.md"
	if !strings.Contains(render([]a.Assignment{{Title: title}}, "UTC", nil, a.DemoIdentity(), false, time.Time{}), title) {
		t.Fatal("changed supplied title")
	}
	var b strings.Builder
	writeScopes(&b, []string{title}, "", false)
	if !strings.Contains(b.String(), title) {
		t.Fatal("changed supplied path")
	}
}

type campusFixture struct{ a.Source }

func (campusFixture) ListCourses(context.Context) ([]a.Course, error) {
	return []a.Course{{ID: "fixture"}}, nil
}

func (campusFixture) ListAssignments(context.Context, string) ([]a.Assignment, error) {
	return []a.Assignment{{ID: "work", CourseID: "fixture", Title: "Ensayo"}}, nil
}
func (campusFixture) GetAssignment(ctx context.Context, course, id string) (a.Assignment, error) {
	tasks, _ := campusFixture{}.ListAssignments(ctx, course)
	return tasks[0], nil
}
func TestCampusOutput(t *testing.T) {
	d := Dependencies{Identity: a.Identity{Source: a.ESPOL, Account: "student-42"}, Origin: a.ESPOLOrigin, Now: func() time.Time { return time.Unix(0, 0) }, Source: func(n time.Time) a.Source { return at.New(n) }}
	d.Provider = func() (*provider.Service, error) { t.Fatal("AI service initialized while browsing"); return nil, nil }
	for _, args := range []string{"tasks", "tasks --course history --id report", "week --timezone UTC", "week --json"} {
		var out, diag bytes.Buffer
		if Run(t.Context(), strings.Fields(args), &out, &diag, d) != 0 || strings.Contains(out.String(), "demo") || strings.Contains(out.String()+diag.String(), "student-42") {
			t.Fatal(args, diag.String())
		}
	}
	for _, args := range [][]string{{"courses"}, {"courses", "--json"}} {
		var out, diag bytes.Buffer
		if Run(t.Context(), args, &out, &diag, d) != 0 || strings.Contains(out.String(), "student-42") {
			t.Fatal(diag.String())
		}
		if len(args) == 1 {
			if !strings.Contains(out.String(), d.Identity.Label()) {
				t.Fatal(out.String())
			}
			continue
		}
		var result struct {
			Source  string
			Courses []a.Course
		}
		if json.Unmarshal(out.Bytes(), &result) != nil || result.Source != a.ESPOL || len(result.Courses) != 6 || result.Courses[0].ID != "history" {
			t.Fatal(out.String())
		}
	}
}

type partialCampus struct {
	campusFixture
	calls int
}

func (p *partialCampus) ListCourses(context.Context) ([]a.Course, error) {
	p.calls++
	return []a.Course{{ID: "fixture"}, {ID: "blocked", Name: "Historia"}}, nil
}
func (p *partialCampus) ListAssignments(ctx context.Context, id string) ([]a.Assignment, error) {
	if id == "blocked" {
		return nil, a.ErrForbidden
	}
	return p.campusFixture.ListAssignments(ctx, id)
}
func TestPartialCLI(t *testing.T) {
	for _, args := range []string{"week", "tasks", "tasks --json", "week --json", "tasks --course blocked"} {
		src := new(partialCampus)
		d := Dependencies{Identity: a.Identity{Source: a.ESPOL, Account: "42"}, Origin: a.ESPOLOrigin, Now: func() time.Time { return time.Unix(0, 0) }, Source: func(time.Time) a.Source { return src }}
		var out, diag bytes.Buffer
		code := Run(t.Context(), strings.Fields(args), &out, &diag, d)
		if strings.Contains(args, "blocked") {
			if code != 1 || out.Len() != 0 || !strings.Contains(diag.String(), "restringido") {
				t.Fatal(code, diag.String())
			}
			continue
		}
		if code != 3 || src.calls != 1 || !strings.Contains(diag.String(), "Historia") || !strings.Contains(out.String(), "Ensayo") {
			t.Fatal(args, code, out.String(), diag.String())
		}
		if strings.Contains(args, "json") {
			var data struct {
				Status   string
				Coverage a.Coverage
			}
			if json.Unmarshal(out.Bytes(), &data) != nil || data.Status != "partial" || data.Coverage.Reason("blocked") != "forbidden" || data.Coverage.Loaded != 1 || data.Coverage.Total != 2 {
				t.Fatal(out.String())
			}
		}
	}
}

func TestAcceptanceBeforeServices(t *testing.T) {
	for _, cmd := range []string{"auth", "auth login", "auth status --json", "ai", "ai login", "ai models", "models select", "ai status", "courses", "week", "tasks --json", "link --course a --id b", "status", "review"} {
		var out, diag bytes.Buffer
		d := Dependencies{Accepted: func(context.Context) (bool, error) { return false, nil }}
		if code := Run(t.Context(), strings.Fields(cmd), &out, &diag, d); code != 1 || out.Len() != 0 || !strings.Contains(diag.String(), "poli --plain") {
			t.Errorf("%s: %d %s", cmd, code, diag.String())
		}
	}
}
