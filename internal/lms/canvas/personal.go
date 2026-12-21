//go:build acceptance

package canvas

import (
	"context"

	a "github.com/Gatumbac/poliharness/internal/academic"
)

func AuthenticatePersonal(ctx context.Context, token string) (*Client, a.Identity, error) {
	c, err := newClient(ctx, token, true)
	if err != nil {
		return nil, a.Identity{}, err
	}
	return c.authenticate(ctx)
}
