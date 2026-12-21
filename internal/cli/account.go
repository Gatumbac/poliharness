package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/Gatumbac/poliharness/internal/provider"
	"io"
	"slices"
	"strconv"
	"strings"
)

const loginRequired = "Conecta un proveedor de IA con poli ai login."

func keyPrompt(info provider.Info) string {
	return fmt.Sprintf("Obtén tu clave en %s\nPoli la enviará a %s para comprobar el acceso y consultar los modelos.\nIntroduce tu clave de %s para esta operación: ", info.CredentialURL, info.CredentialTarget, info.DisplayName)
}

func account(ctx context.Context, args []string, out, diag io.Writer, d Dependencies) int {
	cmd := strings.Join(args, " ")
	machine := strings.HasSuffix(cmd, " --json")
	switch cmd {
	case "ai login", "ai status", "ai status --json", "ai logout", "models", "models --json", "models select":
	default:
		fmt.Fprintln(diag, "Consulta poli --help para revisar las opciones.")
		return 2
	}
	if cmd != "ai logout" && !d.allowed(ctx, diag) {
		return 1
	}
	cmd = strings.TrimSuffix(cmd, " --json")
	activeLabel := "el proveedor"
	fail := func(e error) int {
		if e != provider.ErrRestore && (ctx.Err() != nil || e == context.Canceled) {
			fmt.Fprintln(diag, "Operación cancelada.")
			return 130
		}
		msg := "No se pudo acceder a la configuración privada. Revisa sus permisos y formato."
		switch e {
		case provider.CatalogStatus(400), provider.CatalogStatus(401):
			msg = fmt.Sprintf("%s rechazó la solicitud. Revisa tu clave.", activeLabel)
		case provider.CatalogStatus(403):
			msg = fmt.Sprintf("%s denegó el acceso al catálogo.", activeLabel)
		case provider.CatalogStatus(429):
			msg = "Alcanzaste el límite de solicitudes. Revisa tu cuota."
		case provider.CatalogStatus(503), provider.ErrCatalog:
			msg = fmt.Sprintf("No pudimos consultar el catálogo de %s. Inténtalo más tarde.", activeLabel)
		case provider.ErrRestore:
			msg = "No se pudo restaurar la clave anterior. Revisa tu conexión con poli ai login."
		case io.EOF:
			msg = "Usa una terminal interactiva e introduce una opción válida."
		default:
			if _, ok := e.(provider.CatalogStatus); ok {
				msg = fmt.Sprintf("%s no permitió consultar el catálogo.", activeLabel)
			}
		}
		fmt.Fprintln(diag, msg)
		return 1
	}
	s, e := d.Provider()
	if e != nil {
		return fail(e)
	}
	p, has, e := s.Status(ctx)
	if e != nil {
		return fail(e)
	}
	target := p.Provider
	info, configured := s.Provider(target)
	if configured {
		activeLabel = info.DisplayName
	} else if target != "" {
		return fail(provider.ErrUnknownProvider)
	}
	if !configured {
		switch cmd {
		case "ai logout":
			fmt.Fprintln(out, "No hay un proveedor configurado.")
			return 0
		case "ai status":
			if !machine {
				fmt.Fprintln(out, "Proveedor: Sin configurar\nModelo: Sin seleccionar\nCredencial: Sin guardar")
				return 0
			}
		case "ai login":
		default:
			fmt.Fprintln(diag, loginRequired)
			return 1
		}
	}
	if cmd == "ai logout" {
		if e = s.Logout(ctx); e != nil {
			return fail(e)
		}
		fmt.Fprintf(out, "Ya no hay una clave de %s guardada en este dispositivo.\n", activeLabel)
		return 0
	}
	data := map[string]any{"provider": p.Provider, "model": p.Model, "credentialStored": has}
	if cmd == "ai status" {
		if machine {
			json.NewEncoder(out).Encode(data)
		} else {
			state := "Sin guardar"
			if has {
				state = "Guardada en un archivo privado"
			}
			fmt.Fprintf(out, "Proveedor: %s\nModelo: %s\nCredencial: %s\n", activeLabel, p.Model, state)
		}
		return 0
	}
	ask := func(prompt string, secret bool) (string, error) {
		fmt.Fprint(diag, prompt)
		v, err := d.Read(secret)
		fmt.Fprintln(diag)
		if err != nil && err != context.Canceled {
			return "", io.EOF
		}
		return strings.TrimSpace(v), err
	}
	if cmd == "ai login" {
		providers := s.Providers()
		if len(providers) == 0 {
			fmt.Fprintln(diag, "No hay proveedores disponibles.")
			return 1
		}
		info = providers[0]
		if len(providers) > 1 {
			fmt.Fprintln(out, "Proveedores disponibles")
			for i, option := range providers {
				label := ""
				if option.ID == p.Provider {
					label = " (preferencia actual)"
				}
				fmt.Fprintf(out, "%d. %s%s\n", i+1, option.DisplayName, label)
			}
			v, err := ask("Elige el número del proveedor: ", false)
			if err != nil {
				return fail(err)
			}
			n, err := strconv.Atoi(v)
			if err != nil || n < 1 || n > len(providers) {
				return fail(io.EOF)
			}
			info = providers[n-1]
		}
		target = info.ID
		activeLabel = info.DisplayName
	}
	key := ""
	if cmd == "ai login" || !has {
		if machine {
			fmt.Fprintf(diag, "Conecta %s con poli ai login.\n", activeLabel)
			return 1
		}
		key, e = ask(keyPrompt(info), true)
		if e != nil {
			return fail(e)
		}
		if key == "" || len(key) > 4096 {
			return fail(io.EOF)
		}
	}
	var attempt *provider.LoginAttempt
	var models []string
	if cmd != "models" {
		if key != "" {
			attempt, e = s.BeginLogin(ctx, target, key)
		} else {
			attempt, e = s.BeginModelSelection(ctx)
		}
		if e == nil {
			defer attempt.Cancel()
			models = attempt.Models()
		}
	} else {
		models, e = s.Models(ctx, target, key)
	}
	supplied := key != ""
	key = ""
	if e != nil {
		return fail(e)
	}
	if len(models) == 0 {
		fmt.Fprintf(diag, "%s no devolvió modelos de generación compatibles.\n", activeLabel)
		return 1
	}
	if machine {
		data["models"] = models
		json.NewEncoder(out).Encode(data)
		return 0
	}
	fmt.Fprintf(out, "Modelos de %s\nLa lista no garantiza cuota ni compatibilidad con herramientas.\n", activeLabel)
	for i, m := range models {
		label := ""
		if target == p.Provider && m == p.Model {
			label += " (preferencia actual)"
		}
		fmt.Fprintf(out, "%d. %s%s\n", i+1, m, label)
	}
	if cmd == "models" {
		return 0
	}
	v, e := ask("Elige el número o escribe el ID exacto del modelo: ", false)
	if e != nil {
		return fail(e)
	}
	selected := ""
	if n, err := strconv.Atoi(v); err == nil && n >= 1 && n <= len(models) {
		selected = models[n-1]
	} else if slices.Contains(models, v) {
		selected = v
	} else {
		return fail(io.EOF)
	}
	persist := false
	if cmd == "ai login" {
		v, e = ask("1. Archivo privado\n2. Solo durante este comando\nElige dónde usar tu clave: ", false)
		if e != nil {
			return fail(e)
		}
		if v != "1" && v != "2" {
			return fail(io.EOF)
		}
		persist = v == "1"
		if persist {
			v, e = ask(fmt.Sprintf("La clave se guardará sin cifrar y reemplazará cualquier clave de %s anterior. Otros programas de tu usuario podrán leerla.\n¿Quieres guardarla? [s/N] ", activeLabel), false)
			if e != nil {
				return fail(e)
			}
			if !strings.EqualFold(v, "s") && !strings.EqualFold(v, "sí") {
				return fail(context.Canceled)
			}
		}
	}
	e = attempt.Commit(ctx, selected, persist)
	if e != nil {
		return fail(e)
	}
	fmt.Fprintln(out, "Modelo seleccionado:", selected)
	if supplied && !persist {
		fmt.Fprintln(out, "La clave se descartará al terminar este comando. Si había una conexión guardada, se conservará.")
	}
	return 0
}
