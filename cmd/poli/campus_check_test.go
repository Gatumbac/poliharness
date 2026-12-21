//go:build acceptance

package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/Gatumbac/poliharness/internal/cli"
	"github.com/Gatumbac/poliharness/internal/interaction"
	"golang.org/x/term"
)

func personalCommand(args []string, auth interaction.AcademicAuthenticator) int {
	if len(args) != 1 || args[0] != "campus-check" {
		fmt.Fprintln(os.Stderr, "Se esperaba campus-check sin argumentos.")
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
