package tui

import (
	tea "charm.land/bubbletea/v2"
	"context"
	"errors"
	"fmt"
	"github.com/Gatumbac/poliharness/internal/interaction"
	"github.com/Gatumbac/poliharness/internal/provider"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	academic screen = 30 + iota
	useDemo
	omit
	finish
	manage
	providers
	keyEntry
	catalog
	selectItem
	storage
	warning
	commitMemory
	commitFile
	changeModel
	updateKey
	disconnect
	remove
	success
	failed
	more
	less
)

type settings struct {
	service                 *interaction.Connections
	account                 interaction.Account
	source, saved           string
	completed               bool
	selected                provider.Info
	models                  []string
	filter, modelID, notice string
	offset                  int
	changing                bool
	secret                  *secretInput
	busy, aborted           bool
	release                 context.CancelFunc
	operation               uint64
}

func (m *model) startSettings(c *interaction.Connections) {
	if c == nil {
		return
	}
	m.service = c
	m.session = c.Campus
	m.secret = new(secretInput)
	p, e := c.Onboarding(m.ctx)
	if e != nil {
		m.notice = "No se pudo leer la configuración inicial."
		return
	}
	m.source = p.AcademicSource
	m.saved = m.source
	m.completed = p.Completed
	if p.Completed {
		m.screen = local
		m.account, e = c.Status(m.ctx)
		if e != nil {
			m.notice = "No se pudo leer la conexión guardada."
		}
	}
}
func (s settings) summary() string {
	a := s.account
	if a.Active.ID == "" {
		return "Sin conectar"
	}
	state := "Requiere clave"
	if a.Present {
		state = "Clave guardada en este equipo"
		if a.Memory {
			state = "Clave temporal"
		}
	}
	return a.Active.DisplayName + "    " + a.Model + "\n" + state
}
func (s settings) matches() []string {
	if s.filter == "" {
		return s.models
	}
	var out []string
	for _, id := range s.models {
		if strings.Contains(strings.ToLower(id), strings.ToLower(s.filter)) {
			out = append(out, id)
		}
	}
	return out
}
func (m model) accountPage() page {
	s := m.settings
	if m.task != 0 || m.screen >= tokenEntry || m.screen == academic && !m.busy {
		return m.campusPage()
	}
	if s.busy {
		if m.screen == keyEntry || m.screen == manage {
			return page{body: m.statusLine("Consultando el proveedor…")}
		}
		return page{body: m.statusLine("Actualizando la conexión…")}
	}
	switch m.screen {
	case setup:
		src := m.campusLabel()
		if s.source == "demo" && !m.connected() {
			src = "Demostración"
		}
		if m.inline {
			body := "Configura tus conexiones\n\n" + m.theme.emphasis("Aula Virtual Espol") + "\n" + m.connectionState(src) + "\n\n" + m.theme.emphasis("Proveedor de IA") + "\n" + s.summary() + "\n"
			if s.notice != "" {
				body += m.theme.tint(m.theme.colors.warning, s.notice) + "\n"
			}
			return page{body + "Ambas conexiones son opcionales." + m.messageLine(), []choice{{"Aula Virtual Espol", academic}, {"Proveedor de IA", manage}, {"Continuar", finish}}}
		}
		return page{"Configura tus conexiones\n\nAula Virtual Espol: " + src + "\nProveedor de IA: " + s.summary() + "\n" + s.notice + "\nAmbas conexiones son opcionales." + m.messageLine(), []choice{{"Aula Virtual Espol", academic}, {"Proveedor de IA", manage}, {"Continuar", finish}}}
	case manage:
		return page{s.summary(), []choice{{"Cambiar modelo", changeModel}, {"Cambiar proveedor", providers}, {"Actualizar clave API", updateKey}, {"Desconectar", disconnect}, goBack}}
	case providers:
		p := page{body: "Elige un proveedor de IA\n\nNecesitarás una clave API. El uso del modelo puede generar cargos."}
		for _, a := range s.account.Providers {
			p.choices = append(p.choices, choice{a.DisplayName, keyEntry})
		}
		p.choices = append(p.choices, goBack)
		return p
	case keyEntry:
		mask := ""
		if !m.inline {
			mask = strings.TrimRight(" "+s.secret.mask(), " ")
		}
		return page{body: "Conectar " + s.selected.DisplayName + "\n\nObtén tu clave en " + s.selected.CredentialURL + "\n\nPoli enviará la clave a " + s.selected.CredentialTarget + " para comprobar el acceso y consultar los modelos.\n\nClave API (oculta)" + mask}
	case catalog:
		ids := s.matches()
		p := page{body: fmt.Sprintf("%s: Elige un modelo\nLos precios y límites dependen del proveedor.\nBuscar (/buscar en modo lineal)%s\n%d resultados", s.selected.DisplayName, strings.TrimRight(" "+s.filter, " "), len(ids))}
		if m.inline {
			p.body = fmt.Sprintf("Modelos de %s\nLos precios y límites dependen del proveedor.\n%d resultados", s.selected.DisplayName, len(ids))
			if len(ids) == 0 {
				p.body += "\nSin coincidencias. Borra parte de la búsqueda."
			}
		}
		if len(ids) == 1 {
			p.body = strings.TrimSuffix(p.body, "resultados") + "resultado"
		}
		if s.notice != "" {
			p.body += "\n" + s.notice
		}
		for _, id := range ids[s.offset:min(len(ids), s.offset+4)] {
			p.choices = append(p.choices, choice{id, selectItem})
		}
		if s.offset+4 < len(ids) {
			p.choices = append(p.choices, choice{"Siguiente página", more})
		}
		if s.offset > 0 {
			p.choices = append(p.choices, choice{"Página anterior", less})
		}
		if len(ids) == 0 {
			p.choices = []choice{goBack}
		}
		return p
	case storage:
		return page{s.modelID + "\n\n¿Cómo quieres conservar tu clave?\nLa clave temporal se descarta al cerrar Poli.", []choice{{"Solo durante esta sesión", commitMemory}, {"Guardarla en este equipo", warning}}}
	case warning:
		return page{"Guardar la clave en este equipo\n\nSe guardará sin cifrar en un archivo privado. Otros programas de tu usuario y las copias de seguridad podrían acceder a ella.", []choice{{"Cancelar", previous}, {"Guardar la clave", commitFile}}}
	case disconnect:
		body := "Se eliminará la clave local de " + s.account.Active.DisplayName + ". Seguirá existiendo en el proveedor."
		if s.account.Memory {
			body = "Se descartará la clave temporal. Cualquier conexión guardada se conservará."
		}
		return page{body, []choice{{"Cancelar", previous}, {"Desconectar", remove}}}
	case success:
		return page{"Conexión actualizada\n\n" + s.summary() + "\n\nEl proveedor puede cobrar por el uso del modelo.", []choice{{"Continuar", setup}}}
	case failed:
		return page{s.notice, []choice{{"Volver a conexiones", setup}, {"Continuar sin guardar", home}}}
	}
	return page{}
}

