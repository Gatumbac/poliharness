package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	a "github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/credentials"
	"github.com/Gatumbac/poliharness/internal/interaction"
	"github.com/Gatumbac/poliharness/internal/private"
)

const campusUnavailable = "Aula Virtual Espol aún no está disponible en esta versión. Para administrar tu proveedor de IA, usa poli ai."
const campusExpiredCLI = "La sesión de Aula Virtual Espol expiró. Genera un nuevo token en https://aulavirtual.espol.edu.ec/profile/settings y vuelve a conectarte con poli auth login."

func unavailable(diag io.Writer) int { fmt.Fprintln(diag, campusUnavailable); return 1 }

func campusError(diag io.Writer, err error) int {
	msg := "No pudimos consultar Aula Virtual Espol. Revisa tu conexión e inténtalo de nuevo."
	switch {
	case errors.Is(err, context.Canceled):
		fmt.Fprintln(diag, "Operación cancelada.")
		return 130
	case errors.Is(err, credentials.ErrConflict):
		msg = "La conexión cambió en otra terminal. Consulta poli auth status."
	case errors.Is(err, interaction.ErrAcademicIdentity):
		msg = "El token pertenece a otra cuenta. Desconecta primero la cuenta guardada."
	case errors.Is(err, private.ErrUnsafe):
		msg = "No pudimos acceder a la configuración privada. Revisa su formato y permisos."
	case errors.Is(err, os.ErrNotExist):
		msg = "Conecta Aula Virtual Espol con poli auth login."
	case errors.Is(err, a.ErrExpired):
		msg = campusExpiredCLI
	case errors.Is(err, a.ErrForbidden):
		msg = "Acceso restringido. Revisa tus permisos en Aula Virtual Espol."
	}
	fmt.Fprintln(diag, msg)
	return 1
}

func campusStatus(out io.Writer, machine, enabled, stored bool) int {
	status, credential, msg := "disconnected", "none", "Aula Virtual Espol\nNo tienes una credencial guardada. Usa poli auth login para conectar tu cuenta."
	var authenticated any = false
	if !enabled {
		status, authenticated, msg = "unavailable", nil, campusUnavailable
	} else if stored {
		status, credential, authenticated, msg = "unverified", "file", nil, "Aula Virtual Espol\nToken guardado en este equipo. Su vigencia se comprobará en tu próxima consulta."
	}
	var err error
	if machine {
		err = json.NewEncoder(out).Encode(map[string]any{"source": a.ESPOL, "credential": credential, "status": status, "authenticated": authenticated})
	} else {
		_, err = fmt.Fprintln(out, msg)
	}
	if err != nil {
		return 1
	}
	return 0
}

