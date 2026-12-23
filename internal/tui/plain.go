package tui

import (
	"bufio"
	"bytes"
	tea "charm.land/bubbletea/v2"
	"context"
	"fmt"
	"github.com/Gatumbac/poliharness/internal/demo"
	"github.com/Gatumbac/poliharness/internal/interaction"
	"github.com/muesli/cancelreader"
	"golang.org/x/term"
	"io"
	"os"
	"strconv"
	"strings"
	"sync"
)

func RunPlain(ctx context.Context, in *os.File, out io.Writer, factory demo.Factory, connections ...*interaction.Connections) error {
	var c *interaction.Connections
	if len(connections) > 0 {
		c = connections[0]
	}
	return RunPlainPanel(ctx, in, out, factory, c, interaction.Coursework{})
}
func RunPlainPanel(ctx context.Context, in *os.File, out io.Writer, factory demo.Factory, c *interaction.Connections, data interaction.Coursework) error {
	reader, err := cancelreader.NewReader(in)
	if err != nil {
		return err
	}
	defer reader.Close()
	done := make(chan struct{})
	stop := context.AfterFunc(ctx, func() { reader.Cancel(); close(done) })
	defer func() {
		if !stop() {
			<-done
		}
	}()
	return plainLoop(ctx, reader, out, factory, in, c, data)
}

func plain(ctx context.Context, in io.Reader, out io.Writer, factory demo.Factory) error {
	return plainLoop(ctx, in, out, factory, nil, nil, interaction.Coursework{})
}

type singleByte struct{ io.Reader }

func (s singleByte) Read(p []byte) (int, error) { return s.Reader.Read(p[:min(len(p), 1)]) }
func plainLoop(ctx context.Context, in io.Reader, out io.Writer, factory demo.Factory, file *os.File, c *interaction.Connections, data interaction.Coursework) error {
	const limit = 4096
	r := bufio.NewReaderSize(singleByte{in}, limit+2)
	m := model{terminal: file, ctx: ctx, workers: new(sync.WaitGroup), factory: factory}
	if c != nil {
		m.startSettings(c)
		defer c.Cancel()
		defer m.secret.clear()
	}
	if m.session != nil {
		defer m.session.Close()
	}
	defer m.workers.Wait()
	defer m.discard()
	defer m.endChat()
	m.useCoursework(data)
	if cmd := m.ensurePanel(); cmd != nil {
		m.acceptPanel(cmd().(panelResult))
	}
	if cmd := m.startCampus(); cmd != nil {
		if err := m.waitCampus(file, out, cmd); err != nil {
			return err
		}
	}
	if cmd := m.ensurePanel(); cmd != nil {
		if err := m.waitCampus(file, out, cmd); err != nil {
			return err
		}
	}
	msg := "PoliHarness\n\n" + m.linear()
	for ctx.Err() == nil {
		if !m.checkCampus() {
			msg = m.linear()
		}
		if m.secretScreen() {
			target, e := m.hidden(file, in, out)
			if e == io.EOF {
				return nil
			}
			if e != nil {
				return e
			}
			if err := m.plainAction(file, out, target); err != nil {
				return err
			}
			msg = m.linear()
			continue
		}
		if _, err := io.WriteString(out, msg+"> "); err != nil {
			return err
		}
		line, err := r.ReadSlice('\n')
		if err == bufio.ErrBufferFull {
			for err == bufio.ErrBufferFull {
				_, err = r.ReadSlice('\n')
			}
			if err != nil && err != io.EOF {
				return err
			}
			if m.writing() {
				m.chat.multi = false
				m.chat.draft = ""
				m.chat.cursor = 0
			}
			msg = "La línea supera el límite de 4096 bytes.\n"
			continue
		}
		if err != nil && err != io.EOF {
			return err
		}
		if err == io.EOF && len(line) == 0 {
			return nil
		}
		line = bytes.TrimSuffix(bytes.TrimSuffix(line, []byte("\n")), []byte("\r"))
		if len(line) > limit {
			if m.writing() {
				m.chat.multi = false
				m.chat.draft = ""
				m.chat.cursor = 0
			}
			msg = "La línea supera el límite de 4096 bytes.\n"
			continue
		}
		if !m.checkCampus() {
			msg = m.linear()
			continue
		}
		input := string(bytes.TrimSpace(line))
		if m.linkShortcut() && (input == "/link" || input == "/links" || input == "/unlink") {
			m.chat.linksOnly = true
			m.chat.menu = false
		}
		if m.writing() {
			if err := m.plainTurn(string(line), out); err != nil {
				return err
			}
			if m.exiting {
				return nil
			}
			msg = m.linear()
			continue
		}
		if m.screen == catalog && (input == "/buscar" || strings.HasPrefix(input, "/buscar ")) {
			q := strings.TrimSpace(strings.TrimPrefix(input, "/buscar"))
			if safeInput(q) && len(q) <= 128 {
				m.filter = q
				m.offset = 0
				m.focus = 0
			}
			msg = m.linear()
			continue
		}
		var target screen
		switch input {
		case "/exit", "/quit":
			return nil
		case "/help":
			msg = "Elige un número. /back Volver    /home Inicio    /demo Demostración    /courses Materias    /tasks Actividades    /week Semana    /refresh Actualizar    /connections Conexiones    /exit o /quit Salir\n" + m.linear()
			continue
		case "/refresh":
			if !m.onPanel() || !m.active() {
				msg = m.linear()
				continue
			}
			target = refresh
		case "/courses", "/week", "/tasks", "/connections":
			if !m.onPanel() || (!m.active() && input != "/connections") || m.snap.Tasks == nil && input != "/connections" && !(input == "/courses" && m.snap.Courses != nil) {
				msg = "Vuelve al inicio y elige una fuente académica.\n" + m.linear()
				continue
			}
			target = map[string]screen{"/courses": coursesView, "/week": weekView, "/tasks": tasksView, "/connections": setup}[input]
		case "/home":
			m.chat.menu = false
			target = home
		case "/back":
			target = previous
		case "/demo":
			target = example
		case "":
			msg = ""
			continue
		default:
			choices := m.page().choices
			n, e := strconv.Atoi(input)
			if e != nil || n < 1 || n > len(choices) {
				msg = "Elige un número del menú o escribe /help.\n"
				continue
			}
			m.focus = n - 1
			target = choices[n-1].target
		}
		if cmd := m.rollover(target == refresh); cmd != nil {
			if m.loading && m.campusPanel() {
				if err := m.waitCampus(file, out, cmd); err != nil {
					return err
				}
				msg = m.linear()
				continue
			}
			m.acceptPanel(cmd().(panelResult))
			msg = m.linear()
			continue
		}
		if err := m.plainAction(file, out, target); err != nil {
			return err
		}
		msg = m.linear()
	}
	return ctx.Err()
}
func (m model) linear() string {
	if m.writing() {
		return m.chatPlain()
	}
	p := m.page()
	s := p.body + "\n\n"
	for i, c := range p.choices {
		s += fmt.Sprintf("%d. %s\n", i+1, strings.ReplaceAll(c.label, "\n", "\n   "))
	}
	return s + "\nElige una opción o escribe /exit para salir.\n"
}

