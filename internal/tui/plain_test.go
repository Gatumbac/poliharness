package tui

import (
	"context"
	"io"
	"os"
	"strings"
	"testing"
	"time"
)

func TestPlain(t *testing.T) {
	for _, end := range []string{"", "/exit", "/quit"} {
		var out strings.Builder
		err := plain(t.Context(), strings.NewReader("\nsecret-marker\x1b\n"+strings.Repeat("x", 9000)+"/quit\n/help\n"+end), &out)
		s := out.String()
		if err != nil || strings.Contains(s, "secret-marker") || strings.Contains(s, "\x1b") || strings.Count(s, "4096") != 1 || !strings.Contains(s, "/quit") {
			t.Fatal("invalid plain output")
		}
	}
}
func TestPlainCancel(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	pr, pw := io.Pipe()
	defer pr.Close()
	defer pw.Close()
	go func() { done <- RunPlain(ctx, r, pw) }()
	if _, err = pr.Read(make([]byte, 512)); err != nil {
		t.Fatal(err)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("blocked reader")
	}
}

func TestPlainWalk(t *testing.T) {
	var out strings.Builder
	if err := plain(t.Context(), strings.NewReader("2\n1\n/back\n/home\n2\n1\n/demo\n/exit\n"), &out); err != nil {
		t.Fatal(err)
	}
	s := out.String()
	if !strings.Contains(s, "poli courses") || strings.Contains(s, "cronograma") || !strings.Contains(s, "Comando desconocido") || strings.Contains(s, "\x1b") {
		t.Fatal(s)
	}
}
