package academic

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"time"
)

type Course struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Code string `json:"code,omitempty"`
}
type Submission struct {
	Status  string `json:"status"`
	Attempt int    `json:"attempt,omitempty"`
	Late    bool   `json:"late"`
	Missing bool   `json:"missing"`
}
type Assignment struct {
	ID           string     `json:"id"`
	CourseID     string     `json:"course_id"`
	Title        string     `json:"title"`
	Instructions *string    `json:"instructions,omitempty"`
	Due          *time.Time `json:"due_at"`
	Unlock       *time.Time `json:"unlock_at"`
	Lock         *time.Time `json:"lock_at"`
	Submission   Submission `json:"submission"`
}
type Rating struct {
	ID          string  `json:"id"`
	Description string  `json:"description"`
	Points      float64 `json:"points"`
}
type Criterion struct {
	ID          string   `json:"id"`
	Description string   `json:"description"`
	Points      float64  `json:"points"`
	Ratings     []Rating `json:"ratings"`
}
type Rubric struct {
	Graded   bool        `json:"graded"`
	Criteria []Criterion `json:"criteria"`
}
type Detail struct {
	Assignment
	Rubric       *Rubric `json:"rubric"`
	RubricStatus string  `json:"rubric_status"`
}
type Week struct {
	Start    time.Time    `json:"start"`
	End      time.Time    `json:"end"`
	Overdue  []Assignment `json:"overdue"`
	ThisWeek []Assignment `json:"this_week"`
	Undated  []Assignment `json:"undated"`
}

var ErrNotFound = errors.New("not found")
var ErrForbidden = errors.New("forbidden")
var ErrExpired = errors.New("academic access expired")

type CourseReader interface {
	ListCourses(context.Context) ([]Course, error)
}
type AssignmentReader interface {
	ListAssignments(context.Context, string) ([]Assignment, error)
	GetAssignment(context.Context, string, string) (Assignment, error)
}
type RubricReader interface {
	GetRubric(context.Context, string, string) (Rubric, error)
}
type Source interface {
	CourseReader
	AssignmentReader
}
type Service struct {
	source Source
	now    time.Time
}

func New(source Source, now time.Time) *Service { return &Service{source, now} }
func (s *Service) Courses(ctx context.Context) ([]Course, error) {
	courses, err := s.source.ListCourses(ctx)
	if courses == nil {
		courses = []Course{}
	}
	return courses, err
}
func (s *Service) Tasks(ctx context.Context, course string) ([]Assignment, error) {
	courses := []Course{{ID: course}}
	if course == "" {
		var err error
		courses, err = s.Courses(ctx)
		if err != nil {
			return nil, err
		}
	}
	return s.tasks(ctx, courses)
}
func (s *Service) tasks(ctx context.Context, courses []Course) ([]Assignment, error) {
	tasks := []Assignment{}
	for _, c := range courses {
		list, err := s.source.ListAssignments(ctx, c.ID)
		if err != nil {
			return nil, err
		}
		for _, a := range list {
			tasks = append(tasks, s.local(a))
		}
	}
	slices.SortFunc(tasks, func(a, b Assignment) int {
		if a.Due == nil && b.Due != nil {
			return 1
		}
		if b.Due == nil && a.Due != nil {
			return -1
		}
		if a.Due != nil {
			if n := a.Due.Compare(*b.Due); n != 0 {
				return n
			}
		}
		return cmp.Or(cmp.Compare(a.CourseID, b.CourseID), cmp.Compare(a.ID, b.ID))
	})
	return tasks, nil
}
func (s *Service) local(a Assignment) Assignment {
	for _, p := range []**time.Time{&a.Due, &a.Unlock, &a.Lock} {
		if *p != nil {
			t := (*p).In(s.now.Location())
			*p = &t
		}
	}
	return a
}
func (s *Service) Task(ctx context.Context, course, id string) (Detail, error) {
	a, err := s.source.GetAssignment(ctx, course, id)
	if err != nil {
		return Detail{}, err
	}
	d := Detail{Assignment: s.local(a), RubricStatus: "unsupported"}
	if r, ok := s.source.(RubricReader); ok {
		rubric, e := r.GetRubric(ctx, course, id)
		switch {
		case e == nil:
			d.Rubric = &rubric
			d.RubricStatus = "available"
		case errors.Is(e, ErrNotFound):
			d.RubricStatus = "absent"
		case errors.Is(e, ErrForbidden):
			d.RubricStatus = "forbidden"
		case errors.Is(e, ErrExpired) || errors.Is(e, context.Canceled) || errors.Is(e, context.DeadlineExceeded):
			return Detail{}, e
		default:
			d.RubricStatus = "unavailable"
		}
	}
	return d, ctx.Err()
}
func Monday(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location()).AddDate(0, 0, -(int(t.Weekday())+6)%7)
}
func (s *Service) Week(ctx context.Context) (Week, error) {
	tasks, err := s.Tasks(ctx, "")
	if err != nil {
		return Week{}, err
	}
	return group(tasks, s.now), nil
}
func group(tasks []Assignment, now time.Time) Week {
	start := Monday(now)
	w := Week{start, start.AddDate(0, 0, 7), []Assignment{}, []Assignment{}, []Assignment{}}
	for _, a := range tasks {
		switch {
		case a.Due == nil:
			w.Undated = append(w.Undated, a)
		case Overdue.Matches(a, now):
			w.Overdue = append(w.Overdue, a)
		case !a.Due.Before(start) && a.Due.Before(w.End):
			w.ThisWeek = append(w.ThisWeek, a)
		}
	}
	return w
}
