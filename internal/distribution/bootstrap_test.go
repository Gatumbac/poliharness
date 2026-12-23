package distribution

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBootstrap(t *testing.T) {
	original := signature
	t.Cleanup(func() { signature = original })
	// Bind each synthetic manifest to its tag without a network or signing identity.
	digest := func(v string, m []byte) []byte {
		d := sha256.Sum256(append([]byte(v), m...))
		return d[:]
	}
	signature = func(v string, m, s []byte) bool { return bytes.Equal(s, digest(v, m)) }
	ctx := context.Background()
	home := t.TempDir()
	t.Setenv("HOME", home)
	l := layout{filepath.Join(home, ".local/share/poliharness/distribution"), filepath.Join(home, ".local/bin/poli")}
	src := t.TempDir()
	write := func(path string, data []byte) {
		t.Helper()
		if err := os.WriteFile(path, data, 0700); err != nil {
			t.Fatal(err)
		}
	}
	install := func(v string) error {
		data := archive(t, v, "poli")
		m := []byte(fmt.Sprintf("%x  %s\n", sha256.Sum256(data), asset(v)))
		write(filepath.Join(src, asset(v)), data)
		write(filepath.Join(src, "SHA256SUMS"), m)
		write(filepath.Join(src, proof), digest(v, m))
		return Run(ctx, []string{"install", src}, v)
	}
	const rc, stable, patch = "v0.1.0-rc.1", "v0.1.0", "v0.1.1"
	marker := filepath.Join(home, "student")
	write(marker, []byte("private"))
	for _, v := range []string{rc, stable, patch} {
		if v == patch {
			if string(read(filepath.Join(l.dir(stable), "previous"), 64)) != rc || !l.managed(ctx, rc) {
				t.Fatal("lost RC1 rollback")
			}
			if err := os.Mkdir(l.dir(patch), 0700); err != nil {
				t.Fatal(err)
			}
			foreign := l.bin(patch)
			write(foreign, []byte("foreign"))
			if install(patch) == nil || l.active() != stable || string(read(foreign, 64)) != "foreign" {
				t.Fatal("replaced unrelated version directory")
			}
			if err := os.RemoveAll(l.dir(patch)); err != nil {
				t.Fatal(err)
			}
		}
		if err := install(v); err != nil || l.active() != v {
			t.Fatal(v, err)
		}
		before, err := os.Lstat(l.link)
		if err != nil {
			t.Fatal(err)
		}
		if err := install(v); err != nil {
			t.Fatal(err)
		}
		after, err := os.Lstat(l.link)
		if err != nil || !os.SameFile(before, after) {
			t.Fatal("repeat replaced launcher")
		}
	}
	for _, v := range []string{stable, rc, "v0.2.0-rc.1"} {
		if install(v) == nil || l.active() != patch {
			t.Fatal("unexpected switch", v)
		}
	}
	previous := string(read(filepath.Join(l.dir(patch), "previous"), 64))
	if previous != stable || l.install(ctx, previous, l.dir(previous)) != nil || l.active() != stable {
		t.Fatal("offline rollback")
	}
	if string(read(marker, 64)) != "private" {
		t.Fatal("personal file changed")
	}
	write(l.bin(stable), []byte("foreign"))
	if install(stable) == nil || install(patch) == nil || l.active() != stable || string(read(l.bin(stable), 64)) != "foreign" {
		t.Fatal("accepted modified executable")
	}
	if err := os.Remove(l.link); err != nil {
		t.Fatal(err)
	}
	write(l.link, []byte("foreign"))
	if install(patch) == nil || string(read(l.link, 64)) != "foreign" {
		t.Fatal("replaced unrelated file")
	}
	for _, target := range []string{marker, marker + "-missing", l.bin(rc)} {
		if err := os.Remove(l.link); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, l.link); err != nil {
			t.Fatal(err)
		}
		if install(patch) == nil {
			t.Fatal("accepted foreign link")
		}
		if got, err := os.Readlink(l.link); err != nil || got != target {
			t.Fatal("changed link")
		}
	}
}
