package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/Gatumbac/poliharness/internal/interaction"
)

func TestCampusSettingsLauncher(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("desktop launcher unavailable")
	}
	dir := t.TempDir()
	result := filepath.Join(dir, "url")
	t.Setenv("PATH", dir)
	t.Setenv("OUTPUT", result)
	openCampusSettings() // Missing launcher must not block login.
	for _, name := range []string{"open", "xdg-open"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n[ $# = 1 ] && printf %s \"$1\" > \"$OUTPUT\"\n"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	openCampusSettings()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if b, err := os.ReadFile(result); err == nil && string(b) == interaction.CampusSettingsURL {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("expected only the fixed settings URL")
}
