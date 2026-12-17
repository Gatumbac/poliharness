package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/review"
	"github.com/Gatumbac/poliharness/internal/workspace"
	"io"
	"strconv"
	"strings"
)

const reviewHelp = `Uso: poli review [opciones] [pregunta]

  --course ID --id ID   Seleccionar una actividad de ejemplo
  --local               Revisar la carpeta actual
  --general             Conversar sin acceso a archivos
  --model ID            Usar otro modelo durante esta sesión
  --help                Mostrar esta ayuda`

type reviewUI struct {
	d               Dependencies
	out, diag       io.Writer
	req             review.Request
	service         *review.Service
	info            review.Context
	link            *workspace.Key
	model, question string
}

var errChoice = errors.New("invalid choice")

func (u *reviewUI) parse(args []string) error {
	f := flag.NewFlagSet("review", flag.ContinueOnError)
	f.SetOutput(io.Discard)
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
	if invalid || f.NArg() > 1 || *local && *general || (u.req.Course == "") != (u.req.Assignment == "") || (*local || *general) && u.req.Course != "" {
		return errChoice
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
		return 0, errChoice
	}
	return n - 1, nil
}
func (u *reviewUI) resolve(ctx context.Context) error {
	if u.req.Mode == review.General {
		u.service = review.New(nil, nil)
		u.info.Mode = review.General
		return nil
	}
	w, e := u.d.Workspace()
	if e != nil {
		return e
	}
	now := u.d.Now()
	a := academic.New(u.d.Source(now), now)
	u.service = review.New(w, a)
	c, e := u.service.Resolve(ctx, u.req)
	if e != nil {
		return e
	}
	if c.Mode == "" && len(c.Choices) == 0 {
		fmt.Fprintln(u.diag, "Esta carpeta no tiene actividades vinculadas.")
		n, e := u.choose([]string{"Revisar esta carpeta", "Seleccionar una actividad de ejemplo", "Hacer una consulta general", "Salir"})
		if e != nil {
			return e
		}
		switch n {
		case 0:
			u.req.Mode = review.Local
		case 1:
			list, e := a.Tasks(ctx, "")
			if e != nil {
				return e
			}
			var labels []string
			for _, v := range list {
				labels = append(labels, v.Title+" ("+v.CourseID+")")
			}
			i, e := u.choose(labels)
			if e != nil {
				return e
			}
			u.req.Course = list[i].CourseID
			u.req.Assignment = list[i].ID
		case 2:
			u.req.Mode = review.General
		case 3:
			return io.EOF
		}
		c, e = u.service.Resolve(ctx, u.req)
		if e != nil {
			return e
		}
	}
	if len(c.Choices) > 1 {
		fmt.Fprintln(u.diag, "Elige la actividad que delimita el acceso a los archivos.")
		var labels []string
		for _, v := range c.Choices {
			labels = append(labels, v.Course+" ("+v.Assignment+")")
		}
		i, e := u.choose(labels)
		if e != nil {
			return e
		}
		k := c.Choices[i].Key
		if c.Mode == review.Local {
			u.link = &k
		} else {
			u.req.Course = k.Course
			u.req.Assignment = k.Assignment
			c, e = u.service.Resolve(ctx, u.req)
			if e != nil {
				return e
			}
		}
	}
	u.req.Mode = c.Mode
	u.info = c
	if c.Task != nil {
		u.req.Course = c.Task.CourseID
		u.req.Assignment = c.Task.ID
	}
	if c.Mode == review.Local {
		u.req.Instructions, e = u.ask("Instrucciones del trabajo (opcional): ", false)
	}
	return e
}
