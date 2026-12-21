package config

import (
	"context"
	"os"
	"testing"

	"github.com/Gatumbac/poliharness/internal/private"
)

func TestAcceptance(t *testing.T) {
	ctx := t.Context()
	d := private.Dir(t.TempDir() + "/private")
	path := string(d) + "/acceptance.json"
	if got, err := LoadAcceptance(ctx, d); err != nil || got != (Acceptance{}) {
		t.Fatal(got, err)
	}
	if err := SaveOnboarding(ctx, d, "demo"); err != nil {
		t.Fatal(err)
	}
	a := Acceptance{1, "0.2", "0.2"}
	if err := SaveAcceptance(ctx, d, a); err != nil {
		t.Fatal(err)
	}
	if got, err := LoadAcceptance(ctx, d); err != nil || got != a {
		t.Fatal(got, err)
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0600 {
		t.Fatal(info, err)
	}
	cancelCtx, cancel := context.WithCancel(ctx)
	cancel()
	if SaveAcceptance(cancelCtx, d, a) == nil {
		t.Fatal("saved after cancellation")
	}
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	if SaveAcceptance(ctx, d, a) == nil {
		t.Fatal("overwrote unsafe record")
	}
	if err := os.Chmod(path, 0600); err != nil {
		t.Fatal(err)
	}
	for _, raw := range []string{"{", "null", `{"version":2,"termsVersion":"0.2","privacyVersion":"0.2"}`} {
		if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadAcceptance(ctx, d); err == nil || SaveAcceptance(ctx, d, a) == nil {
			t.Fatal("accepted invalid record")
		}
	}
	if p, err := LoadOnboarding(ctx, d); err != nil || !p.Completed || p.AcademicSource != "demo" {
		t.Fatal(p, err)
	}
}
