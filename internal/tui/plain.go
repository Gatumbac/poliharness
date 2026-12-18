package tui

import (
	"bufio"
	"bytes"
	"context"
	"github.com/muesli/cancelreader"
	"io"
	"os"
)

func RunPlain(ctx context.Context, in *os.File, out io.Writer) error {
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
	return plain(ctx, reader, out)
}

func plain(ctx context.Context, in io.Reader, out io.Writer) error {
	const limit = 4096
	r := bufio.NewReaderSize(in, limit+2)
	msg := "PoliHarness\n\nEscribe /help para consultar las opciones o /exit para salir.\n"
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
		switch string(bytes.TrimSpace(line)) {
		case "/exit", "/quit":
			return nil
		case "/help":
			msg = "/help    Consultar las opciones\n/exit    Salir\n/quit    Salir\n"
		case "":
			msg = ""
		default:
			msg = "Escribe /help para consultar las opciones.\n"
		}
	}
	return ctx.Err()
}
