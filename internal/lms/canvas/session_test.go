package canvas

import (
	"context"
	"errors"
	"fmt"
	"github.com/Gatumbac/poliharness/internal/private"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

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
	s := interaction.NewAcademicSession(store, tlsAuthenticator(server))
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

func tlsAuthenticator(server *httptest.Server) interaction.AcademicAuthenticator {
	return func(life context.Context, token string) (interaction.AcademicClient, a.Identity, error) {
		c, err := NewClient(life, token)
		if err != nil {
			return nil, a.Identity{}, err
		}
		c.origin = server.URL
		c.http.Transport = server.Client().Transport
		id, err := c.identify(life)
		return c, id, err
	}
}

func TestOfflineAcademicJourney(t *testing.T) {
	raw, err := os.ReadFile("testdata/rubrics/detail.json")
	if err != nil {
		t.Fatal(err)
	}
	var revision atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer fixture-")
		if r.Method != "GET" || (id != "41" && id != "42") {
			t.Error("unexpected request")
			w.WriteHeader(403)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		version := revision.Load()
		if version < 0 {
			w.WriteHeader(401)
			return
		}
		name := fmt.Sprintf("essay-%s-%d", id, version)
		switch r.URL.Path {
		case "/api/v1/users/self":
			fmt.Fprintf(w, `{"id":%s}`, id)
		case route:
			fmt.Fprintf(w, `[{"id":1,"name":"course-%s"}]`, id)
		case assignments("1"):
			fmt.Fprintf(w, `[{"id":2,"course_id":1,"name":"%s","due_at":"2026-12-21T12:00:00Z","submission":{"user_id":%s,"assignment_id":2,"workflow_state":"unsubmitted"}}]`, name, id)
		case assignments("1") + "/2":
			fmt.Fprint(w, strings.Replace(string(raw), "Ensayo", name, 1))
		default:
			t.Error("unexpected route")
			w.WriteHeader(404)
		}
	}))
	defer server.Close()
	ctx := t.Context()
	store := credentials.AcademicFileStore{Dir: private.Dir(t.TempDir() + "/private")}
	session := func() *interaction.AcademicSession {
		s := interaction.NewAcademicSession(store, tlsAuthenticator(server))
		t.Cleanup(s.Close)
		return s
	}
	now := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)
	for i, id := range []string{"41", "41", "42"} {
		revision.Store(0)
		first := session()
		g, err := first.BeginLogin(ctx, []byte("fixture-"+id))
		if err != nil || first.CommitLogin(ctx, g, true) != nil {
			t.Fatal("save")
		}
		first.Close()
		s := session()
		if err := s.Restore(ctx); err != nil {
			t.Fatal(err)
		}
		access, err := s.Access()
		if err != nil || access.Identity.Account != id {
			t.Fatal("identity")
		}
		service := a.New(access.Source, now)
		for v := range 2 {
			revision.Store(int32(v))
			want := fmt.Sprintf("essay-%s-%d", id, v)
			o, err := service.Overview(ctx)
			if err != nil || len(o.Courses) != 1 || o.Courses[0].Name != "course-"+id || len(o.Tasks) != 1 || o.Tasks[0].Title != want || o.Pending != 1 || len(o.Week.ThisWeek) != 1 {
				t.Fatal("overview", err)
			}
			detail, err := service.Task(ctx, "1", "2")
			if err != nil || detail.Title != want || detail.Rubric == nil || len(detail.Rubric.Criteria) != 2 {
				t.Fatal("detail", err)
			}
		}
		if i == 0 {
			revision.Store(-1)
			if _, err := service.Overview(ctx); !errors.Is(err, a.ErrExpired) {
				t.Fatal("expiration", err)
			}
		} else if err := s.Logout(ctx); err != nil {
			t.Fatal(err)
		}
		if _, err := store.Load(ctx); !errors.Is(err, os.ErrNotExist) || access.Lifetime.Err() == nil {
			t.Fatal("cleanup")
		}
	}
}
