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
	if e == nil && (p.Version != 1 || p.AcademicSource != "" && p.AcademicSource != "demo") {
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
func SaveOnboarding(ctx context.Context, d private.Dir, source string) error {
	if source != "" && source != "demo" {
		return private.ErrUnsafe
	}
	return d.With(ctx, true, func(r *os.Root) error {
		if _, e := readOnboarding(r); e != nil && e != os.ErrNotExist {
			return e
		}
		return private.Write(ctx, r, "onboarding.json", Onboarding{1, true, source})
	})
}
