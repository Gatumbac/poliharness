package tui

import (
	tea "charm.land/bubbletea/v2"
	"context"
	"fmt"
	"github.com/Gatumbac/poliharness/internal/config"
	"github.com/Gatumbac/poliharness/internal/credentials"
	"github.com/Gatumbac/poliharness/internal/demo"
	"github.com/Gatumbac/poliharness/internal/interaction"
	"github.com/Gatumbac/poliharness/internal/private"
	"github.com/Gatumbac/poliharness/internal/provider"
	"net/http"
	"os"
	"strings"
	"sync"
	"testing"
)

type sampleCatalog struct{}

func (sampleCatalog) List(ctx context.Context, k string) ([]string, error) {
	if k != "sample-token" {
		return nil, provider.ErrCatalog
	}
	return []string{"alpha", "alpha", "beta", "gamma", "delta", "epsilon"}, nil
}
func fakeConnections() *interaction.Connections {
	directory := func() (private.Dir, error) { return private.Dir(os.Getenv("XDG_CONFIG_HOME") + "/poliharness"), nil }
	return &interaction.Connections{Directory: directory, New: func() (*provider.Service, error) {
		d, e := directory()
		if e != nil {
			return nil, e
		}
		var entries []provider.Descriptor
		for i := 1; i <= 4; i++ {
			id := fmt.Sprintf("fake%d", i)
			entries = append(entries, provider.Descriptor{Info: provider.Info{ID: id, DisplayName: id, CredentialURL: "https://example.invalid/key", CredentialTarget: id}, BaseURL: "https://example.invalid", Catalog: sampleCatalog{}, ValidateModelID: func(s string) bool { return s != "" }})
		}
		r, e := provider.NewRegistry(entries...)
		if e != nil {
			return nil, e
		}
		return provider.New(config.Settings{Dir: d, ValidModel: r.ValidModel}, credentials.FileStore{Dir: d}, r), nil
	}}
}

// Invoked only by the offline PTY harness in the compiled Go test binary.
func TestFakeTerminal(t *testing.T) {
	mode := os.Getenv("POLI_FAKE_TERMINAL")
	if mode != "" {
		http.DefaultTransport = fakeTransport{}
	}
	if mode == "" {
		t.Skip()
	}
	if os.Getenv("XDG_CONFIG_HOME") == "" {
		t.Fatal("missing test directory")
	}
	if mode == "wheel" {
		m := chatModel(t, new(chatProvider))
		m.chat.record(messageUser, "Question")
		m.chat.record(messageReply, strings.Repeat("Line\n", 20)+"Wheel reached\n"+strings.Repeat("Line\n", 59))
		if _, err := tea.NewProgram(*m, tea.WithInput(os.Stdin), tea.WithOutput(os.Stdout)).Run(); err != nil {
			t.Fatal(err)
		}
		return
	}
	var err error
	if mode == "plain" {
		err = RunPlainPanel(t.Context(), os.Stdin, os.Stdout, demo.New, terminalConnections(), reviewPanel())
	} else {
		err = Run(t.Context(), os.Stdin, os.Stdout, true, "dev", demo.New, terminalConnections(), reviewPanel())
	}
	if err != nil {
		t.Fatal(err)
	}
}
func TestConnections(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", root)
	t.Setenv("HOME", root)
	newModel := func() model {
		m := model{ctx: t.Context(), workers: new(sync.WaitGroup), width: 80, height: 24, version: "dev"}
		m.startSettings(fakeConnections())
		return m
	}
	m := newModel()
	if _, err := m.service.Status(t.Context()); err != nil {
		t.Fatal(err)
	}
	pick := func(i int) { t.Helper(); m.focus = i; m.syncAction(m.page().choices[i].target) }
	check := func(name string) {
		t.Helper()
		path := "testdata/golden/account-" + name + ".txt"
		text := m.View().Content + "\n"
		if strings.Contains(text, "sample-token") {
			t.Fatal("secret in view")
		}
		if os.Getenv("UPDATE_POLI_GOLDEN") == "1" {
			if e := os.WriteFile(path, []byte(text), 0644); e != nil {
				t.Fatal(e)
			}
		}
		if b, e := os.ReadFile(path); e != nil || string(b) != text {
			t.Fatal(name, text)
		}
	}
	pick(0)
	check("setup")
	pick(0)
	check("academic")
	pick(0)
	pick(1)
	check("providers")
	pick(3)
	check("empty")
	m.secret.add("sample-token")
	check("masked")
	m.syncAction(catalog)
	check("models")
	if len(m.models) != 5 {
		t.Fatal("duplicates")
	}
	m.edit(tea.KeyPressMsg{Text: "EPS"})
	check("filter")
	pick(0)
	check("storage")
	pick(1)
	check("warning")
	pick(1)
	check("success")
	pick(0)
	pick(2)
	m = newModel()
	if m.screen != local || !m.account.Present || m.account.Model != "epsilon" || m.saved != "demo" {
		t.Fatal("missing saved configuration")
	}
	pick(2)
	pick(1)
	check("manage")
	pick(0)
	check("current")
	pick(1)
	pick(2)
	if m.account.Model != "gamma" {
		t.Fatal("model selection")
	}
	check("changed")
	pick(0)
	pick(1)
	pick(2)
	m.secret.add("sample-token")
	m.syncAction(catalog)
	pick(0)
	pick(0)
	if !m.account.Memory {
		t.Fatal("expected overlay")
	}
	pick(0)
	pick(1)
	pick(3)
	check("temporary")
	pick(1)
	if m.account.Memory || !m.account.Present || m.account.Model != "gamma" {
		t.Fatal("lost saved account")
	}
	pick(0)
	pick(1)
	pick(3)
	check("logout")
	pick(1)
	if m.account.Present {
		t.Fatal("retained key")
	}
}
func TestSecret(t *testing.T) {
	for _, v := range []string{"bad\nkey", "bad\x1b", strings.Repeat("a", 4097)} {
		s := new(secretInput)
		s.add(v)
		if !s.invalid || s.n != 0 {
			t.Fatal("accepted invalid input")
		}
	}
}

