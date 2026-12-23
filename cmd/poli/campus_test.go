package main

import (
	"context"
	"os"
	"testing"
	"time"

	a "github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/demo"
	"github.com/Gatumbac/poliharness/internal/interaction"
)

type fixtureCampus struct {
	demo.Coursework
	label string
}

func (f fixtureCampus) ListCourses(ctx context.Context) ([]a.Course, error) {
	rows, err := f.Coursework.ListCourses(ctx)
	for i := range rows {
		rows[i].Name = f.label + " " + rows[i].Name
	}
	return rows, err
}

func (f fixtureCampus) Close() {}
func (f fixtureCampus) GetDetail(ctx context.Context, c, id string) (a.Detail, error) {
	task, err := f.GetAssignment(ctx, c, id)
	return a.Detail{Assignment: task, RubricStatus: "absent"}, err
}

func TestAcademicPTY(t *testing.T) {
	if len(os.Args) < 3 || os.Args[2] != "--" {
		t.Skip("PTY helper")
	}
	auth := func(ctx context.Context, token string) (interaction.AcademicClient, a.Identity, error) {
		id, label := "41", "ALPHA"
		if token == "synthetic-other" {
			id, label = "42", "BETA"
		} else if token != "synthetic-secret" {
			return nil, a.Identity{}, a.ErrExpired
		}
		return fixtureCampus{demo.NewCoursework(time.Now()), label}, a.Identity{Source: a.ESPOL, Account: id}, nil
	}
	os.Exit(dispatch(os.Args[3:], auth, nil))
}
