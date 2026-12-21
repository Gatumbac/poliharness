package config

import (
	"context"
	"errors"
	"os"

	"github.com/Gatumbac/poliharness/internal/private"
)

type Acceptance struct {
	Version int    `json:"version"`
	Terms   string `json:"termsVersion"`
	Privacy string `json:"privacyVersion"`
}

func readAcceptance(root *os.Root) (a Acceptance, err error) {
	err = private.Read(root, "acceptance.json", &a)
	if err == nil && (a.Version != 1 || a.Terms == "" || a.Privacy == "") {
		err = private.ErrUnsafe
	}
	return
}

func LoadAcceptance(ctx context.Context, d private.Dir) (a Acceptance, err error) {
	err = d.With(ctx, false, func(root *os.Root) error {
		var e error
		a, e = readAcceptance(root)
		return e
	})
	if errors.Is(err, os.ErrNotExist) {
		return Acceptance{}, nil
	}
	return
}

func SaveAcceptance(ctx context.Context, d private.Dir, a Acceptance) error {
	return d.With(ctx, true, func(root *os.Root) error {
		if _, err := readAcceptance(root); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return private.Write(ctx, root, "acceptance.json", a)
	})
}
