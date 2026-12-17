package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/Gatumbac/poliharness/internal/provider"
	"github.com/Gatumbac/poliharness/internal/provider/gemini"
	"io"
	"strconv"
	"strings"
)

func account(ctx context.Context, args []string, out, diag io.Writer, d Dependencies) int {
	cmd := strings.Join(args, " ")
	machine := strings.HasSuffix(cmd, " --json")
	switch cmd {
	case "auth login", "auth status", "auth status --json", "auth logout", "models", "models --json", "models select":
	default:
		fmt.Fprintln(diag, "Consulta poli --help para revisar las opciones.")
		return 2
	}
	cmd = strings.TrimSuffix(cmd, " --json")
	fail := func(e error) int {
		if ctx.Err() != nil || e == context.Canceled {
			fmt.Fprintln(diag, "Operación cancelada.")
			return 130
		}
		msg := "No se pudo acceder a la configuración privada. Revisa sus permisos y formato."
		switch e {
		case gemini.Status(400), gemini.Status(401):
			msg = "Gemini rechazó la solicitud. Revisa tu clave."
		case gemini.Status(403):
			msg = "Gemini denegó el acceso al catálogo."
		case gemini.Status(429):
			msg = "Alcanzaste el límite de solicitudes. Revisa tu cuota."
		case gemini.Status(503), gemini.ErrCatalog:
			msg = "No pudimos consultar el catálogo de Gemini. Inténtalo más tarde."
		case provider.ErrRestore:
			msg = "No se pudo restaurar la clave anterior. Revisa tu conexión con poli auth login."
		case io.EOF:
			msg = "Usa una terminal interactiva e introduce una opción válida."
		default:
			if _, ok := e.(gemini.Status); ok {
				msg = "Gemini no permitió consultar el catálogo."
			}
		}
		fmt.Fprintln(diag, msg)
		return 1
	}
	s, e := d.Provider()
	if e != nil {
		return fail(e)
	}
	if cmd == "auth logout" {
		if e = s.Logout(ctx); e != nil {
			return fail(e)
		}
		fmt.Fprintln(out, "Ya no hay una clave de Gemini guardada en este dispositivo.")
		return 0
	}
	p, has, e := s.Status(ctx)
	if e != nil {
		return fail(e)
	}
	data := map[string]any{"provider": p.Provider, "model": p.Model, "credentialStored": has}
	if cmd == "auth status" {
		if machine {
			json.NewEncoder(out).Encode(data)
		} else {
			state := "Sin guardar"
			if has {
				state = "Guardada en un archivo privado"
			}
			fmt.Fprintf(out, "Proveedor: Gemini\nModelo: %s\nCredencial: %s\n", p.Model, state)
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
	key := ""
	if cmd == "auth login" || !has {
		if machine {
			fmt.Fprintln(diag, "Conecta Gemini con poli auth login.")
			return 1
		}
		key, e = ask("Obtén tu clave en https://aistudio.google.com/apikey\nPoli la enviará a Google para consultar los modelos.\nIntroduce tu clave de Gemini para esta operación: ", true)
		if e != nil {
			return fail(e)
		}
		if key == "" || len(key) > 4096 {
			return fail(io.EOF)
		}
	}
	models, e := s.Models(ctx, key)
	if e != nil {
		return fail(e)
	}
	if len(models) == 0 {
		fmt.Fprintln(diag, "Gemini no devolvió modelos de generación compatibles.")
		return 1
	}
	if machine {
		data["models"] = models
		json.NewEncoder(out).Encode(data)
		return 0
	}
	fmt.Fprintln(out, "Modelos de Gemini\nLa lista no garantiza cuota ni compatibilidad con herramientas.")
	for i, m := range models {
		label := " (sin verificar con herramientas)"
		if m == "gemini-3.5-flash-lite" {
			label = " (recomendado)"
		}
		if m == p.Model {
			label += " (preferencia actual)"
		}
		fmt.Fprintf(out, "%d. %s%s\n", i+1, m, label)
	}
	if cmd == "models" {
		return 0
	}
	v, e := ask("Elige el número del modelo: ", false)
	if e != nil {
		return fail(e)
	}
	n, e := strconv.Atoi(v)
	if e != nil || n < 1 || n > len(models) {
		return fail(io.EOF)
	}
	persist := false
	if cmd == "auth login" {
		v, e = ask("1. Archivo privado\n2. Solo durante este comando\nElige dónde usar tu clave: ", false)
		if e != nil {
			return fail(e)
		}
		if v != "1" && v != "2" {
			return fail(io.EOF)
		}
		persist = v == "1"
		if persist {
			v, e = ask("La clave se guardará sin cifrar y reemplazará cualquier clave de Gemini anterior. Otros programas de tu usuario podrán leerla.\n¿Quieres guardarla? [s/N] ", false)
			if e != nil {
				return fail(e)
			}
			if !strings.EqualFold(v, "s") && !strings.EqualFold(v, "sí") {
				return fail(context.Canceled)
			}
		}
	}
	if e = s.Select(ctx, models[n-1], persist); e != nil {
		return fail(e)
	}
	fmt.Fprintln(out, "Modelo seleccionado:", models[n-1])
	if key != "" && !persist {
		fmt.Fprintln(out, "La clave se descartará al terminar este comando. Si había una conexión guardada, se conservará.")
	}
	return 0
}