func TestInterruptedLogin(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", root)
	m := model{ctx: t.Context(), workers: new(sync.WaitGroup), width: 80, height: 24}
	m.startSettings(fakeConnections())
	defer m.workers.Wait()
	m.syncAction(setup)
	m.syncAction(manage)
	m.syncAction(keyEntry)
	m.secret.add("sample-token")
	cmd := m.route(catalog)
	next, duplicate := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if duplicate != nil {
		t.Fatal("duplicate submission")
	}
	next, _ = next.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	m = next.(model)
	result := cmd().(accountResult)
	m.applyAccount(result)
	if m.screen != failed || m.secret.n != 0 || m.account.Present {
		t.Fatal("accepted cancelled login")
	}
	m.syncAction(setup)
	m.applyAccount(result)
	if m.screen != setup {
		t.Fatal("late reply")
	}
	if entries, err := os.ReadDir(root); err != nil || len(entries) > 0 {
		t.Fatal("wrote configuration")
	}
}
func TestSkippedOnboarding(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", root)
	m := model{ctx: t.Context(), workers: new(sync.WaitGroup)}
	m.startSettings(fakeConnections())
	m.syncAction(local)
	reopened := model{ctx: t.Context()}
	reopened.startSettings(fakeConnections())
	if reopened.screen != local || reopened.saved != "" || reopened.account.Present {
		t.Fatal("skip was not remembered")
	}
}

func TestCatalogFocusAndEmptyFilter(t *testing.T) {
	m := chatModel(t, new(chatProvider))
	m.screen = catalog
	m.selected = m.account.Active
	m.models = []string{"alpha", "beta", "gamma", "delta", "eta", "theta", "zeta", "kappa", "omega"}
	m.focus = 1
	for _, size := range [][2]int{{120, 40}, {80, 24}, {40, 16}, {32, 12}, {20, 10}} {
		m.width, m.height = size[0], size[1]
		m.filter = ""
		view := m.View().Content
		if !strings.Contains(view, "alpha  ✓ Actual") || !strings.Contains(view, "› beta") {
			t.Fatal(view)
		}
		pos := func(s string) int { head, _, _ := strings.Cut(s, "▏"); return strings.Count(head, "\n") }
		m.filter = "xyz"
		m.focus = 0
		empty := m.View().Content
		if strings.Contains(empty, "› Volver") || strings.Contains(empty, "✓ Actual") || pos(view) != pos(empty) || strings.Count(empty, "\n") >= m.height {
			t.Fatal(size, view, empty)
		}
		updated, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
		if cmd != nil || updated.(model).screen != catalog || updated.(model).filter != "xyz" {
			t.Fatal("Enter left empty filter")
		}
		m.filter = "beta"
		if strings.Contains(m.View().Content, "✓ Actual") {
			t.Fatal("wrong current model")
		}
		m.focus = 1
	}
	m.filter = ""
	m.selected.ID = "other"
	if strings.Contains(m.View().Content, "✓ Actual") {
		t.Fatal("wrong provider")
	}
}
