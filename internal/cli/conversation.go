package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/agent"
	"github.com/Gatumbac/poliharness/internal/consent"
	"github.com/Gatumbac/poliharness/internal/interaction"
	"github.com/Gatumbac/poliharness/internal/provider"
	"github.com/Gatumbac/poliharness/internal/review"
	"github.com/Gatumbac/poliharness/internal/tools"
	"github.com/Gatumbac/poliharness/internal/workspace"
	"io"
	"strings"
	"time"
)

func runReview(ctx context.Context, args []string, out, diag io.Writer, d Dependencies) int {
	u := reviewUI{out: out, diag: diag, d: d}
	if e := u.parse(args); e != nil {
		if e == flag.ErrHelp {
			fmt.Fprintln(out, reviewHelp)
			return 0
		}
		fmt.Fprintln(diag, "Revisa las opciones con poli review --help.")
		return 2
	}
	if !d.allowed(ctx, diag) {
		return 1
	}
	if u.source == academic.ESPOL && d.Campus == nil {
		return unavailable(diag)
	}
	if d.Interactive == nil || !d.Interactive() {
		fmt.Fprintln(diag, "Abre una terminal interactiva para autorizar la sesión.")
		return 1
	}
	e := u.start(ctx)
	if ctx.Err() != nil || errors.Is(e, context.Canceled) {
		fmt.Fprintln(diag, "Sesión cancelada.")
		return 130
	}
	if e == nil || e == io.EOF || e == interaction.ErrDismissed {
		return 0
	}
	fmt.Fprintln(diag, reviewError(e))
	return 1
}

var errCampusDisabled = errors.New("campus disabled")

func reviewError(e error) string {
	if errors.Is(e, errCampusDisabled) {
		return campusUnavailable
	}
	if errors.Is(e, academic.ErrAccessInvalid) {
		return "Cambió la conexión de Aula Virtual Espol. Vuelve a conectarte."
	}
	if errors.Is(e, academic.ErrExpired) {
		return campusExpiredCLI
	}
	if errors.Is(e, academic.ErrForbidden) {
		return "No tienes acceso a esta actividad."
	}
	if errors.Is(e, review.ErrAssessment) {
		return "No pude validar el informe. Intenta una revisión más específica."
	}
	switch e {
	case interaction.ErrCampusReview:
		return "Vuelve a conectar Aula Virtual Espol para revisar la actividad con IA."
	case interaction.ErrFilesRequired:
		return "Para una evaluación formal, usa /files para autorizar la carpeta (o inicia poli review --files)."
	case interaction.ErrChoice:
		return "Esa opción no está disponible."
	case agent.AccessRejected, provider.CatalogStatus(400), provider.CatalogStatus(401), provider.CatalogStatus(403):
		return "El proveedor rechazó el acceso. Revisa tu clave con poli ai login."
	case agent.RateLimited, provider.CatalogStatus(429):
		return "Alcanzaste el límite de solicitudes. Revisa tu cuota."
	case agent.Unavailable, provider.CatalogStatus(503), provider.ErrCatalog:
		return "El proveedor no está disponible. Inténtalo más tarde."
	case agent.TimedOut:
		return "Se agotó el tiempo de espera. Vuelve a intentarlo."
	case workspace.ErrConflict:
		return "Elige solo la actividad o crea el vínculo correcto con poli link."
	case review.ErrSelection:
		return "No pude identificar la actividad. Consulta poli tasks."
	case io.ErrShortBuffer:
		return "La entrada supera el límite de 4096 bytes."
	case agent.UnknownModel, provider.ErrUnavailableModel:
		return "El modelo no aparece en el catálogo. Consulta poli ai models."
	case review.ErrModel:
		return loginRequired
	case consent.ErrDenied, consent.ErrRequired, workspace.ErrDenied:
		return "No se autorizó el acceso o el envío."
	case agent.ErrHistoryLimit:
		return "La conversación alcanzó su límite. Inicia otra revisión."
	case agent.ErrMaxTurns:
		return "La revisión quedó incompleta al alcanzar el límite de consultas."
	}
	return "No pude completar la operación. Revisa tu conexión y la actividad seleccionada."
}

