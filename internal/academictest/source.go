// Package academictest provides offline fixtures for reader tests only.
package academictest

import (
	"context"
	"slices"
	"time"

	a "github.com/Gatumbac/poliharness/internal/academic"
)

type Source struct {
	Courses                  []a.Course
	Rows                     map[string][]a.Assignment
	Fail                     map[string]error
	CourseError, DetailError error
}

func New(now time.Time) *Source {
	s := &Source{Rows: make(map[string][]a.Assignment), Fail: make(map[string]error)}
	for _, id := range []string{"history", "biology", "statistics", "literature", "communication", "ethics"} {
		s.Courses = append(s.Courses, a.Course{ID: id, Name: id})
	}
	add := func(course, id, title, status string, day int) {
		due := now.AddDate(0, 0, day)
		s.Rows[course] = append(s.Rows[course], a.Assignment{ID: id, CourseID: course, Title: title, Due: &due, Submission: a.Submission{Status: status}})
	}
	add("history", "report", "Informe", "pending", 1)
	add("biology", "report", "Informe", "submitted", -1)
	add("biology", "notes", "Observaciones", "unknown", 2)
	n := &s.Rows["biology"][1]
	n.Lock, n.Due = n.Due, nil
	add("statistics", "revision", "Corrección", "resubmit", -1)
	add("literature", "9007199254740993", "Lectura", "unknown", 1)
	add("communication", "talk", "Presentación", "excused", 0)
	return s
}
func (s *Source) ListCourses(ctx context.Context) ([]a.Course, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return slices.Clone(s.Courses), s.CourseError
}
func (s *Source) ListAssignments(ctx context.Context, c string) ([]a.Assignment, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := s.Fail[c]; err != nil {
		return nil, err
	}
	for _, course := range s.Courses {
		if course.ID == c {
			return slices.Clone(s.Rows[c]), nil
		}
	}
	return nil, a.ErrNotFound
}
func (s *Source) GetAssignment(ctx context.Context, c, id string) (a.Assignment, error) {
	rows, err := s.ListAssignments(ctx, c)
	if err != nil {
		return a.Assignment{}, err
	}
	if s.DetailError != nil {
		return a.Assignment{}, s.DetailError
	}
	for _, v := range rows {
		if v.ID == id {
			return v, nil
		}
	}
	return a.Assignment{}, a.ErrNotFound
}

type WithRubric struct {
	*Source
	Read func(context.Context, string, string) (a.Rubric, error)
}

func (s WithRubric) GetRubric(ctx context.Context, c, id string) (a.Rubric, error) {
	if _, err := s.GetAssignment(ctx, c, id); err != nil {
		return a.Rubric{}, err
	}
	return s.Read(ctx, c, id)
}

var _ a.Source = (*Source)(nil)
var _ a.RubricReader = WithRubric{}
