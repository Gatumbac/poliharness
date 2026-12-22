package tui

import (
	"context"
	"errors"

	tea "charm.land/bubbletea/v2"
	a "github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/config"
	"github.com/Gatumbac/poliharness/internal/credentials"
	"github.com/Gatumbac/poliharness/internal/interaction"
)

const (
	tokenEntry screen = 80 + iota
	tokenStorage
	tokenConsent
	campusLogout
	verifyToken
	restoreCampus
	keepToken
	saveToken
	forgetToken
	campusDemo
)

type campusUI struct {
	session      *interaction.AcademicSession
	campusStatus interaction.AcademicStatus
	attempt      uint64
	task         screen
	message      string
	startup      bool
}

func (m model) secretScreen() bool { return m.screen == keyEntry || m.screen == tokenEntry }
func (m model) secretTarget() screen {
	if m.screen == tokenEntry {
		return verifyToken
	}
	return catalog
}
func (m model) connected() bool { return m.campusStatus.State == interaction.Connected }
func (m model) campusLabel() string {
	switch {
	case m.session == nil && m.source == a.ESPOL:
		return "No disponible en esta versión"
	case m.connected() && m.campusStatus.Temporary:
		return "Conectada (solo esta sesión)"
	case m.connected():
		return "Conectada (token guardado)"
	case m.campusStatus.State == interaction.Expired:
		return "Sesión expirada. Vuelve a conectarte"
	case m.campusStatus.Stored:
		return "Token guardado sin comprobar"
	case m.source == a.Demo:
		return "Demostración"
	}
	return "Sin conectar"
}
func (m model) campusHomeLabel() string {
	if m.connected() && !m.campusStatus.Temporary {
		return "Conectada"
	}
	return m.campusLabel()
}
func (m model) campusHome() string {
	if m.saved != a.ESPOL && !m.connected() && m.message == "" {
		return ""
	}
	s := "Aula Virtual Espol: " + m.connectionState(m.campusHomeLabel())
	if m.campusPanel() && m.stale == "" && !m.snap.FetchedAt.IsZero() {
		stamp := "    Actualizado: " + m.snap.FetchedAt.Format("15:04")
		if m.inline {
			stamp = m.theme.tint(m.theme.colors.secondary, stamp)
		}
		s += stamp
	}
	if m.message != "" {
		s += "\n" + m.message
	}
	if m.campusPanel() {
		if m.notice != "" {
			s += "\n" + m.notice
		}
		if m.stale != "" {
			fresh := m.freshness()
			if m.inline {
				fresh = m.theme.tint(m.theme.colors.warning, fresh)
			}
			s += "\n" + fresh
		}
	}
	return s + "\n"
}
func (m model) campusPage() page {
	if m.task != 0 {
		if m.task == verifyToken || m.task == restoreCampus {
			return page{body: m.statusLine("Comprobando tu cuenta de Aula Virtual Espol…")}
		}
		return page{body: m.statusLine("Actualizando la conexión académica…")}
	}
	switch m.screen {
	case tokenEntry:
		title := "Conectar Aula Virtual Espol"
		if m.connected() || m.campusStatus.Stored {
			title = "Actualizar token de Aula Virtual Espol\nUsa un token de la misma cuenta. Tu conexión se conservará hasta confirmar el cambio."
		}
		mask := ""
		if !m.inline {
			mask = " " + m.secret.mask()
		}
		return page{body: title + "\n\nPara uso individual, busca el token personal en la configuración de tu cuenta en https://aulavirtual.espol.edu.ec. Poli lo comprobará en ese sitio. Nunca introduzcas tu contraseña institucional.\n\nToken (oculto)" + mask}
	case tokenStorage:
		body := "Cuenta verificada. ¿Cómo quieres conservar la conexión?"
		if m.campusStatus.Stored {
			body += "\nLa opción temporal conserva el token anterior para el próximo inicio."
		}
		return page{body, []choice{{"Solo durante esta sesión", keepToken}, {"Guardar en este equipo", tokenConsent}, {"Cancelar", academic}}}
	case tokenConsent:
		return page{"Poli guardará el token en un archivo privado sin cifrar. Otros programas que se ejecuten con tu usuario podrían leerlo.\n\n¿Quieres guardar el token?", []choice{{"No, volver", tokenStorage}, {"Sí, guardar el token", saveToken}}}
	case campusLogout:
		body := "Se cerrará la conexión temporal."
		if m.campusStatus.Stored {
			body = "Poli eliminará el token de este equipo y cerrará cualquier conexión activa."
		}
		return page{body + " El token podría seguir siendo válido en Aula Virtual. Tus archivos y vínculos se conservarán.\n\n¿Quieres desconectar Aula Virtual Espol?", []choice{{"No, volver", academic}, {"Sí, desconectar", forgetToken}}}
	}
	p := page{body: "Aula Virtual Espol\n\n" + m.campusLabel()}
	if m.message != "" {
		p.body += "\n" + m.message
	}
	add := func(label string, t screen) { p.choices = append(p.choices, choice{label, t}) }
	if m.session == nil {
		p.body = "La conexión con Aula Virtual Espol todavía no está disponible en esta versión."
	} else {
		if m.campusStatus.Stored && !m.connected() {
			add("Comprobar conexión", restoreCampus)
		}
		label := "Conectar Aula Virtual Espol"
		if m.connected() || m.campusStatus.Stored {
			label = "Actualizar token"
		} else if m.campusStatus.State == interaction.Expired {
			label = "Volver a conectar"
		}
		add(label, tokenEntry)
	}
	p.body += "\nLa demostración usa materias y actividades simuladas."
	if m.connected() || m.campusStatus.Stored || m.source == a.ESPOL {
		add("Explorar la demostración", campusDemo)
		if m.session != nil {
			add("Desconectar cuenta", campusLogout)
		}
	} else {
		add("Usar datos de demostración", useDemo)
		add("Continuar sin conexión académica", omit)
	}
	add("Volver", previous)
	return p
}

