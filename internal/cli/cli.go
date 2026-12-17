package cli

import (
	"context"
	"fmt"
	"io"

	"github.com/Gatumbac/poliharness/internal/agent"
)

func Run(ctx context.Context, args []string, out, diag io.Writer, newDemo func() (*agent.Agent, error)) int {
	if len(args) == 0 {
		fmt.Fprintln(out, "Bienvenido a PoliHarness")
		args = []string{"--help"}
	}
	if len(args) == 1 {
		switch args[0] {
		case "-h", "--help":
			fmt.Fprintln(out, "Uso: poli [comando]\n  version   Mostrar la versión\n  demo      Probar una revisión local")
			return 0
		case "demo":
			return runDemo(ctx, out, diag, newDemo)
		case "version":
			fmt.Fprintln(out, "poli dev")
			return 0
		}
	}
	fmt.Fprintln(diag, "Argumentos inválidos. Consulta poli --help.")
	return 2
}

func runDemo(ctx context.Context, out, diag io.Writer, newDemo func() (*agent.Agent, error)) int {
	a, e := newDemo()
	if e != nil {
		fmt.Fprintln(diag, "No se pudo iniciar la demostración.")
		return 1
	}
	s := a.NewSession()
	fmt.Fprintln(out, "PoliHarness · Demostración local sin IA externa\nMetodología de la Investigación · Propuesta de investigación")
	for _, q := range []string{"¿Qué me falta para completar esta actividad?", "¿Por dónde empiezo?"} {
		r, e := s.Send(ctx, q)
		if ctx.Err() != nil {
			fmt.Fprintln(diag, "Demostración cancelada.")
			return 130
		}
		if e != nil {
			fmt.Fprintln(diag, "No se pudo completar la demostración.")
			return 1
		}
		fmt.Fprintf(out, "\n%s\n%s\n", q, r.Reply)
	}
	return 0
}