func campusAuth(ctx context.Context, args []string, out, diag io.Writer, d Dependencies) int {
	cmd := strings.Join(args, " ")
	switch cmd {
	case "auth --help":
		fmt.Fprintln(out, "Aula Virtual Espol\n  poli auth status [--json]    Consultar estado local")
		if d.Campus == nil {
			fmt.Fprintln(out, campusUnavailable)
		} else {
			fmt.Fprintln(out, "  poli auth login    Conectar cuenta\n  poli auth logout   Eliminar el token local")
		}
		return 0
	case "auth", "auth login", "auth status", "auth status --json", "auth logout":
	default:
		fmt.Fprintln(diag, "Consulta poli auth --help.")
		return 2
	}
	if cmd != "auth logout" && !d.allowed(ctx, diag) {
		return 1
	}
	tty := d.Interactive != nil && d.Interactive() && d.Read != nil
	if cmd == "auth" && (!tty || d.Campus == nil) {
		cmd = "auth status"
	}
	statusOnly := cmd == "auth status" || cmd == "auth status --json"
	if d.Campus == nil {
		if statusOnly {
			return campusStatus(out, strings.HasSuffix(cmd, "--json"), false, false)
		}
		return unavailable(diag)
	}
	if !statusOnly && !tty {
		fmt.Fprintln(diag, "Usa una terminal interactiva para administrar Aula Virtual Espol.")
		return 1
	}
	s, err := d.Campus()
	if err != nil {
		return campusError(diag, err)
	}
	defer s.Close()
	status, err := s.Status(ctx)
	if err != nil {
		return campusError(diag, err)
	}
	if statusOnly {
		return campusStatus(out, strings.HasSuffix(cmd, "--json"), true, status.Stored)
	}
	ask := func(prompt string, hidden bool) string {
		fmt.Fprint(diag, prompt)
		v, e := d.Read(hidden)
		fmt.Fprintln(diag)
		if e != nil {
			return ""
		}
		return v
	}
	cancel := func() int { return campusError(diag, context.Canceled) }
	if cmd == "auth" {
		if status.Stored {
			switch ask("Aula Virtual Espol\nToken guardado. Vigencia sin comprobar.\n1. Consultar estado\n2. Actualizar token\n3. Desconectar cuenta\n4. Volver\nElige una opción: ", false) {
			case "1":
				return campusStatus(out, false, true, true)
			case "2":
				cmd = "auth login"
			case "3":
				cmd = "auth logout"
			case "4":
				return 0
			default:
				return cancel()
			}
		} else {
			switch ask("Aula Virtual Espol\n1. Conectar cuenta\n2. Volver\nElige una opción: ", false) {
			case "1":
				cmd = "auth login"
			case "2":
				return 0
			default:
				return cancel()
			}
		}
	}
	if cmd == "auth logout" {
		if status.Stored && !strings.EqualFold(ask("Se eliminará el token de este equipo. Podría seguir siendo válido en Aula Virtual. Tus archivos y vínculos se conservarán.\n¿Quieres desconectar Aula Virtual Espol? [s/N] ", false), "s") {
			return cancel()
		}
		if err = s.LogoutObserved(ctx, status); err != nil {
			return campusError(diag, err)
		}
		if err = d.SelectCampus(ctx, false); err != nil {
			fmt.Fprintln(diag, "No queda un token local de esta sesión, pero no pudimos actualizar la fuente predeterminada.")
			return 1
		}
		fmt.Fprintln(out, "Aula Virtual Espol desconectada.")
		return 0
	}
	token := ask("Conectar Aula Virtual Espol\nPoli comprobará tu token en https://aulavirtual.espol.edu.ec. Nunca introduzcas tu contraseña institucional.\nToken: ", true)
	if token == "" {
		return cancel()
	}
	g, err := s.BeginLogin(ctx, []byte(token))
	if errors.Is(err, a.ErrExpired) {
		fmt.Fprintln(diag, "Aula Virtual Espol rechazó el token. No se modificó la credencial guardada.")
		return 1
	}
	if err != nil {
		return campusError(diag, err)
	}
	defer s.CancelLogin(g)
	if status.Stored {
		fmt.Fprintln(diag, "La opción temporal conserva el token anterior en este equipo.")
	}
	choice := ask("Cuenta verificada.\n1. Guardar en este equipo\n2. Solo comprobar el acceso durante esta ejecución\n3. Cancelar\nElige una opción: ", false)
	if choice != "1" && choice != "2" {
		return cancel()
	}
	persist := choice == "1"
	if persist && !strings.EqualFold(ask("Poli guardará el token en un archivo privado sin cifrar. Otros programas que se ejecuten con tu usuario podrían leerlo.\n¿Quieres guardarlo? [s/N] ", false), "s") {
		return cancel()
	}
	if err = s.CommitLogin(ctx, g, persist); err != nil {
		return campusError(diag, err)
	}
	if !persist {
		fmt.Fprintln(out, "Acceso comprobado. El token introducido no se guardó.")
		return 0
	}
	if err = d.SelectCampus(ctx, true); err != nil {
		fmt.Fprintln(diag, "Token guardado. No pudimos actualizar la fuente predeterminada. Usa --source canvas-espol.")
		return 1
	}
	fmt.Fprintln(out, "Aula Virtual Espol conectada. Consulta poli courses, poli tasks o poli week.")
	return 0
}
