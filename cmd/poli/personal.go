//go:build personal

package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/cli"
	"github.com/Gatumbac/poliharness/internal/interaction"
	"github.com/Gatumbac/poliharness/internal/lms/canvas"
	"golang.org/x/term"
)

// The personal executable has no path to the regular dispatcher or AI setup.
func run(args []string) int {
	return personalCommand(args, authenticatePersonal)
}

func personalCommand(args []string, auth interaction.AcademicAuthenticator) int {
	if len(args) != 1 || args[0] != "campus-check" {
		fmt.Fprintln(os.Stderr, "Uso: poli-personal campus-check")
		return 2
	}
	for _, f := range []*os.File{os.Stdin, os.Stdout, os.Stderr} {
		if !term.IsTerminal(int(f.Fd())) {
			fmt.Fprintln(os.Stderr, "Abre una terminal privada sin redirecciones.")
			return 1
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return cli.CampusCheck(ctx, os.Stdout, func(hidden bool) (string, error) { return readTerminal(ctx, hidden) }, auth)
}

func authenticatePersonal(life context.Context, token string) (interaction.AcademicClient, academic.Identity, error) {
	client, id, err := canvas.AuthenticatePersonal(life, token)
	if err != nil {
		return nil, academic.Identity{}, err
	}
	return client, id, nil
}
