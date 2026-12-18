package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"github.com/Gatumbac/poliharness/internal/agent"
	"github.com/Gatumbac/poliharness/internal/consent"
	"github.com/Gatumbac/poliharness/internal/provider"
	"github.com/Gatumbac/poliharness/internal/review"
	"github.com/Gatumbac/poliharness/internal/tools"
	"github.com/Gatumbac/poliharness/internal/workspace"
	"io"
	"strings"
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
	if d.Interactive == nil || !d.Interactive() {
		fmt.Fprintln(diag, "Abre una terminal interactiva para autorizar la sesión.")
		return 1
	}
	e := u.start(ctx)
	if ctx.Err() != nil || errors.Is(e, context.Canceled) {
		fmt.Fprintln(diag, "Sesión cancelada.")
		return 130
	}
	if e == nil || e == io.EOF {
		return 0
	}
	fmt.Fprintln(diag, reviewError(e))
	return 1
}
func reviewFailureCode(err error) string {
	if code := review.AssessmentCode(err); code != "" {
		return code
	}
	switch {
	case errors.Is(err, agent.ErrMaxTurns):
		return "turn_limit"
	case errors.Is(err, context.Canceled):
		return "cancelled"
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, agent.TimedOut):
		return "timeout"
	case errors.Is(err, review.ErrSelection):
		return "selection"
	case errors.Is(err, consent.ErrDenied), errors.Is(err, workspace.ErrDenied):
		return "denied"
	case errors.Is(err, agent.RateLimited):
		return "rate_limit"
	case errors.Is(err, agent.Unavailable):
		return "unavailable"
	}
	return "other"
}

func reviewError(e error) string {
	if errors.Is(e, review.ErrAssessment) {
		return "No pude validar el informe. Intenta una revisión más específica."
	}
	switch e {
	case errChoice:
		return "Esa opción no está disponible."
	case agent.AccessRejected, provider.CatalogStatus(400), provider.CatalogStatus(401), provider.CatalogStatus(403):
		return "El proveedor rechazó el acceso. Revisa tu clave con poli auth login."
	case agent.RateLimited, provider.CatalogStatus(429):
		return "Alcanzaste el límite de solicitudes. Revisa tu cuota."
	case agent.Unavailable, provider.CatalogStatus(503), provider.ErrCatalog:
		return "El proveedor no está disponible. Inténtalo más tarde."
	case agent.TimedOut:
		return "Se agotó el tiempo de espera. Vuelve a intentarlo."
	case review.ErrSelection:
		return "No pude identificar la actividad. Consulta poli tasks."
	case io.ErrShortBuffer:
		return "La entrada supera el límite de 4096 bytes."
	case agent.UnknownModel, provider.ErrUnavailableModel:
		return "El modelo no aparece en el catálogo. Consulta poli models."
	case review.ErrModel:
		return loginRequired
	case consent.ErrDenied, consent.ErrRequired, workspace.ErrDenied:
		return "No se autorizó el acceso o el envío."
	case agent.ErrMaxTurns:
		return "La revisión quedó incompleta al alcanzar el límite de consultas."
	}
	return "No pude completar la operación. Revisa tu conexión y la actividad seleccionada."
}
func (u *reviewUI) resolveClient(ctx context.Context) (agent.Provider, error) {
	if u.d.ReviewClient != nil {
		if err := u.resolve(ctx); err != nil {
			return nil, err
		}
		return u.d.ReviewClient(ctx, u.model)
	}
	service, e := u.d.Provider()
	if e != nil {
		return nil, e
	}
	p, has, e := service.Status(ctx)
	if e != nil {
		return nil, e
	}
	info, ok := service.Provider(p.Provider)
	if !ok {
		return nil, review.ErrModel
	}
	if err := u.resolve(ctx); err != nil {
		return nil, err
	}
	key := ""
	if !has {
		key, e = u.ask(fmt.Sprintf("Introduce una clave temporal para consultar el catálogo de %s o pulsa Enter para salir: ", info.DisplayName), true)
		if e != nil {
			return nil, e
		}
		if key == "" {
			return nil, review.ErrModel
		}
	}
	return service.ReviewClient(ctx, u.model, key)
}
func (u *reviewUI) start(ctx context.Context) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	client, e := u.resolveClient(ctx)
	if e != nil {
		return e
	}
	t, ok := client.(interface{ Target() consent.Target })
	if !ok {
		return review.ErrModel
	}
	if c, ok := client.(interface{ OnRetry(func()) }); ok {
		c.OnRetry(func() { fmt.Fprintln(u.diag, "El proveedor está ocupado. Se reintentará la consulta.") })
	}
	p := permission{ui: u, target: t.Target()}
	o := review.Options{Activity: u.activity, Agent: agent.Config{Provider: client}, Files: u.req.Mode != review.General, LocalLink: u.link, Confirm: p.confirm, Approve: p.approve}
	s, e := u.service.Open(ctx, u.req, o)
	if p.err != nil {
		return p.err
	}
	if e != nil && p.asked && !p.accepted && p.root != "" && u.req.Mode == review.Academic && ctx.Err() == nil {
		fmt.Fprintln(u.diag, "Puedes continuar solo con la actividad.")
		p = permission{ui: u, target: t.Target()}
		o.Files = false
		s, e = u.service.Open(ctx, u.req, o)
		if p.err != nil {
			return p.err
		}
	}
	if e != nil {
		return e
	}
	defer s.Close()
	if u.req.Mode != review.General || u.question != "" {
		if e = u.turn(ctx, s, u.question, u.req.Mode != review.General); e != nil {
			return e
		}
	}
	fmt.Fprintln(u.diag, "Escribe tu pregunta o usa /help para ver las opciones.")
	for ctx.Err() == nil {
		line, e := u.ask("> ", false)
		if e != nil {
			return e
		}
		switch line {
		case "":
			continue
		case "/exit", "/quit":
			return nil
		case "/help":
			fmt.Fprintln(u.out, "/review [pregunta]  Volver a evaluar\n/status  Ver la sesión\n/exit o /quit  Salir")
			continue
		case "/status":
			u.summary(u.out, p.target)
			if p.root == "" {
				fmt.Fprintln(u.out, "Sin acceso local.")
			} else {
				fmt.Fprintln(u.out, "Lectura autorizada:", clean(strings.Join(p.paths, ", ")))
			}
			continue
		}
		question, repeat := reviewRequest(line)
		if strings.HasPrefix(line, "/") && !repeat {
			fmt.Fprintln(u.diag, "Consulta los comandos con /help.")
			continue
		}
		if repeat && u.req.Mode == review.General {
			fmt.Fprintln(u.diag, "Para revisar archivos, inicia poli review --local.")
			continue
		}
		if e = u.turn(ctx, s, question, repeat); e != nil {
			return e
		}
	}
	return ctx.Err()
}