func (u *reviewUI) start(ctx context.Context) error {
	d := u.d
	var access *interaction.AcademicAccess
	if u.req.Mode == review.Local && d.LocalWorkspace != nil {
		d.Workspace = d.LocalWorkspace
	}
	if u.req.Mode != review.General && u.req.Mode != review.Local {

		a, closeSession, err := d.bindSource(ctx, u.source)
		if err != nil {
			return err
		}
		defer closeSession()
		access = a
	}
	co := interaction.New(interaction.Dependencies{Access: access, LocalWorkspace: d.LocalWorkspace,
		Workspace: d.Workspace, Provider: d.Provider, ReviewClient: d.ReviewClient,
		Academic: func() *academic.Service {
			loc, err := time.LoadLocation(academic.DefaultZone)
			if err != nil || !d.Identity.Valid(d.Origin) {
				return nil
			}
			now := d.Now().In(loc)
			return academic.New(d.Source(now), now)
		},
	})
	h := interaction.Hooks{Activity: u.activity, Failure: d.ReviewFailure,
		Retry: func() { fmt.Fprintln(u.diag, "El proveedor está ocupado. Se reintentará la consulta.") },
		OnText: func(delta string) {
			if delta == "" {
				return
			}
			u.streamed = true
			fmt.Fprint(u.out, safeStream(delta))
		},

		Progress: func(stage string) {
			switch stage {
			case "assessment":
				fmt.Fprintln(u.diag, "Revisando los requisitos...")
			case "report":
				fmt.Fprintln(u.diag, "Preparando el informe...")
			case "follow_up":
				fmt.Fprintln(u.diag, "Analizando tu consulta...")
			}
		}}
	s, e := co.Open(ctx, interaction.Request{Files: u.files, Review: u.req, Model: u.model, Question: u.question}, u, h)
	if e != nil {
		return e
	}
	defer func() { s.Close() }()
	u.info = s.Info()
	if initial, ok := s.Initial(); ok {
		if e = u.turn(ctx, s, initial); e != nil {
			return e
		}
	}
	fmt.Fprintln(u.diag, "Escribe tu pregunta o usa /help para ver las opciones.")
	for ctx.Err() == nil {
		line, e := u.ask("> ", false)
		if e != nil {
			return e
		}
		if access != nil && u.info.Mode == review.Academic {
			if err := access.Validate(ctx); err != nil {
				return err
			}
		}
		switch line {
		case "":
			continue
		case "/exit", "/quit":
			return nil
		case "/help":
			fmt.Fprintln(u.out, "/review [pregunta]  Volver a evaluar\n/files [pregunta]   Incluir la carpeta y evaluar\n/status             Ver la sesión\n/exit o /quit       Salir")
			continue
		case "/status":
			u.summary(u.out, u.info)
			if !u.info.Files {
				fmt.Fprintln(u.out, "Sin acceso local.")
			} else {
				fmt.Fprintln(u.out, "Lectura autorizada:", clean(strings.Join(u.info.Paths, ", ")))
			}
			continue
		}
		if line == "/files" || strings.HasPrefix(line, "/files ") {
			if u.info.Mode != review.Academic {
				fmt.Fprintln(u.diag, "Para revisar archivos, inicia poli review --local.")
				continue
			}
			if u.info.Files {
				fmt.Fprintln(u.diag, "Esta sesión ya tiene acceso a la carpeta. Usa /review para volver a evaluar.")
				continue
			}
			q := strings.TrimSpace(strings.TrimPrefix(line, "/files"))
			req := review.Request{Mode: review.Academic, Course: u.info.CourseID, Assignment: u.info.AssignmentID}
			next, err := co.Open(ctx, interaction.Request{Files: true, Review: req, Model: u.model, Question: q}, u, h)
			if err != nil {
				if ctx.Err() != nil || errors.Is(err, context.Canceled) || errors.Is(err, academic.ErrExpired) || errors.Is(err, academic.ErrAccessInvalid) || errors.Is(err, academic.ErrForbidden) {
					return err
				}
				if err == io.EOF || err == interaction.ErrDismissed || errors.Is(err, consent.ErrDenied) {
					fmt.Fprintln(u.diag, "Se mantiene la sesión actual solo con la actividad.")
					continue
				}
				fmt.Fprintln(u.diag, reviewError(err))
				continue
			}
			if !next.Info().Files {
				next.Close()
				fmt.Fprintln(u.diag, "La carpeta no está disponible o no la autorizaste. Se mantiene la sesión actual solo con la actividad.")
				continue
			}
			fmt.Fprintln(u.diag, "Se inicia una nueva sesión con la carpeta autorizada y sin el historial anterior.")
			s.Close()
			s = next
			u.info = s.Info()
			if initial, ok := s.Initial(); ok {
				if e = u.turn(ctx, s, initial); e != nil {
					return e
				}
			}
			continue
		}
		turn := interaction.ParseTurn(line)
		repeat := turn.Kind == interaction.Assessment
		if strings.HasPrefix(line, "/") && !repeat {
			fmt.Fprintln(u.diag, "Consulta los comandos con /help.")
			continue
		}
		if repeat && u.info.Mode == review.General {
			fmt.Fprintln(u.diag, "Para revisar archivos, inicia poli review --local.")
			continue
		}
		if repeat && u.info.Mode == review.Academic && !u.info.Files {
			fmt.Fprintln(u.diag, "Para una evaluación formal, usa /files para autorizar la carpeta (o inicia poli review --files).")
			continue
		}
		if e = u.turn(ctx, s, turn); e != nil {
			return e
		}
	}
	return ctx.Err()
}

func (u *reviewUI) turn(ctx context.Context, s *interaction.Session, turn interaction.Turn) error {
	u.streamed = false
	result, e := s.Run(ctx, turn)
	if u.streamed {
		fmt.Fprintln(u.out)
	}
	if e != nil {
		return e
	}
	if result.Report != nil {
		u.report(*result.Report)
		return nil
	}
	if u.streamed {
		return nil
	}
	for _, l := range strings.Split(result.Reply, "\n") {
		fmt.Fprintln(u.out, safeText(l))
	}
	return nil
}

func safeStream(s string) string {
	parts := strings.Split(s, "\n")
	for i, p := range parts {
		parts[i] = safeText(p)
	}
	return strings.Join(parts, "\n")
}

func (u *reviewUI) activity(a tools.Activity) {
	if a.Failed {
		if a.Operation == "read_file" {
			fmt.Fprintln(u.diag, "No pude leer el archivo. Comprueba que esté disponible dentro de la carpeta autorizada.")
		} else {
			fmt.Fprintln(u.diag, "No pude consultar esa información.")
		}
		return
	}
	msg := map[string]string{"get_assignment": "Actividad consultada", "list_files": "Archivos enumerados", "search_files": "Búsqueda completada", "read_file": "Archivo leído"}[a.Operation]
	if msg == "" {
		return
	}
	if a.Partial {
		msg += " (resultado parcial)"
	}
	if a.Operation == "read_file" {
		msg += ": " + safeText(a.Path)
	}
	fmt.Fprintln(u.diag, msg)
}
