package canvas

import (
	"context"
	"encoding/json"
	a "github.com/Gatumbac/poliharness/internal/academic"
)

// Authenticate binds the client before publishing it to academic readers.
func Authenticate(lifetime context.Context, token string) (*Client, a.Identity, error) {
	c, err := NewClient(lifetime, token)
	if err != nil {
		return nil, a.Identity{}, err
	}
	return c.authenticate(lifetime)
}

func (c *Client) authenticate(lifetime context.Context) (*Client, a.Identity, error) {
	id, err := c.identify(lifetime)
	if err != nil {
		c.Close()
		return nil, a.Identity{}, err
	}
	return c, id, nil
}

func (c *Client) identify(ctx context.Context) (a.Identity, error) {
	raw, err := c.get(ctx, "/api/v1/users/self", nil)
	if err != nil {
		return a.Identity{}, err
	}
	var user struct {
		ID identifier `json:"id"`
	}
	if json.Unmarshal(raw, &user) != nil || user.ID == "" || user.ID[0] == '0' {
		return a.Identity{}, a.ErrUnavailable
	}
	c.account = string(user.ID)
	return a.Identity{Source: a.ESPOL, Account: c.account}, nil
}
