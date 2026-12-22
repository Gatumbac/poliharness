package cli

import (
	"context"
	"flag"
	"fmt"
	"github.com/Gatumbac/poliharness/internal/interaction"
	"github.com/Gatumbac/poliharness/internal/provider"
	"github.com/Gatumbac/poliharness/internal/review"
	"io"
	"strconv"
	"strings"
)

const reviewHelp = `Uso: poli review [opciones] [pregunta]

  --course ID --id ID   Seleccionar una actividad
  --files               Incluir la carpeta previa autorización
  --source FUENTE       demo o canvas-espol
  --local               Revisar la carpeta actual
  --general             Conversar sin acceso a archivos
  --model ID            Usar otro modelo durante esta sesión
  --help                Mostrar esta ayuda`

type reviewUI struct {
	d                       Dependencies
	out, diag               io.Writer
	req                     review.Request
	info                    interaction.SessionInfo
	model, question, source string
	files, streamed         bool
}

func (u *reviewUI) parse(args []string) error {
	f := flag.NewFlagSet("review", flag.ContinueOnError)
	f.SetOutput(io.Discard)
	f.BoolVar(&u.files, "files", false, "")
	f.StringVar(&u.source, "source", "", "")
	local, general := f.Bool("local", false, ""), f.Bool("general", false, "")
	f.StringVar(&u.model, "model", "", "")
	f.StringVar(&u.req.Course, "course", "", "")
	f.StringVar(&u.req.Assignment, "id", "", "")
	if e := f.Parse(args); e != nil {
		return e
	}
	invalid := false
	f.Visit(func(v *flag.Flag) {
		s := v.Value.String()
		if strings.TrimSpace(s) == "" || strings.HasPrefix(s, "-") {
			invalid = true
		}
	})
	standalone := *local || *general
	if invalid || f.NArg() > 1 || *local && *general || (u.req.Course == "") != (u.req.Assignment == "") {
		return interaction.ErrChoice
	}
	if standalone && (u.files || u.source != "" || u.req.Course != "") || u.source != "" && u.source != "demo" && u.source != "canvas-espol" {
		return interaction.ErrChoice
	}
	if *local {
		u.req.Mode = review.Local
	}
	if *general {
		u.req.Mode = review.General
	}
	u.question = strings.TrimSpace(f.Arg(0))
	return nil
}
func (u *reviewUI) ask(prompt string, hidden bool) (string, error) {
	fmt.Fprint(u.diag, prompt)
	s, e := u.d.Read(hidden)
	fmt.Fprintln(u.diag)
	return strings.TrimSpace(s), e
}
func (u *reviewUI) choose(labels []string) (int, error) {
	for i, label := range labels {
		fmt.Fprintf(u.diag, "%d. %s\n", i+1, clean(label))
	}
	v, e := u.ask("Elige una opción: ", false)
	if e != nil {
		return 0, e
	}
	n, e := strconv.Atoi(v)
	if e != nil || n < 1 || n > len(labels) {
		return 0, interaction.ErrChoice
	}
	return n - 1, nil
}

func (u *reviewUI) Choose(ctx context.Context, s interaction.Selection) (int, error) {
	if s.Notice != "" {
		fmt.Fprintln(u.diag, s.Notice)
	}
	if s.Kind == interaction.SelectMode {
		fmt.Fprintln(u.diag, "Esta carpeta no tiene actividades vinculadas.")
		return u.choose([]string{"Revisar esta carpeta", "Seleccionar una actividad", "Hacer una consulta general", "Salir"})
	}
	if s.Kind == interaction.SelectLink {
		fmt.Fprintln(u.diag, "Elige la actividad que delimita el acceso a los archivos.")
	}
	var labels []string
	for _, v := range s.Options {
		labels = append(labels, v.Name+" ("+v.ID+")")
	}
	return u.choose(labels)
}
func (u *reviewUI) Instructions(context.Context) (string, error) {
	return u.ask("Instrucciones del trabajo (opcional): ", false)
}
func (u *reviewUI) TemporaryKey(_ context.Context, info provider.Info) (string, error) {
	return u.ask(fmt.Sprintf("Introduce una clave temporal para consultar el catálogo de %s o pulsa Enter para salir: ", info.DisplayName), true)
}
