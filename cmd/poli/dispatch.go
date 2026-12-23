package main

import (
	"context"
	"fmt"
	a "github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/demo"
	"github.com/Gatumbac/poliharness/internal/distribution"
	"github.com/Gatumbac/poliharness/internal/interaction"
	"github.com/Gatumbac/poliharness/internal/private"
	"github.com/Gatumbac/poliharness/internal/tui"
	"golang.org/x/term"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type mode int

const (
	modeCLI mode = iota
	modeTUI
	modePlain
)

func selectMode(args []string, input, output bool, term string) mode {
	if len(args) == 1 && args[0] == "--plain" {
		return modePlain
	}
	if len(args) != 0 || !input || !output {
		return modeCLI
	}
	if term == "" || term == "dumb" {
		return modePlain
	}
	return modeTUI
}

func dispatch(args []string, auth interaction.AcademicAuthenticator, openSettings func()) int {
	in, out := term.IsTerminal(int(os.Stdin.Fd())), term.IsTerminal(int(os.Stdout.Fd()))
	selected := selectMode(args, in, out, os.Getenv("TERM"))
	if selected != modeCLI && (!in || !out) {
		fmt.Fprintln(os.Stderr, "Abre una terminal para usar poli --plain.")
		return 1
	}
	// Bubble Tea reads these directly from the process environment.
	os.Unsetenv("TEA_TRACE")
	os.Unsetenv("TEA_DEBUG")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)
	done := make(chan int, 1)
	go func() {
		select {
		case s := <-signals:
			cancel()
			if s == syscall.SIGTERM {
				done <- 143
			} else {
				done <- 130
			}
		case <-ctx.Done():
			done <- 0
		}
	}()
	if selected == modeCLI {
		result := 0
		command := ""
		if len(args) > 0 {
			command = args[0]
		}
		switch command {
		case "install", "update", "rollback", "uninstall":
			if err := distribution.Run(ctx, args, version); err != nil {
				fmt.Fprintln(os.Stderr, err)
				result = 1
			}
		default:
			result = runWithCampus(ctx, args, auth, openSettings)
		}
		cancel()
		if code := <-done; code != 0 {
			return code
		}
		return result
	}
	ok, gateErr := tui.RequireAcceptance(ctx, os.Stdin, os.Stdout, selected == modePlain)
	if !ok || gateErr != nil {
		cancel()
		if code := <-done; code != 0 {
			return code
		}
		if gateErr != nil {
			fmt.Fprintln(os.Stderr, "No se pudo comprobar la aceptación. Revisa la configuración privada.")
			return 1
		}
		return 0
	}
	c := &interaction.Connections{OpenCampusSettings: openSettings, Directory: private.New, New: newProvider}
	data := demoCoursework()
	var err error
	if factory := campusFactory(auth); factory != nil {
		c.CampusPanel = func(access interaction.AcademicAccess) interaction.Coursework {
			return coursework(access.Identity, a.ESPOLOrigin, func(time.Time) a.Source { return access.Source })
		}
		c.Campus, err = factory()
		if err != nil {
			fmt.Fprintln(os.Stderr, "No se pudo abrir la configuración académica.")
			return 1
		}
	}
	if selected == modePlain {
		err = tui.RunPlainPanel(ctx, os.Stdin, os.Stdout, demo.New, c, data)
	} else {
		err = tui.Run(ctx, os.Stdin, os.Stdout, os.Getenv("NO_COLOR") != "", buildVersion(), demo.New, c, data)
	}
	cancel()
	if code := <-done; code != 0 {
		return code
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "No se pudo ejecutar la terminal de Poli. Consulta poli --help.")
		return 1
	}
	return 0
}
