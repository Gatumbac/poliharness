package main

import (
	"os/exec"
	"runtime"

	"github.com/Gatumbac/poliharness/internal/interaction"
)

// The prompt always includes the URL for terminals without a desktop.
func openCampusSettings() {
	var launcher string
	switch runtime.GOOS {
	case "linux":
		launcher = "xdg-open"
	case "darwin":
		launcher = "open"
	default:
		return
	}
	cmd := exec.Command(launcher, interaction.CampusSettingsURL)
	if cmd.Start() == nil {
		go func() { _ = cmd.Wait() }()
	}
}
