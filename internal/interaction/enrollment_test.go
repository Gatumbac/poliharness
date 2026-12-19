package interaction

import (
	"github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/consent"
	"github.com/Gatumbac/poliharness/internal/workspace"
	"testing"
)

func TestAcademicGeneration(t *testing.T) {
	var c AcademicConnection
	id := academic.Identity{Source: academic.ESPOL, Account: "42"}
	first, g := c.Begin(t.Context())
	if c.State() != Connecting || !c.Connect(g, id, academic.ESPOLOrigin) {
		t.Fatal("login")
	}
	scope := consent.Scope{Mode: consent.Academic, Task: workspace.Key{Source: id.Source, Account: id.Account, Course: "1", Assignment: "1"}, Target: consent.Target{Provider: "fixture", Model: "test", Endpoint: "https://example.org"}}
	grant, err := consent.Authorize(first, scope, func(consent.Scope) bool { return true })
	if err != nil {
		t.Fatal(err)
	}
	defer grant.Revoke()
	next, n := c.Begin(t.Context())
	id.Account = "43"
	if first.Err() == nil || c.Connect(g, id, academic.ESPOLOrigin) || !c.Connect(n, id, academic.ESPOLOrigin) || c.Expire(g) {
		t.Fatal("stale generation")
	}
	if _, _, e := grant.Bind(next, scope); e == nil {
		t.Fatal("grant survived replacement")
	}
	if !c.Expire(n) || next.Err() == nil || c.State() != Expired || c.identity.Account != "" {
		t.Fatal("expiry")
	}
	c.Disconnect()
	c.Disconnect()
	if c.State() != Disconnected {
		t.Fatal("logout")
	}
}
