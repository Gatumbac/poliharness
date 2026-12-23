package tui

import (
	"context"
	a "github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/credentials"
	"github.com/Gatumbac/poliharness/internal/interaction"
	"github.com/Gatumbac/poliharness/internal/workspace"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func terminalConnections() *interaction.Connections {
	c := fakeConnections()
	if mode := os.Getenv("POLI_FAKE_CAMPUS"); mode != "" && mode != "0" {
		injectCampus(c)
	}
	return c
}
func injectCampus(c *interaction.Connections) {
	d, _ := c.Directory()
	c.CampusPanel = func(access interaction.AcademicAccess) interaction.Coursework {
		d := panelData()
		d.Identity = access.Identity
		root := os.Getenv("XDG_CONFIG_HOME") + "/work"
		if _, err := os.Stat(root); err == nil {
			links := new(fixtureLinks)
			d.Workspace = func() (*workspace.Service, error) {
				w, err := workspace.New(links, root, access.Identity.Source, access.Identity.Account)
				if err == nil {
					if _, e := os.Stat(root + "/linked.md"); e == nil {
						err = w.Link(context.Background(), "research", "proposal-01", []string{"linked.md"}, false)
					}
				}
				return w, err
			}
		}
		d.Origin = a.ESPOLOrigin
		d.Source = func(time.Time) a.Source { return access.Source }
		return d
	}
	c.Campus = interaction.NewAcademicSession(credentials.AcademicFileStore{Dir: d}, func(ctx context.Context, token string) (interaction.AcademicClient, a.Identity, error) {
		id := a.Identity{Source: a.ESPOL, Account: "42"}
		switch token {
		case "foreign":
			id.Account = "43"
		case "offline":
			return nil, id, a.ErrUnavailable
		case "wait":
			<-ctx.Done()
			return nil, id, ctx.Err()
		case "sample-token":
		default:
			return nil, id, a.ErrExpired
		}
		mode := os.Getenv("POLI_FAKE_CAMPUS")
		return &journeyClient{panelClient: &panelClient{Source: panelData().Source(panelData().Now()), blocked: mode == "blocked"}, mode: mode}, id, nil
	})
}
func TestCampusOnboarding(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	launch := func() *model {
		c := fakeConnections()
		injectCampus(c)
		t.Cleanup(c.Campus.Close)
		m := &model{ctx: t.Context(), workers: new(sync.WaitGroup)}
		m.startSettings(c)
		if cmd := m.startCampus(); cmd != nil {
			m.applyCampus(cmd().(campusResult))
		}
		return m
	}
	m := launch()
	login := func(token string) {
		m.syncAction(academic)
		m.syncAction(tokenEntry)
		for _, text := range []string{interaction.TokenGuide, "solo lectura", "directamente desde tu equipo", "No lo envía a servidores de PoliHarness ni a proveedores de IA"} {
			if !strings.Contains(m.page().body, text) {
				t.Fatal("missing token instructions", text)
			}
		}
		m.secret.add(token)
		m.syncAction(verifyToken)
		if m.secret.n != 0 || strings.Contains(m.page().body, token) {
			t.Fatal("secret retained")
		}
	}
	login("sample-token")
	choices := m.page().choices
	if len(choices) != 3 || choices[0].target != keepToken || choices[1].target != tokenConsent || choices[2].target != academic {
		t.Fatal("temporary access must be first and local storage must require confirmation")
	}
	m.syncAction(tokenConsent)
	m.syncAction(previous)
	m.syncAction(previous)
	if m.attempt != 0 || m.connected() {
		t.Fatal("abandoned candidate")
	}
	login("sample-token")
	m.syncAction(keepToken)
	if !m.connected() || m.campusStatus.Stored || m.screen != setup {
		t.Fatal("temporary")
	}
	for _, token := range []string{"foreign", "invalid", "offline"} {
		login(token)
		if !m.connected() || !strings.Contains(m.message, "conserva") {
			t.Fatal("replacement", m.message)
		}
	}
	login("sample-token")
	m.syncAction(tokenConsent)
	m.syncAction(saveToken)
	if !m.campusStatus.Stored || m.saved != a.ESPOL || m.completed {
		t.Fatal("persistent")
	}
	m.session.Close()
	m = launch()
	if !m.connected() || m.completed {
		t.Fatal("startup")
	}
	m.syncAction(local)
	if !m.completed || m.saved != a.ESPOL {
		t.Fatal("skip")
	}
	m.syncAction(academic)
	m.syncAction(campusLogout)
	m.syncAction(previous)
	if !m.connected() {
		t.Fatal("canceled logout")
	}
	m.syncAction(campusLogout)
	m.syncAction(forgetToken)
	if m.connected() || m.campusStatus.Stored || m.saved != "" {
		t.Fatal("logout")
	}
	m = launch()
	if !m.completed || m.saved != "" {
		t.Fatal("progress")
	}
}

func TestCampusRecovery(t *testing.T) {
	for _, token := range []string{"offline", "invalid", "wait", "sample-token"} {
		t.Run(token, func(t *testing.T) {
			t.Setenv("XDG_CONFIG_HOME", t.TempDir())
			c := fakeConnections()
			injectCampus(c)
			defer c.Campus.Close()
			d, _ := c.Directory()
			store := credentials.AcademicFileStore{Dir: d}
			if _, e := store.Save(t.Context(), credentials.AcademicCredential{AccountID: "42", Source: a.ESPOL, Token: token}); e != nil {
				t.Fatal(e)
			}
			if e := c.Complete(t.Context(), a.ESPOL, ""); e != nil {
				t.Fatal(e)
			}
			m := model{ctx: t.Context(), workers: new(sync.WaitGroup)}
			m.startSettings(c)
			m.useCoursework(panelData())
			cmd := m.startCampus()
			if cmd == nil {
				t.Fatal("missing restoration")
			}
			if token == "wait" {
				m.cancel()
			}
			m.applyCampus(cmd().(campusResult))
			if m.saved != a.ESPOL || m.active() || m.loaded || m.connected() != (token == "sample-token") || m.campusStatus.Stored != (token != "invalid") {
				t.Fatal("restoration")
			}
			if token == "invalid" && m.campusStatus.State != interaction.Expired {
				t.Fatal("expiry")
			}
			m.syncAction(academic)
			for _, item := range m.page().choices {
				if strings.Contains(item.label, "demostración") {
					t.Fatal("unexpected preview")
				}
			}
		})
	}
}

type journeyClient struct {
	*panelClient
	mode  string
	reads atomic.Int32
}

func (c *journeyClient) ListCourses(ctx context.Context) ([]a.Course, error) {
	n := c.reads.Add(1)
	if n == 2 {
		switch c.mode {
		case "outage":
			return nil, a.ErrUnavailable
		case "expire":
			return nil, a.ErrExpired
		}
	}
	rows, err := c.panelClient.ListCourses(ctx)
	if n >= 3 && err == nil {
		for i := range rows {
			rows[i].Name = "Actualizada " + rows[i].Name
		}
	}
	return rows, err
}
func (c *journeyClient) GetDetail(ctx context.Context, course, id string) (a.Detail, error) {
	return a.New(c.Source, panelData().Now()).Task(ctx, course, id)
}