type campusResult struct {
	id, g                 uint64
	campusStatus          interaction.AcademicStatus
	err, preference, read error
}

func (m *model) startCampus() tea.Cmd {
	if m.session == nil {
		return nil
	}
	var err error
	m.campusStatus, err = m.session.Status(m.ctx)
	if err != nil {
		m.message = "No se pudo leer la credencial académica."
		return nil
	}
	if m.saved == a.ESPOL && m.campusStatus.Stored {
		m.startup = true
		return m.campusAction(restoreCampus)
	}
	return nil
}
func (m *model) abandonToken() {
	if m.attempt != 0 {
		m.session.CancelLogin(m.attempt)
		m.attempt = 0
	}
	m.secret.clear()
}
func (m *model) campusAction(target screen) tea.Cmd {
	m.focus, m.scroll = 0, 0
	m.message = ""
	switch target {
	case academic:
		m.abandonToken()
		m.screen = academic
		return nil
	case tokenEntry, tokenStorage, tokenConsent, campusLogout:
		m.screen = target
		return nil
	case campusDemo:
		m.navigation = navigation{position: position{screen: local}}
		return m.route(preview)
	}
	m.operation++
	m.task, m.busy = target, true
	ctx, cancel := context.WithCancel(m.ctx)
	m.cancel = cancel
	r := campusResult{id: m.operation}
	session, g, campusStatus, service := m.session, m.attempt, m.campusStatus, m.service
	secret := m.secret.take()
	done := make(chan campusResult, 1)
	m.workers.Go(func() {
		defer clear(secret)
		switch target {
		case restoreCampus:
			r.err = session.Restore(ctx)
		case verifyToken:
			r.g, r.err = session.BeginLogin(ctx, secret)
		case keepToken, saveToken:
			r.err = session.CommitLogin(ctx, g, target == saveToken)
		case forgetToken:
			r.err = session.LogoutObserved(ctx, campusStatus)
		}
		// Once committed, reconcile local state even if the interaction was canceled.
		localCtx := context.WithoutCancel(ctx)
		if r.err == nil && (target == saveToken || target == forgetToken) {
			dir, e := service.Directory()
			if e == nil {
				e = config.SelectAcademicSource(localCtx, dir, target == saveToken)
			}
			r.preference = e
		}
		r.campusStatus, r.read = session.Status(localCtx)
		done <- r
	})
	return m.withSpinner(func() tea.Msg { return <-done })
}

