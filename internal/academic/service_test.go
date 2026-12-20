package academic_test

import (
	"context"
	"errors"
	a "github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/demo"
	"testing"
	"time"
)

type basic struct{ a.Source }
type failing struct {
	a.Source
	err error
}

func (f failing) GetRubric(context.Context, string, string) (a.Rubric, error) {
	return a.Rubric{}, f.err
}
func TestContracts(t *testing.T) {
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	src := demo.NewCoursework(now)
	ctx := t.Context()
	for status, reader := range map[string]a.Source{"available": src, "unsupported": basic{src}, "forbidden": failing{src, a.ErrForbidden}, "unavailable": failing{src, errors.New("private")}, "absent": failing{src, a.ErrNotFound}} {
		t.Run(status, func(t *testing.T) {
			s := a.New(reader, now)
			courses, e := s.Courses(ctx)
			if e != nil || len(courses) != 3 {
				t.Fatal(courses, e)
			}
			r, e := s.Tasks(ctx, "")
			tasks := r.Tasks
			if e != nil || len(tasks) != 7 {
				t.Fatal(tasks, e)
			}
			drafts := 0
			for _, task := range tasks {
				if task.Title == "Borrador" {
					drafts++
				}
			}
			if drafts != 2 {
				t.Fatal(drafts)
			}
			d, e := s.Task(ctx, "research", "proposal-01")
			if e != nil || d.Instructions == nil || d.RubricStatus != status || (d.Rubric != nil) != (status == "available") {
				t.Fatal(d, e)
			}
			if d.Rubric != nil && (len(d.Rubric.Criteria) != 5 || d.Rubric.Criteria[0].Points == nil || *d.Rubric.Criteria[0].Points != 2.5 || len(d.Rubric.Criteria[0].Ratings) == len(d.Rubric.Criteria[1].Ratings)) {
				t.Fatal(d)
			}
			w, e := s.Week(ctx)
			if e != nil || len(w.Overdue) != 2 || len(w.ThisWeek) != 3 || len(w.Undated) != 1 || w.Undated[0].Lock == nil {
				t.Fatal(w, e)
			}
		})
	}
}

type entry struct {
	Assignment a.Assignment
	Extension  *time.Time
}
type calendar []entry

func (calendar) ListCourses(context.Context) ([]a.Course, error) {
	return []a.Course{{ID: "test"}}, nil
}
func (c calendar) ListAssignments(_ context.Context, course string) ([]a.Assignment, error) {
	var list []a.Assignment
	for _, item := range c {
		task := item.Assignment
		task.CourseID = course
		if item.Extension != nil {
			task.Due = item.Extension
		}
		list = append(list, task)
	}
	return list, nil
}
func (c calendar) GetAssignment(ctx context.Context, course, id string) (a.Assignment, error) {
	list, _ := c.ListAssignments(ctx, course)
	for _, v := range list {
		if v.ID == id {
			return v, nil
		}
	}
	return a.Assignment{}, a.ErrNotFound
}
func TestCalendar(t *testing.T) {
	loc, e := time.LoadLocation("America/Guayaquil")
	if e != nil {
		t.Fatal(e)
	}
	end := time.Date(2026, 12, 21, 5, 0, 0, 0, time.UTC)
	before := end.Add(-time.Minute)
	src := calendar{{Assignment: a.Assignment{ID: "9007199254740993", Due: &before}}, {Assignment: a.Assignment{ID: "extended", Due: &before}, Extension: &end}}
	w, e := a.New(src, before.In(loc)).Week(t.Context())
	if e != nil || len(w.ThisWeek) != 1 || w.ThisWeek[0].ID != "9007199254740993" || !w.End.Equal(end) {
		t.Fatal(w, e)
	}
	loc, e = time.LoadLocation("America/New_York")
	if e != nil {
		t.Fatal(e)
	}
	w, e = a.New(calendar{}, time.Date(2026, 3, 8, 12, 0, 0, 0, loc)).Week(t.Context())
	if e != nil || w.End.Sub(w.Start) != 167*time.Hour {
		t.Fatal(w, e)
	}
}

func TestExpiredRubricStopsDetail(t *testing.T) {
	now := time.Unix(0, 0)
	s := a.New(failing{demo.NewCoursework(now), a.ErrExpired}, now)
	if _, e := s.Task(t.Context(), "research", "proposal-01"); !errors.Is(e, a.ErrExpired) {
		t.Fatal(e)
	}
}
