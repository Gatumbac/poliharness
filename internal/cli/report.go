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

func (u *reviewUI) Authorize(_ context.Context, a interaction.Approval) (interaction.Decision, error) {
	u.summary(u.diag, a)
	if a.Mode == review.Academic {
		fmt.Fprintln(u.diag, "Se incluirán las fechas, las instrucciones y la rúbrica disponibles.")
	}
	if a.Files {
		fmt.Fprintln(u.diag, "Proyecto:", clean(a.Project))
		fmt.Fprintln(u.diag, "Si autorizas la carpeta, Poli podrá leer y compartir fragmentos de archivos nuevos o modificados dentro de este alcance:")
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
	if a.Mode == review.Academic && a.Files {
		v, e := u.ask("Comparte solo contenido que tengas permiso de enviar.\n¿Autorizar esta sesión? [1] Solo actividad  [2] Actividad y carpeta  [Enter] Cancelar ", false)
		switch v {
		case "1":
			return interaction.WithoutFiles, e
		case "2":
			return interaction.WithFiles, e
		}
		return interaction.Cancel, e
	}
	v, e := u.ask("¿Autorizar esta sesión? [s/N] ", false)
	if strings.EqualFold(v, "s") || strings.EqualFold(v, "sí") {
		if a.Files {
			return interaction.WithFiles, e
		}
		return interaction.WithoutFiles, e
	}
	return interaction.Cancel, e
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
