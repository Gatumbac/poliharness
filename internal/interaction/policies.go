package interaction

import (
	"context"
	_ "embed"

	"github.com/Gatumbac/poliharness/internal/config"
	"github.com/Gatumbac/poliharness/internal/private"
)

//go:embed terms.txt
var terms string

//go:embed privacy.txt
var privacy string

func versions() config.Acceptance { return config.Acceptance{Version: 1, Terms: "0.3", Privacy: "0.4"} }
func Terms() string               { return "Términos de uso · Borrador " + versions().Terms + "\n\n" + terms }
func Privacy() string {
	return "Política de privacidad · Borrador " + versions().Privacy + "\n\n" + privacy
}

func Accepted(ctx context.Context) (bool, error) {
	d, err := private.New()
	if err != nil {
		return false, err
	}
	a, err := config.LoadAcceptance(ctx, d)
	return a == versions() && err == nil, err
}

func Accept(ctx context.Context) error {
	d, err := private.New()
	if err != nil {
		return err
	}
	return config.SaveAcceptance(ctx, d, versions())
}
