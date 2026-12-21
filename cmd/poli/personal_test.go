//go:build acceptance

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

func TestPersonalPTY(t *testing.T) {
	if len(os.Args) < 3 || os.Args[2] != "--" {
		t.Skip("PTY helper")
	}
	os.Exit(personalCommand(os.Args[3:], func(ctx context.Context, token string) (interaction.AcademicClient, a.Identity, error) {
		if token != "synthetic-secret" {
			return nil, a.Identity{}, a.ErrExpired
		}
		return fixtureCampus{demo.NewCoursework(time.Now()), "ALPHA"}, a.Identity{Source: a.ESPOL, Account: "41"}, nil
	}))
}

func TestPersonalRejectsOtherCommands(t *testing.T) {
	for _, args := range [][]string{nil, {"review"}, {"auth", "login"}, {"campus-check", "synthetic"}} {
		if personalCommand(args, nil) != 2 {
			t.Fatal("unexpected command")
		}
	}
}
