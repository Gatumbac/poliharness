package config

import (
	"context"
	"github.com/Gatumbac/poliharness/internal/private"
	"os"
)

type Onboarding struct {
	Version        int    `json:"version"`
	Completed      bool   `json:"completed"`
	AcademicSource string `json:"academicSource"`
}

func readOnboarding(r *os.Root) (p Onboarding, e error) {
	e = private.Read(r, "onboarding.json", &p)
	if e == nil && (p.Version != 1 || p.AcademicSource != "" && p.AcademicSource != "demo" && p.AcademicSource != "canvas-espol") {
		e = private.ErrUnsafe
	}
	return
}
func LoadOnboarding(ctx context.Context, d private.Dir) (p Onboarding, e error) {
	e = d.With(ctx, false, func(r *os.Root) error { var err error; p, err = readOnboarding(r); return err })
	if e == os.ErrNotExist {
		return Onboarding{}, nil
	}
	if e != nil {
		return Onboarding{}, e
	}
	return
}
func SaveOnboarding(ctx context.Context, d private.Dir, source string, observed ...string) error {
	if source != "" && source != "demo" && source != "canvas-espol" {
		return private.ErrUnsafe
	}
	return d.With(ctx, true, func(r *os.Root) error {
		p, e := readOnboarding(r)
		if e != nil && e != os.ErrNotExist {
			return e
		}
		if len(observed) > 0 && observed[0] != p.AcademicSource {
			return private.ErrUnsafe
		}
		return private.Write(ctx, r, "onboarding.json", Onboarding{1, true, source})
	})
}

// SelectAcademicSource changes only the academic preference, preserving onboarding progress.
func SelectAcademicSource(ctx context.Context, d private.Dir, connected bool) error {
	return d.With(ctx, true, func(r *os.Root) error {
		p, err := readOnboarding(r)
		if err != nil && err != os.ErrNotExist {
			return err
		}
		if connected {
			p.Version = 1
			p.AcademicSource = "canvas-espol"
		} else if p.AcademicSource == "canvas-espol" {
			p.AcademicSource = ""
		} else {
			return nil
		}
		return private.Write(ctx, r, "onboarding.json", p)
	})
}
