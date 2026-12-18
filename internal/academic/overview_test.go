package academic_test

import (
	"context"
	a "github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/demo"
	"reflect"
	"testing"
	"time"
)

func TestSnapshot(t *testing.T) {
	now := time.Date(2026, 12, 18, 23, 59, 0, 0, time.UTC)
	s := a.New(demo.NewCoursework(now), now)
	o, e := s.Overview(t.Context())
	w, _ := s.Week(t.Context())
	if e != nil || !reflect.DeepEqual(w, o.Week) || len(o.Tasks) != 7 || o.Pending != 4 || o.Today != 1 || o.Next.ID != "proposal-01" || a.Overdue.Matches(*o.Next, now) || !a.Overdue.Matches(*o.Next, now.Add(1)) {
		t.Fatal(o, e)
	}
}

type countedSource struct {
	a.Source
	courses, lists, rubrics int
	fail                    bool
}

func (s *countedSource) ListCourses(ctx context.Context) ([]a.Course, error) {
	s.courses++
	return s.Source.ListCourses(ctx)
}
func (s *countedSource) ListAssignments(ctx context.Context, id string) ([]a.Assignment, error) {
	s.lists++
	if s.fail {
		return nil, a.ErrForbidden
	}
	return s.Source.ListAssignments(ctx, id)
}
func (s *countedSource) GetRubric(context.Context, string, string) (*a.Rubric, error) {
	s.rubrics++
	return nil, a.ErrForbidden
}
func TestOverviewParity(t *testing.T) {
	n := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	src := &countedSource{Source: demo.NewCoursework(n)}
	o, e := a.New(src, n).Overview(t.Context())
	if e != nil || src.courses != 1 || src.lists != 3 || src.rubrics != 0 {
		t.Fatal(e, src)
	}
	s := a.New(src.Source, n)
	courses, _ := s.Courses(t.Context())
	tasks, _ := s.Tasks(t.Context(), "")
	if !reflect.DeepEqual(courses, o.Courses) || !reflect.DeepEqual(tasks, o.Tasks) {
		t.Fatal("inconsistent snapshot")
	}
	for filter, want := range map[a.Filter]int{a.All: 7, a.Pending: 4, a.Today: 1, a.Submitted: 1, a.Overdue: 2, a.Undated: 1} {
		got := 0
		for _, task := range tasks {
			if filter.Matches(task, n) {
				got++
			}
		}
		if got != want {
			t.Fatal(filter, got)
		}
	}
	src.fail = true
	o, e = a.New(src, n).Overview(t.Context())
	if e == nil || o.Tasks != nil || len(o.Courses) != 3 {
		t.Fatal("partial load")
	}
}
