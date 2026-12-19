package tui

import (
	"io"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestSessionLifetime(t *testing.T) {
	p := new(chatProvider)
	m := chatModel(t, p)
	defer m.endChat()
	sample := func() int {
		runtime.GC()
		var stats runtime.MemStats
		runtime.ReadMemStats(&stats)
		fd := 0
		if runtime.GOOS == "linux" {
			entries, err := os.ReadDir("/proc/self/fd")
			if err != nil {
				t.Fatal(err)
			}
			fd = len(entries)
		}
		t.Logf("heap=%d total_alloc=%d workers_and_runtime=%d fd=%d", stats.HeapAlloc, stats.TotalAlloc, runtime.NumGoroutine(), fd)
		return fd
	}
	cycle := func(approve bool) {
		send := func(input string) {
			t.Helper()
			if err := m.plainTurn(input, io.Discard); err != nil {
				t.Fatal(err)
			}
		}
		send("question")
		d := m.chat.live
		if d == nil || m.chat.ask == nil {
			t.Fatal("missing fresh approval")
		}
		if approve {
			send("Autorizar esta sesión")
			send("/new")
		} else {
			m.endChat()
		}
		m.workers.Wait()
		select {
		case <-d.closed:
		default:
			t.Fatal("worker retained")
		}
		if m.chat.live != nil || len(m.chat.history) != 0 || m.chat.report != nil {
			t.Fatal("state retained")
		}
	}
	cycle(true)
	// Initialize the runtime poller before counting descriptors in standalone test binaries.
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	reader.Close()
	writer.Close()
	baseline := sample()
	start := time.Now()
	for range 4 {
		for range 250 {
			cycle(true)
			cycle(false)
		}
		if got := sample(); got > baseline {
			t.Fatalf("descriptor growth %d -> %d", baseline, got)
		}
	}
	if p.calls != 1001 {
		t.Fatal(p.calls)
	}
	t.Logf("2000 cycles in %s", time.Since(start))
}

func TestHistoryExhaustion(t *testing.T) {
	p := &chatProvider{answer: strings.Repeat("x", 32768)}
	m := chatModel(t, p)
	defer m.endChat()
	send := func(s string) {
		t.Helper()
		if err := m.plainTurn(s, io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	send("question")
	send("Autorizar esta sesión")
	for i := 0; i < 20 && m.chat.live != nil; i++ {
		send("follow up")
	}
	if m.chat.live != nil || len(m.chat.history) != 0 || !strings.Contains(m.chat.notice, "/new") {
		t.Fatal("history limit did not end session")
	}
	calls := p.calls
	send("question")
	if m.chat.ask == nil || calls != p.calls {
		t.Fatal("reused authorization")
	}
}