type accountResult struct {
	settings
	target screen
	err    error
}

func (m *model) accountAction(action screen) tea.Cmd {
	s := m.settings
	if action == previous {
		switch m.screen {
		case setup:
			m.source = m.saved
			m.notice = ""
			m.visit(previous)
			return m.ensurePanel()
		case warning:
			action = storage
		case disconnect:
			action = manage
		case keyEntry:
			m.secret.clear()
			action = providers
		default:
			action = setup
		}
	}
	if action == setup && m.screen < academic && m.screen != setup {
		m.visit(setup)
	}
	m.focus = 0
	m.scroll = 0
	switch action {
	case useDemo:
		m.source = "demo"
		action = setup
	case omit:
		m.source = ""
		action = setup
	case manage:
		if !s.account.Present {
			action = providers
		}
	case updateKey:
		m.selected = s.account.Active
		action = keyEntry
	case more:
		m.offset += 4
		action = catalog
	case less:
		m.offset -= 4
		action = catalog
	case selectItem:
		if s.changing {
			action = commitMemory
		} else {
			action = storage
		}
	}
	switch action {
	case setup, finish, changeModel, commitMemory, commitFile, remove:
	case catalog:
		if m.screen == catalog {
			m.screen = action
			return nil
		}
	default:
		m.screen = action
		return nil
	}
	var secret []byte
	if action == catalog {
		secret = m.secret.take()
	}
	if action == setup {
		m.releaseAttempt()
		m.filter = ""
		m.models = nil
		m.offset = 0
		m.notice = ""
	}
	m.operation++
	s = m.settings
	ctx, cancel := context.WithCancel(m.ctx)
	m.cancel = cancel
	m.busy = true
	done := make(chan accountResult, 1)
	m.workers.Go(func() {
		r := accountResult{settings: s, target: action}
		r.release = nil
		r.service = nil
		r.secret = nil
		defer func() { done <- r }()
		switch action {
		case finish:
			r.err = s.service.Complete(ctx, s.source, s.saved)
			r.target = local
		case catalog, changeModel:
			r.changing = action == changeModel
			id := s.selected.ID
			if r.changing {
				id = ""
				r.selected = s.account.Active
			}
			r.models, r.err = s.service.Catalog(ctx, id, secret)
			r.target = catalog
			r.filter = ""
			r.offset = 0
			return
		case commitMemory, commitFile:
			r.err = s.service.Commit(ctx, s.modelID, action == commitFile)
			r.target = success
		case remove:
			r.err = s.service.Disconnect(ctx, s.account)
			r.target = success
		}
		if r.err == nil && action != finish {
			r.account, r.err = s.service.Status(ctx)
			if action == setup && r.err != nil && ctx.Err() == nil {
				r.notice = "No se pudo leer la configuración de IA."
				r.err = nil
			}
		}
	})
	return m.withSpinner(func() tea.Msg { return <-done })
}
func (m *model) applyAccount(r accountResult) {
	if !m.busy || r.operation != m.operation {
		return
	}
	aborted := m.aborted
	m.busy = false
	m.aborted = false
	m.syncSpinner()
	if r.target != catalog || r.err != nil || aborted {
		m.cancel()
		if m.release != nil {
			m.release()
			m.release = nil
		}
	} else {
		r.release = m.cancel
	}
	m.cancel = nil
	if r.err != nil || aborted && r.target == catalog {
		m.releaseAttempt()
		m.screen = failed
		m.focus = 0
		m.notice = connectionError(r.err)
		if r.target == local {
			m.notice = "No se pudo guardar la configuración inicial. Puedes continuar sin guardarla."
		}
		if aborted && !errors.Is(r.err, provider.ErrRestore) {
			m.notice = "Operación cancelada. Vuelve a consultar el estado de la conexión."
		}
		return
	}
	r.service = m.service
	r.secret = m.secret
	m.settings = r.settings
	m.screen = r.target
	if r.target == catalog && m.changing {
		for i, id := range m.models {
			if id == m.account.Model {
				m.offset = i / 4 * 4
				m.focus = i % 4
				return
			}
		}
		m.notice = "El modelo anterior ya no está disponible. Elige otro."
	}
	if r.target == local {
		if m.saved != m.source && !m.connected() {
			m.dashboard = dashboard{data: m.data}
		}
		m.completed = true
		m.saved = m.source
		m.navigation = navigation{position: position{screen: local}}
	}
}
func connectionError(err error) string {
	switch err {
	case provider.ErrRestore:
		return "No se pudo recuperar la conexión anterior. Vuelve a conectar tu cuenta."
	case provider.CatalogStatus(400), provider.CatalogStatus(401), provider.CatalogStatus(403):
		return "El proveedor rechazó la solicitud. Revisa tu clave."
	case provider.CatalogStatus(429):
		return "El proveedor ha limitado las solicitudes. Inténtalo más tarde."
	case interaction.ErrEmpty:
		return "No encontramos modelos compatibles."
	case provider.ErrCatalog, provider.CatalogStatus(503):
		return "No se pudieron consultar los modelos. Revisa tu conexión."
	}
	return "No se pudo completar la operación. Revisa la configuración privada y vuelve a intentarlo."
}
func safeInput(s string) bool {
	return utf8.ValidString(s) && strings.IndexFunc(s, func(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) }) < 0
}

