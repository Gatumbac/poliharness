package tui

import (
	"os"
	"strings"
	"testing"

	a "github.com/Gatumbac/poliharness/internal/academic"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
)

func TestFullscreenHome(t *testing.T) {
	m := chatModel(t, new(chatProvider))
	defer m.endChat()
	m.workingFolder = folderLabel("/private/Proyecto 中文 "+strings.Repeat("x", 110), nil)
	for _, p := range []palette{{}, light, dark} {
		m.theme = theme{known: p != (palette{}), colors: p, profile: colorprofile.TrueColor, isDark: p == dark}
		for _, size := range [][2]int{{120, 40}, {100, 30}, {80, 24}, {60, 20}, {40, 16}, {32, 12}, {120, 40}} {
			m.width, m.height = size[0], size[1]
			v := m.View()
			if m.height >= 20 && !strings.HasPrefix(ansi.Strip(v.Content), "\n") {
				t.Fatal("missing top margin")
			}
			s := ansi.Strip(v.Content)
			rows := strings.Split(s, "\n")
			if !v.AltScreen || len(rows) != m.height || !strings.Contains(rows[1+m.topMargin()], "Carpeta: Proyecto") || strings.Contains(s, "private") || !strings.Contains(s, "Escribe un mensaje…") {
				t.Fatalf("%v %q", size, s)
			}
			for _, row := range rows {
				if ansi.StringWidth(row) > m.width {
					t.Fatal(size, row)
				}
			}
			if m.height == 40 && !strings.Contains(s, headline) {
				t.Fatal("missing welcome")
			}
			m.chat.menu = true
			if !strings.Contains(ansi.Strip(m.View().Content), "Carpeta: Proyecto") {
				t.Fatal("menu folder")
			}
			m.chat.menu = false
		}
	}
	m.chat.record(messageUser, "Pregunta")
	if s := m.View().Content; strings.Contains(s, headline) || !strings.Contains(s, "Proyecto") {
		t.Fatal("conversation header")
	}
}
func TestLaunchFolderLabel(t *testing.T) {
	t.Setenv("HOME", "/home/student")
	for dir, want := range map[string]string{"/home/student": "~", "/home/student/code/CIAP/poliharness": "~/code/CIAP/poliharness", "/home/student2/private/demo": "demo"} {
		if got := folderLabel(dir, nil); got != "Carpeta: "+want {
			t.Fatal(got)
		}
	}
	if folderLabel("", os.ErrPermission) != "Carpeta no disponible" || folderLabel("/", nil) != "Carpeta no disponible" || folderLabel("/parent/child\x1b\nname", nil) != "Carpeta: child  name" {
		t.Fatal("unsafe folder label")
	}
}

func TestCampusStartupKeepsHome(t *testing.T) {
	m := chatModel(t, new(chatProvider))
	defer m.endChat()
	m.workingFolder = "Carpeta: ~/proyecto"
	m.saved = a.ESPOL
	m.width, m.height = 120, 40
	m.startup, m.busy, m.task = true, true, restoreCampus
	check := func(status string) []int {
		t.Helper()
		view := m.View()
		s := ansi.Strip(view.Content)
		if !view.AltScreen || len(strings.Split(s, "\n")) != m.height || !strings.Contains(s, status) {
			t.Fatalf("missing %s: %q", status, s)
		}
		var rows []int
		for _, label := range []string{"PoliHarness", m.workingFolder, headline, "Tu semana", "Escribe un mensaje…", "Fake / alpha"} {
			i := strings.Index(s, label)
			if i < 0 {
				t.Fatalf("missing %s: %q", label, s)
			}
			rows = append(rows, strings.Count(s[:i], "\n"))
		}
		return rows
	}
	first := check("Comprobando")
	if m.writing() {
		t.Fatal("chat enabled during restoration")
	}
	m.busy, m.startup, m.task = false, false, 0
	m.snap = m.data.Load(t.Context(), true)
	m.data.Identity = a.Identity{Source: a.ESPOL, Account: "42"}
	m.data.Origin = a.ESPOLOrigin
	m.lifetime = t.Context()
	m.loading = true
	second := check("Consultando")
	if m.writing() {
		t.Fatal("chat enabled during fetch")
	}
	m.loading, m.loaded = false, true
	ready := check("Materias:")
	for i := range first {
		if first[i] != second[i] || second[i] != ready[i] {
			t.Fatalf("home moved: %v %v %v", first, second, ready)
		}
	}
}

func TestGlobalMarginOnResize(t *testing.T) {
	m := chatModel(t, new(chatProvider))
	defer m.endChat()
	m.secret = new(secretInput)
	for _, target := range []screen{local, setup, tokenEntry, keyEntry, catalog, policies, termsPage, privacyPage} {
		m.screen = target
		for _, height := range []int{36, 20, 19, 20, 36} {
			m.height = height
			s := ansi.Strip(m.View().Content)
			rows := strings.Split(s, "\n")
			if len(rows) > height || (rows[0] == "") != (height >= 20) || (height >= 20 && (len(rows) < 2 || rows[1] == "")) {
				t.Fatalf("screen %v at %d rows: %q", target, height, s)
			}
			if target == tokenEntry && (!strings.Contains(s, "Esc") || !strings.Contains(s, "❯")) {
				t.Fatalf("missing token controls: %q", s)
			}
		}
	}
}