func (m *model) syncAction(target screen) {
	_ = m.plainAction(nil, io.Discard, target)
}
func (m *model) plainAction(file *os.File, out io.Writer, target screen) error {
	if cmd := m.route(target); cmd != nil {
		if target == reviewActivity {
			return m.runPlainChat(cmd, out)
		}
		if m.task != 0 || m.loading && m.campusPanel() {
			return m.waitCampus(file, out, cmd)
		}
		switch v := cmd().(type) {
		case outcome:
			m.receive(v)
		case panelResult:
			m.acceptPanel(v)
		case accountResult:
			m.applyAccount(v)
			if next := m.ensurePanel(); next != nil {
				if m.campusPanel() {
					return m.waitCampus(file, out, next)
				}
				m.acceptPanel(next().(panelResult))
			}
		}
	}
	return nil
}

// Switch modes before displaying the prompt. The line reader never reads ahead.
func (m *model) hidden(file *os.File, in io.Reader, out io.Writer) (target screen, err error) {
	fd := int(file.Fd())
	state, e := term.MakeRaw(fd)
	if e != nil {
		return previous, e
	}
	defer func() {
		if target != m.secretTarget() || err != nil {
			m.secret.clear()
		}
		if e := term.Restore(fd, state); e != nil {
			err = e
		}
		fmt.Fprintln(out)
	}()
	if _, e = io.WriteString(out, strings.ReplaceAll(m.page().body, "\n", "\r\n")+" (Esc para cancelar) "); e != nil {
		return previous, e
	}
	var b [1]byte
	defer clear(b[:])
	for {
		if _, e = io.ReadFull(in, b[:]); e != nil {
			return previous, e
		}
		switch b[0] {
		case 3, 27:
			return previous, nil
		case 4:
			return previous, io.EOF
		case 8, 127:
			m.secret.erase()
		case 13, 10:
			if m.secret.n == 0 || m.secret.invalid || !safeInput(string(m.secret.buf[:m.secret.n])) {
				return previous, nil
			}
			return m.secretTarget(), nil
		default:
			if m.secret.n == 4096 || b[0] < 32 {
				m.secret.invalid = true
				continue
			}
			m.secret.buf[m.secret.n] = b[0]
			m.secret.n++
		}
	}
}

// The line reader is idle until the operation and its interrupt reader finish.
func (m *model) waitCampus(file *os.File, out io.Writer, cmd tea.Cmd) (err error) {
	if file == nil {
		m.applyOperation(cmd())
		return nil
	}
	defer m.cancel()
	fd := int(file.Fd())
	state, e := term.MakeRaw(fd)
	if e != nil {
		return e
	}
	defer func() {
		if e := term.Restore(fd, state); e != nil {
			err = e
		}
	}()
	input, e := cancelreader.NewReader(file)
	if e != nil {
		return e
	}
	defer input.Close()
	if _, e = fmt.Fprint(out, m.page().body, " Esc para cancelar\r\n"); e != nil {
		return e
	}
	stop := make(chan byte, 1)
	go func() {
		var b [1]byte
		for {
			if _, e := io.ReadFull(input, b[:]); e != nil {
				stop <- 4
				return
			}
			if b[0] == 3 || b[0] == 4 || b[0] == 27 {
				stop <- b[0]
				return
			}
		}
	}()
	done := make(chan tea.Msg, 1)
	go func() { done <- cmd() }()
	select {
	case r := <-done:
		input.Cancel()
		<-stop
		m.applyOperation(r)
	case b := <-stop:
		if m.loading {
			m.cancelPanel()
			<-done
		} else {
			m.aborted = true
			m.cancel()
			m.applyOperation(<-done)
		}
		if b == 4 {
			return io.EOF
		}
	case <-m.ctx.Done():
		input.Cancel()
		<-stop
		m.cancel()
		<-done
		return m.ctx.Err()
	}
	return nil
}

func (m *model) applyOperation(msg tea.Msg) {
	switch v := msg.(type) {
	case campusResult:
		m.applyCampus(v)
	case panelResult:
		m.acceptPanel(v)
	}
}