// A bare request for another pass has the same scope as /review.
// Keep any specific question intact so it cannot trigger a full estimate.
func reviewRequest(line string) (string, bool) {
	if line == "/review" || strings.HasPrefix(line, "/review ") {
		return strings.TrimSpace(strings.TrimPrefix(line, "/review")), true
	}
	if strings.HasPrefix(line, "/") {
		return line, false
	}
	normalized := strings.Trim(strings.ToLower(line), " ¿?¡!.,")
	normalized = strings.TrimPrefix(normalized, "ya terminé, ")
	normalized = strings.TrimPrefix(normalized, "por favor, ")
	normalized = strings.TrimSuffix(normalized, ", por favor")
	for _, phrase := range []string{"revísalo otra vez", "revisalo otra vez", "revisa los cambios", "vuelve a evaluar", "revísalo nuevamente"} {
		if normalized == phrase {
			return "", true
		}
		if strings.Contains(normalized, phrase) {
			return line, true
		}
	}
	return line, false
}

func (u *reviewUI) turn(ctx context.Context, s *review.Session, line string, evaluate bool) (err error) {
	if notify := u.d.ReviewFailure; notify != nil {
		defer func() {
			if err == nil {
				return
			}
			stage := "follow_up"
			if evaluate {
				stage = "assessment"
			}
			notify(stage, reviewFailureCode(err))
		}()
	}
	if evaluate {
		fmt.Fprintln(u.diag, "Revisando los requisitos...")
		r, e := s.Evaluate(ctx, review.EvaluationRequest{Question: line})
		if e != nil {
			return e
		}
		fmt.Fprintln(u.diag, "Preparando el informe...")
		if notify := u.d.ReviewFailure; notify != nil {
			for _, code := range r.Rejections {
				notify("finding", code)
			}
		}
		u.report(r)
		return nil
	}
	fmt.Fprintln(u.diag, "Analizando tu consulta...")
	result, e := s.Send(ctx, line)
	if e != nil {
		return e
	}
	for _, l := range strings.Split(result.Reply, "\n") {
		fmt.Fprintln(u.out, safeText(l))
	}
	return nil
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
