package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	a "github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/academictest"
	"github.com/Gatumbac/poliharness/internal/credentials"
	"github.com/Gatumbac/poliharness/internal/demo"
	"github.com/Gatumbac/poliharness/internal/interaction"
	"github.com/Gatumbac/poliharness/internal/private"
)

type sessionFixture struct{ *academictest.Source }

func (c sessionFixture) Close() {}
func (c sessionFixture) GetDetail(ctx context.Context, course, id string) (a.Detail, error) {
	v, err := c.GetAssignment(ctx, course, id)
	return a.Detail{Assignment: v, RubricStatus: "absent"}, err
}
func (c sessionFixture) GetRubric(context.Context, string, string) (a.Rubric, error) {
	return a.Rubric{}, a.ErrUnavailable
}

func TestCampusCommands(t *testing.T) {
	ctx := t.Context()
	store := &credentials.AcademicMemoryStore{}
	calls := 0
	preferred := ""
	now := time.Unix(1700000000, 0)
	rows := academictest.New(now)
	var failure, errorPreference error
	auth := func(ctx context.Context, key string) (interaction.AcademicClient, a.Identity, error) {
		calls++
		account := "42"
		switch key {
		case "rejected":
			return nil, a.Identity{}, a.ErrExpired
		case "foreign":
			account = "43"
		}
		return sessionFixture{rows}, a.Identity{Source: a.ESPOL, Account: account}, failure
	}
	tty := true
	d := Dependencies{Interactive: func() bool { return tty }, Identity: a.DemoIdentity(), Now: func() time.Time { return now }, Source: func(t time.Time) a.Source { return demo.NewCoursework(t) },
		Preferred: func(context.Context) (string, error) { return preferred, nil },
		SelectCampus: func(_ context.Context, on bool) error {
			if errorPreference != nil {
				return errorPreference
			}
			preferred = ""
			if on {
				preferred = a.ESPOL
			}
			return nil
		},
		Campus: func() (*interaction.AcademicSession, error) { return interaction.NewAcademicSession(store, auth), nil }}
	run := func(command string, code int, input ...string) string {
		t.Helper()
		var out, diag bytes.Buffer
		d.Read = func(hidden bool) (string, error) {
			if len(input) == 0 {
				t.Fatal("unexpected prompt")
			}
			v := input[0]
			input = input[1:]
			if (v == "fixture-secret") && !hidden {
				t.Fatal("visible secret")
			}
			return v, nil
		}
		got := Run(ctx, strings.Fields(command), &out, &diag, d)
		if strings.Contains(out.String()+diag.String(), "fixture-secret") {
			t.Fatal("secret disclosure")
		}
		if got != code || len(input) != 0 {
			t.Fatal(command, got, diag.String())
		}
		if strings.Contains(command, "--json") && (code == 0 || code == 3) && !json.Valid(out.Bytes()) {
			t.Fatal("invalid JSON")
		}
		if code == 1 && out.Len() != 0 {
			t.Fatal("unexpected fallback")
		}
		return out.String()
	}
	run("auth", 0, "2")
	run("auth login", 0, "fixture-secret", "2")
	run("auth login", 130, "fixture-secret", "1", "n")
	if !strings.Contains(run("auth status --json", 0), "disconnected") {
		t.Fatal("stored without consent")
	}
	errorPreference = private.ErrUnsafe
	run("auth login", 1, "fixture-secret", "1", "s")
	errorPreference = nil
	run("auth login", 0, "fixture-secret", "1", "s")
	previous := calls
	run("auth", 0, "1")
	run("auth status --json", 0)
	run("auth logout", 130, "n")
	run("week --source demo", 0)
	run("tasks --source bogus", 2)
	run("tasks --id x", 2)
	tty = false
	run("auth", 0)
	run("auth login", 1)
	run("auth logout", 1)
	tty = true
	if previous != calls {
		t.Fatal("unexpected authentication")
	}
	run("auth login", 1, "foreign")
	run("auth login", 1, "rejected")
	for _, cmd := range []string{"courses", "tasks --course history", "tasks --course history --id report", "week"} {
		if !strings.Contains(run(cmd+" --json", 0), "canvas-espol") {
			t.Fatal(cmd)
		}
	}
	rows.Fail["history"] = a.ErrForbidden
	run("tasks --json", 3)
	run("week --json", 3)
	failure = a.ErrUnavailable
	run("courses --json", 1)
	failure = a.ErrExpired
	run("week --json", 1)
	run("courses", 1)
	if preferred != a.ESPOL {
		t.Fatal("expired preference lost")
	}
	run("auth logout", 0)
	if preferred != "" {
		t.Fatal("preference retained")
	}
	d.Campus = nil
	run("auth login", 1)
	run("courses --source canvas-espol", 1)
	if !strings.Contains(run("auth status --json", 0), "unavailable") {
		t.Fatal("public status")
	}
}

