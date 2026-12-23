package tui

import (
	"os"
	"strings"
	"testing"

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
