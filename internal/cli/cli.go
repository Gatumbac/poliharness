package cli

import (
	"context"
	"fmt"
	"io"
)

func Run(ctx context.Context, args []string, out, diag io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(out, "Bienvenido a PoliHarness")
		args = []string{"--help"}
	}
	if len(args) == 1 {
		switch args[0] {
		case "-h", "--help":
			fmt.Fprintln(out, "Uso: poli [comando]\n  version   Mostrar la versión")
			return 0
		case "version":
			fmt.Fprintln(out, "poli dev")
			return 0
		}
	}
	fmt.Fprintln(diag, "Argumentos inválidos. Consulta poli --help.")
	return 2
}
