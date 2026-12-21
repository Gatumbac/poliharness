package canvas

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	a "github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/credentials"
	"github.com/Gatumbac/poliharness/internal/interaction"
)

func TestSessionRestoreTLS(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer synthetic" {
			t.Error("unexpected authorization")
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v1/users/self":
			fmt.Fprint(w, `{"id":"42"}`)
		case "/api/v1/courses":
			w.WriteHeader(401)
		default:
			t.Error("unexpected request")
		}
	}))
	defer server.Close()
	ctx := t.Context()
	store := &credentials.AcademicMemoryStore{}
	_, err := store.Save(ctx, credentials.AcademicCredential{Source: a.ESPOL, AccountID: "42", Token: "synthetic"})
	if err != nil {
		t.Fatal(err)
	}
	s := interaction.NewAcademicSession(store, func(life context.Context, token string) (interaction.AcademicClient, a.Identity, error) {
		c, err := NewClient(life, token)
		if err != nil {
			return nil, a.Identity{}, err
		}
		c.origin = server.URL
		c.http.Transport = server.Client().Transport
		id, err := c.identify(life)
		return c, id, err
	})
	defer s.Close()
	if err := s.Restore(ctx); err != nil {
		t.Fatal(err)
	}
	access, err := s.Access()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := access.Source.ListCourses(ctx); !errors.Is(err, a.ErrExpired) {
		t.Fatal("expiration")
	}
	if status, _ := s.Status(ctx); status.State != interaction.Expired || status.Stored {
		t.Fatal("cleanup")
	}
}
