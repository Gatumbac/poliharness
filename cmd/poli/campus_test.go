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

type fixtureCampus struct{ demo.Coursework }

func (f fixtureCampus) Close() {}
func (f fixtureCampus) GetDetail(ctx context.Context, c, id string) (a.Detail, error) {
	task, err := f.GetAssignment(ctx, c, id)
	return a.Detail{Assignment: task, RubricStatus: "absent"}, err
}

func TestAcademicPTY(t *testing.T) {
	if len(os.Args) < 4 || os.Args[2] != "--" {
		t.Skip("PTY helper")
	}
	auth := func(ctx context.Context, token string) (interaction.AcademicClient, a.Identity, error) {
		if token != "synthetic-secret" {
			return nil, a.Identity{}, a.ErrExpired
		}
		return fixtureCampus{demo.NewCoursework(time.Now())}, a.Identity{Source: a.ESPOL, Account: "42"}, nil
	}
	os.Exit(runWithCampus(context.Background(), os.Args[3:], auth))
}
