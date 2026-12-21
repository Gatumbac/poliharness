package config

import (
	"github.com/Gatumbac/poliharness/internal/private"
	"os"
	"testing"
)

func TestOnboarding(t *testing.T) {
	ctx := t.Context()
	path := t.TempDir() + "/p"
	d := private.Dir(path)
	if p, e := LoadOnboarding(ctx, d); e != nil || p.Completed {
		t.Fatal(e)
	}
	if _, e := os.Stat(path); !os.IsNotExist(e) {
		t.Fatal("created on read")
	}
	for _, source := range []string{"demo", ""} {
		if e := SaveOnboarding(ctx, d, source); e != nil {
			t.Fatal(e)
		}
		if p, e := LoadOnboarding(ctx, d); e != nil || !p.Completed || p.AcademicSource != source {
			t.Fatal(p, e)
		}
	}
	os.WriteFile(path+"/onboarding.json", []byte("{"), 0600)
	if SaveOnboarding(ctx, d, "") == nil {
		t.Fatal("overwrote invalid data")
	}
}

func TestAcademicPreference(t *testing.T) {
	ctx := t.Context()
	d := private.Dir(t.TempDir() + "/private")
	for _, completed := range []bool{false, true} {
		if completed && SaveOnboarding(ctx, d, "demo") != nil {
			t.Fatal("setup")
		}
		for _, connected := range []bool{true, false} {
			if err := SelectAcademicSource(ctx, d, connected); err != nil {
				t.Fatal(err)
			}
			p, err := LoadOnboarding(ctx, d)
			if err != nil || p.Completed != completed || (p.AcademicSource == "canvas-espol") != connected {
				t.Fatal("preference", p, err)
			}
		}
	}
}

func TestConcurrentOnboarding(t *testing.T) {
	d := private.Dir(t.TempDir() + "/config")
	ctx := t.Context()
	if err := SelectAcademicSource(ctx, d, true); err != nil {
		t.Fatal(err)
	}
	if SaveOnboarding(ctx, d, "demo", "") == nil {
		t.Fatal("overwrote another process")
	}
	p, e := LoadOnboarding(ctx, d)
	if e != nil || p.Completed || p.AcademicSource != "canvas-espol" {
		t.Fatal(p, e)
	}
}