func (m *model) releaseAttempt() {
	if m.release != nil {
		m.release()
		m.release = nil
	}
	m.service.Cancel()
}
func (m *model) route(target screen) tea.Cmd {
	if target >= policies || m.screen >= policies && target == previous {
		m.visit(target)
		return nil
	}
	if m.screen >= policies {
		for m.screen >= policies {
			m.visit(previous)
		}
	}
	if m.screen >= tokenEntry && target == previous {
		target = academic
		if m.screen == tokenConsent {
			target = tokenStorage
		}
	}
	if target == home || target == example {
		if m.session != nil {
			m.abandonToken()
		}
	}
	if target >= tokenEntry || target == academic {
		return m.campusAction(target)
	}
	if target == openChat {
		m.chat.menu = false
		return nil
	}
	if target == askActivity || target == reviewActivity {
		if target == reviewActivity {
			m.chat.intent = "/review"
		}
		m.navigation = navigation{position: position{screen: local}}
		m.chat.menu = false
		return m.pickActivity(m.detail.Assignment)
	}
	if target == setup || target == example || target == selectLink || target == skipLink || target == preview || target == refresh {
		m.endChat()
	}
	if m.data.Now != nil {
		if cmd, ok := m.panelAction(target); ok {
			return cmd
		}
	}
	if m.service == nil {
		return m.choose(target)
	}
	if target == home || target == example {
		m.source = m.saved
		m.secret.clear()
		m.releaseAttempt()
		if m.screen >= academic || m.screen == setup || target == home {
			fallback := m.screen == failed
			m.discard()
			m.navigation = navigation{}
			if m.completed || fallback {
				m.screen = local
			}
		}
		if target == home {
			return m.ensurePanel()
		}
	}
	if m.screen == welcome && target == local {
		m.source = m.saved
		target = finish
	}
	if target == setup && m.screen == example {
		m.discard()
		m.visit(previous)
	}
	if target == keyEntry {
		m.selected = m.account.Providers[m.focus]
	}
	if target == selectItem {
		m.modelID = m.matches()[m.offset+m.focus]
	}
	if target == setup || target >= academic || m.screen >= academic || m.screen == setup {
		return m.accountAction(target)
	}
	return m.choose(target)
}