func (m *model) applyCampus(r campusResult) {
	if !m.busy || r.id != m.operation {
		if r.g != 0 {
			m.session.CancelLogin(r.g)
		}
		return
	}
	task, initial := m.task, m.startup
	m.cancel()
	m.cancel = nil
	m.busy, m.startup, m.task = false, false, 0
	m.syncSpinner()
	if m.aborted && task == verifyToken {
		r.err = context.Canceled
		if r.g != 0 {
			m.session.CancelLogin(r.g)
			r.g = 0
			r.campusStatus, r.read = m.session.Status(m.ctx)
		}
	}
	m.aborted = false
	m.campusStatus = r.campusStatus
	if m.lifetime != nil && m.lifetime.Err() != nil {
		m.access = interaction.AcademicAccess{}
		m.lifetime = nil
		m.suspended = nil
		m.dashboard = dashboard{data: m.base}
		m.drafts = nil
		m.endChat()
		m.history = []position{{screen: local}}
		if !m.completed {
			m.history[0].screen = welcome
		}
	}
	m.attempt = 0
	if !initial {
		m.screen = academic
	}
	if r.err != nil {
		if r.g != 0 {
			m.session.CancelLogin(r.g)
		}
		switch {
		case errors.Is(r.err, context.Canceled):
			m.message = "Comprobación cancelada."
		case errors.Is(r.err, interaction.ErrAcademicIdentity):
			m.message = "El token pertenece a otra cuenta. Desconecta primero la cuenta actual."
		case errors.Is(r.err, credentials.ErrConflict):
			m.message = "La credencial cambió en otro proceso. Revisa el estado antes de continuar."
		case errors.Is(r.err, a.ErrExpired) && task == restoreCampus:
			m.message = "Tu sesión expiró. Genera un nuevo token en https://aulavirtual.espol.edu.ec/profile/settings y vuelve a conectarte."
		case errors.Is(r.err, a.ErrExpired):
			m.message = "Aula Virtual Espol rechazó el token. Comprueba que sigue vigente."
		case errors.Is(r.err, a.ErrForbidden):
			m.message = "Aula Virtual Espol denegó el acceso."
		case task == saveToken || task == forgetToken:
			m.message = "No se pudo actualizar el token en este equipo."
		default:
			m.message = "No pudimos comprobar tu cuenta. Revisa tu conexión e inténtalo de nuevo."
		}
		if m.connected() && task != forgetToken {
			m.message += " Tu conexión anterior se conserva."
		}
	} else if task == verifyToken {
		m.attempt = r.g
		m.screen = tokenStorage
	} else {
		if !initial {
			m.screen = setup
		}
		if task == saveToken || task == forgetToken {
			if r.preference == nil {
				if task == saveToken {
					m.saved = a.ESPOL
				} else if m.saved == a.ESPOL {
					m.saved = ""
				}
				m.source = m.saved
			} else {
				m.message = "La conexión cambió, pero no pudimos actualizar la fuente predeterminada."
			}
		}
		if task == forgetToken && r.preference == nil {
			m.message = "Desconectaste Aula Virtual Espol de este equipo."
		}
		if m.connected() {
			m.drafts = nil
			m.endChat()
			m.dashboard = dashboard{data: m.base}
		}
	}
	if r.read != nil {
		m.message = "No se pudo comprobar el estado de la credencial local."
	}
}
func (m model) messageLine() string {
	if m.message == "" {
		return ""
	}
	return "\n" + m.message
}

func (m model) connectionState(label string) string {
	if !m.inline {
		return label
	}
	color := m.theme.colors.secondary
	switch {
	case m.connected():
		color = m.theme.colors.success
	case m.campusStatus.State == interaction.Expired:
		color = m.theme.colors.failure
	case m.campusStatus.Stored:
		color = m.theme.colors.warning
	}
	return m.theme.tint(color, label)
}
