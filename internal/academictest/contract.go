package academictest

import (
	"context"
	"errors"
	"testing"

	a "github.com/Gatumbac/poliharness/internal/academic"
)

type Factory func(*testing.T) a.Source

// Inventory maps course IDs to expected assignment IDs in a stable fixture.
type Inventory map[string][]string

func RunReaderContract(t *testing.T, newSource Factory, want Inventory) {
	t.Helper()
	s := newSource(t)
	ctx := t.Context()
	courses, err := s.ListCourses(ctx)
	if err != nil || len(courses) != len(want) {
		t.Fatal("course inventory")
	}
	seen := map[string]bool{}
	for _, c := range courses {
		ids, ok := want[c.ID]
		if !ok || c.ID == "" || seen[c.ID] {
			t.Fatal("invalid course identity")
		}
		seen[c.ID] = true
		rows, err := s.ListAssignments(ctx, c.ID)
		if err != nil || len(rows) != len(ids) {
			t.Fatal("assignment inventory")
		}
		pending := map[string]bool{}
		for _, id := range ids {
			pending[id] = true
		}
		for _, v := range rows {
			if v.ID == "" || !pending[v.ID] || v.CourseID != c.ID {
				t.Fatal("invalid assignment identity")
			}
			delete(pending, v.ID)
			d, err := s.GetAssignment(ctx, c.ID, v.ID)
			if err != nil || d.ID != v.ID || d.CourseID != c.ID || d.Title != v.Title || (v.Due != nil && (d.Due == nil || !d.Due.Equal(*v.Due))) {
				t.Fatal("inconsistent detail")
			}
		}
		if _, err := s.GetAssignment(ctx, c.ID, "missing"); !errors.Is(err, a.ErrNotFound) {
			t.Fatal("missing assignment")
		}
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := s.ListCourses(canceled); !errors.Is(err, context.Canceled) {
		t.Fatal("ignored cancellation")
	}
}
