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
	if s.courses > 1 {
		return nil, a.ErrUnavailable
	}
	return s.Source.ListCourses(ctx)
}
func (s *countedSource) ListAssignments(ctx context.Context, id string) ([]a.Assignment, error) {
	s.lists++
	if s.fail {
		return nil, a.ErrForbidden
	}
	return s.Source.ListAssignments(ctx, id)
}
func (s *countedSource) GetRubric(context.Context, string, string) (a.Rubric, error) {
	s.rubrics++
	return a.Rubric{}, a.ErrForbidden
}

var _ a.RubricReader = (*countedSource)(nil)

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
	if !reflect.DeepEqual(courses, o.Courses) || !reflect.DeepEqual(tasks.Tasks, o.Tasks) {
		t.Fatal("inconsistent snapshot")
	}
	for filter, want := range map[a.Filter]int{a.All: 7, a.Pending: 4, a.Today: 1, a.Submitted: 1, a.Overdue: 2, a.Undated: 1} {
		got := 0
		for _, task := range tasks.Tasks {
			if filter.Matches(task, n) {
				got++
			}
		}
		if got != want {
			t.Fatal(filter, got)
		}
	}
	src.courses = 0
	src.fail = true
	o, e = a.New(src, n).Overview(t.Context())
	if e == nil || o.Tasks != nil || len(o.Courses) != 3 {
		t.Fatal("partial load")
	}
}

type unreliable struct {
	a.Source
	failures []error
	calls    int
	cancel   context.CancelFunc
}

func (s *unreliable) ListCourses(context.Context) ([]a.Course, error) {
	var rows []a.Course
	for i := range s.failures {
		rows = append(rows, a.Course{ID: string(rune('a' + i))})
	}
	return rows, nil
}
func (s *unreliable) ListAssignments(_ context.Context, id string) ([]a.Assignment, error) {
	e := s.failures[s.calls]
	s.calls++
	if s.cancel != nil {
		s.cancel()
	}
	if id == "b" && e == nil {
		return nil, nil
	}
	return []a.Assignment{{CourseID: id, ID: id, Submission: a.Submission{Status: "pending"}}}, e
}
func TestCoverage(t *testing.T) {
	for _, tc := range []struct {
		failures             []error
		loaded, tasks, calls int
		err                  error
	}{
		{nil, 0, 0, 0, nil},
		{[]error{nil, nil, nil, nil, nil, nil}, 6, 5, 6, nil},
		{[]error{a.ErrForbidden, nil, nil, nil, nil, nil}, 5, 4, 6, nil},
		{[]error{nil, nil, a.ErrUnavailable}, 2, 1, 3, nil},
		{[]error{a.ErrForbidden, nil}, 1, 0, 2, nil},
		{[]error{a.ErrForbidden, a.ErrForbidden}, 0, 0, 2, a.ErrForbidden},
		{[]error{a.ErrForbidden, a.ErrUnavailable}, 0, 0, 2, a.ErrUnavailable},
		{[]error{nil, a.ErrExpired, nil}, 0, 0, 2, a.ErrExpired},
	} {
		src := &unreliable{failures: tc.failures}
		o, e := a.New(src, time.Unix(0, 0)).Overview(t.Context())
		if e != tc.err || o.Coverage.Loaded != tc.loaded || o.Pending != tc.tasks || len(o.Week.Undated) != tc.tasks || src.calls != tc.calls || (e == nil && o.Tasks == nil) {
			t.Fatal(tc, o, e)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	src := &unreliable{failures: []error{nil, nil}, cancel: cancel}
	o, e := a.New(src, time.Unix(0, 0)).Overview(ctx)
	if e != context.Canceled || src.calls != 1 || o.Tasks != nil {
		t.Fatal(o, e)
	}
}

func TestClosureProjection(t *testing.T) {
	zone, err := time.LoadLocation(a.DefaultZone)
	if err != nil {
		t.Fatal(err)
	}
	lock := time.Date(2026, 12, 22, 0, 0, 0, 0, zone)
	before := lock.Add(-time.Second)
	due := before.Add(-time.Hour)
	for _, status := range []string{"pending", "resubmit", "submitted", "excused", "unknown"} {
		task := a.Assignment{Due: &due, Lock: &lock, Submission: a.Submission{Status: status, Missing: true}}
		open := status == "pending" || status == "resubmit"
		o := a.Overview{Tasks: []a.Assignment{task}}
		o.Recalculate(before)
		if (o.Pending == 1) != open || (o.Today == 1) != open || (len(o.Week.Overdue) == 1) != open {
			t.Fatal(status)
		}
		o.Recalculate(lock)
		if o.Pending != 0 || o.Today != 0 || o.Next != nil || len(o.Week.Overdue) != 0 || len(o.Week.ThisWeek) != 1 || o.Tasks[0] != task {
			t.Fatal(status)
		}
		task.Due = nil
		if a.Pending.Matches(task, lock) {
			t.Fatal("closed undated")
		}
		task.Lock = nil
		task.Unlock = &lock
		if !task.Upcoming(before) || task.Upcoming(lock) || a.Pending.Matches(task, before) != open {
			t.Fatal("opening")
		}
	}
}

func TestOldOpenDeadline(t *testing.T) {
	now := time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC)
	due := now.AddDate(-2, 0, 0)
	task := a.Assignment{Due: &due, Submission: a.Submission{Status: "pending"}}
	if !a.Overdue.Matches(task, now) || !a.Pending.Matches(task, now) {
		t.Fatal("age alone cannot establish closure")
	}
}