type changingCampus struct {
	sessionFixture
	change func()
}

func (c changingCampus) ListAssignments(ctx context.Context, id string) ([]a.Assignment, error) {
	rows, err := c.Source.ListAssignments(ctx, id)
	courses, _ := c.Source.ListCourses(ctx)
	if id == courses[len(courses)-1].ID {
		c.change()
	}
	return rows, err
}
func TestLastCourseConflict(t *testing.T) {
	for _, command := range []string{"tasks", "week --json"} {
		ctx := t.Context()
		store := new(credentials.AcademicMemoryStore)
		cred, err := store.Save(ctx, credentials.AcademicCredential{Source: a.ESPOL, AccountID: "41", Token: "fixture"})
		if err != nil {
			t.Fatal(err)
		}
		now := time.Unix(0, 0)
		d := Dependencies{Now: func() time.Time { return now }, Campus: func() (*interaction.AcademicSession, error) {
			return interaction.NewAcademicSession(store, func(context.Context, string) (interaction.AcademicClient, a.Identity, error) {
				return changingCampus{sessionFixture{academictest.New(now)}, func() {
					if err := store.Delete(ctx, cred.Revision); err != nil {
						t.Fatal(err)
					}
				}}, a.Identity{Source: a.ESPOL, Account: "41"}, nil
			}), nil
		}}
		var out, diag bytes.Buffer
		if code := Run(ctx, strings.Fields(command+" --source canvas-espol"), &out, &diag, d); code != 1 || out.Len() != 0 || !strings.Contains(diag.String(), "cambió") {
			t.Fatal(command, code, out.Len())
		}
	}
}

type collidingCampus struct {
	sessionFixture
	marker string
}

func (c collidingCampus) ListCourses(context.Context) ([]a.Course, error) {
	return []a.Course{{ID: "1", Name: "COURSE_" + c.marker}}, nil
}
func (c collidingCampus) ListAssignments(context.Context, string) ([]a.Assignment, error) {
	instructions := "DESCRIPTION_" + c.marker
	return []a.Assignment{{ID: "2", CourseID: "1", Title: "TASK_" + c.marker, Instructions: &instructions, Submission: a.Submission{Status: "SUBMISSION_" + c.marker}}}, nil
}
func (c collidingCampus) GetDetail(ctx context.Context, course, id string) (a.Detail, error) {
	tasks, _ := c.ListAssignments(ctx, course)
	return a.Detail{Assignment: tasks[0], RubricStatus: "available", Rubric: &a.Rubric{Criteria: []a.Criterion{{Description: "RUBRIC_" + c.marker}}}}, nil
}
func TestCollidingCampusOutput(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir() + "/private"
	store := credentials.AcademicFileStore{Dir: private.Dir(dir)}
	labels := map[string]string{"41": "ALPHA", "42": "BETA"}
	auth := func(_ context.Context, token string) (interaction.AcademicClient, a.Identity, error) {
		id := strings.TrimPrefix(token, "fixture-")
		return collidingCampus{marker: labels[id]}, a.Identity{Source: a.ESPOL, Account: id}, nil
	}
	factory := func() (*interaction.AcademicSession, error) { return interaction.NewAcademicSession(store, auth), nil }
	d := Dependencies{Campus: factory, Now: func() time.Time { return time.Unix(0, 0) }}
	for _, id := range []string{"41", "42", "41"} {
		s, _ := factory()
		g, err := s.BeginLogin(ctx, []byte("fixture-"+id))
		if err != nil || s.CommitLogin(ctx, g, true) != nil {
			t.Fatal("login")
		}
		for _, command := range []string{"courses", "tasks", "week", "tasks --course 1 --id 2"} {
			for _, format := range []string{"", " --json"} {
				var out, diag bytes.Buffer
				code := Run(ctx, strings.Fields(command+" --source canvas-espol"+format), &out, &diag, d)
				if code != 0 || !strings.Contains(out.String(), labels[id]) || diag.Len() != 0 || strings.Contains(out.String(), "fixture-") {
					t.Fatal(command, format, code)
				}
				for other, label := range labels {
					if other != id && strings.Contains(out.String(), label) {
						t.Fatal("foreign coursework")
					}
				}
				if format != "" && strings.Contains(command, "--id") {
					for _, prefix := range []string{"DESCRIPTION_", "RUBRIC_", "SUBMISSION_"} {
						if !strings.Contains(out.String(), prefix+labels[id]) {
							t.Fatal("missing detail")
						}
					}
				}
			}
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
			if err != nil || bytes.Contains(data, []byte("ALPHA")) || bytes.Contains(data, []byte("BETA")) {
				t.Fatal("persisted coursework")
			}
		}
		if err := s.Logout(ctx); err != nil {
			t.Fatal(err)
		}
		s.Close()
	}
}
