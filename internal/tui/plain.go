package tui

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"github.com/Gatumbac/poliharness/internal/demo"
	"github.com/muesli/cancelreader"
	"io"
	"os"
	"strconv"
	"sync"
)

func RunPlain(ctx context.Context, in *os.File, out io.Writer, factory demo.Factory) error {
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
	return plain(ctx, reader, out, factory)
}

func plain(ctx context.Context, in io.Reader, out io.Writer, factory demo.Factory) error {
	const limit = 4096
	r := bufio.NewReaderSize(in, limit+2)
	m := model{ctx: ctx, workers: new(sync.WaitGroup), factory: factory}
	defer m.workers.Wait()
	defer m.discard()
	msg := "PoliHarness\n\n" + m.linear()
	for ctx.Err() == nil {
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
			msg = "La línea supera el límite de 4096 bytes.\n"
			continue
		}
		input := string(bytes.TrimSpace(line))
		var target screen
		switch input {
		case "/exit", "/quit":
			return nil
		case "/help":
			msg = "Elige un número. /back Volver · /home Inicio · /demo Demostración · /exit o /quit Salir\n" + m.linear()
			continue
		case "/home":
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
			target = choices[n-1].target
		}
		if cmd := m.choose(target); cmd != nil {
			m.receive(cmd().(outcome))
		}
		msg = m.linear()
	}
	return ctx.Err()
}
func (m model) linear() string {
	p := m.page()
	s := p.body + "\n\n"
	for i, c := range p.choices {
		s += fmt.Sprintf("%d. %s\n", i+1, c.label)
	}
	return s + "\nElige una opción o escribe /exit para salir.\n"
}
