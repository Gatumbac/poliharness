package interaction

import (
	"context"
	"fmt"
	"github.com/Gatumbac/poliharness/internal/config"
	"github.com/Gatumbac/poliharness/internal/credentials"
	"github.com/Gatumbac/poliharness/internal/private"
	"github.com/Gatumbac/poliharness/internal/provider"
	"strings"
	"testing"
)

type testCatalog struct {
	models   []string
	err      error
	requests int
}

func (c *testCatalog) List(ctx context.Context, _ string) ([]string, error) {
	c.requests++
	return c.models, c.err
}

type testRejection int

func (e testRejection) Error() string   { return "synthetic rejection" }
func (e testRejection) HTTPStatus() int { return int(e) }

func TestCatalogRecovery(t *testing.T) {
	cat := new(testCatalog)
	reg, e := provider.NewRegistry(provider.Descriptor{Info: provider.Info{ID: "fixture", DisplayName: "Fixture", CredentialTarget: "Fixture", CredentialURL: "https://example.invalid/keys"}, BaseURL: "https://example.invalid", Catalog: cat, ValidateModelID: func(id string) bool { return id != "" }})
	if e != nil {
		t.Fatal(e)
	}
	c := Connections{service: provider.New(config.Settings{Dir: private.Dir(t.TempDir() + "/private"), ValidModel: reg.ValidModel}, new(credentials.MemoryStore), reg)}
	defer c.Cancel()
	begin := func() ([]string, error) {
		key := []byte("synthetic-marker")
		ids, e := c.Catalog(t.Context(), "fixture", key)
		for _, b := range key {
			if b != 0 {
				t.Fatal("retained key")
			}
		}
		return ids, e
	}
	for _, status := range []int{401, 403, 429, 503} {
		cat.err = testRejection(status)
		if _, err := begin(); err != provider.CatalogStatus(status) {
			t.Fatal(err)
		}
	}
	cat.err = nil
	if _, err := begin(); err != ErrEmpty {
		t.Fatal("empty catalog")
	}
	for _, id := range []string{"evil\x1b[2J", "synthetic-marker", "hidden\u202e"} {
		cat.models = []string{id}
		if _, err := begin(); err == nil {
			t.Fatal("accepted unsafe catalog")
		}
	}
	cat.models = nil
	for i := range 500 {
		cat.models = append(cat.models, fmt.Sprintf("id-%d-%s", i, strings.Repeat("x", 80)))
	}
	ids, e := begin()
	if e != nil || len(ids) != 500 {
		t.Fatal(e)
	}
	if err := c.Commit(t.Context(), "missing", false); err != provider.ErrUnavailableModel {
		t.Fatal(err)
	}
	if _, err := begin(); err != nil {
		t.Fatal(err)
	}
	if err := c.Commit(t.Context(), ids[499], false); err != nil {
		t.Fatal(err)
	}
	if a, e := c.Status(t.Context()); e != nil || !a.Memory || a.Model != ids[499] {
		t.Fatal("failed recovery")
	}
}
