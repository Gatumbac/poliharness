package cli

import (
	"context"
	"fmt"
	"github.com/Gatumbac/poliharness/internal/interaction"
	"github.com/Gatumbac/poliharness/internal/review"
	"github.com/Gatumbac/poliharness/internal/workspace"
	"io"

	"strings"
)

func (u *reviewUI) summary(w io.Writer, a interaction.Approval) {
	if a.Mode == review.Academic {
		fmt.Fprintf(w, "Cuenta: %s\nMateria: %s\nActividad: %s\n", clean(a.Source), clean(a.Course), clean(a.Assignment))
	}
	fmt.Fprintf(w, "Proveedor: %s\nModelo: %s\nDestino: %s\n", clean(a.Target.Provider), clean(a.Target.Model), clean(a.Target.Endpoint))
}

func (u *reviewUI) Authorize(_ context.Context, a interaction.Approval) (bool, error) {
	if a.ReadOnly {
		fmt.Fprintln(u.diag, "Carpeta:", clean(a.Project))
		for _, p := range a.Paths {
			fmt.Fprintln(u.diag, clean(p))
		}
		v, e := u.ask("¿Permitir lectura local? [s/N] ", false)
		return strings.EqualFold(v, "s") || strings.EqualFold(v, "sí"), e
	}
	u.summary(u.diag, a)
	if a.Mode == review.Academic {
		fmt.Fprintln(u.diag, "Se incluirán las fechas, las instrucciones y la rúbrica disponibles.")
	}
	if a.Files {
		fmt.Fprintln(u.diag, "Proyecto:", clean(a.Project))
		fmt.Fprintln(u.diag, "Poli podrá leer y compartir archivos nuevos o modificados de este alcance:")
		for _, path := range a.Paths {
			if path == "." {
				path = "Toda la carpeta permitida"
			}
			fmt.Fprintln(u.diag, " ", clean(path))
		}
	} else {
		fmt.Fprintln(u.diag, "Sin acceso a archivos.")
	}
	fmt.Fprintln(u.diag, "Poli enviará la conversación y el contexto disponible al proveedor.\nPueden incluir datos personales. El uso puede consumir cuota o generar cargos.")
	v, e := u.ask("¿Autorizar esta sesión? [s/N] ", false)
	return strings.EqualFold(v, "s") || strings.EqualFold(v, "sí"), e
}
func safeText(s string) string {
	if workspace.Sensitive(s) {
		return "Se omitió contenido que podría incluir credenciales."
	}
	return clean(s)
}
func (u *reviewUI) report(r review.Report) {
	interaction.WriteReport(u.out, r, u.info.Assignment, false)
}
