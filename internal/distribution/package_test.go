package distribution

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"

	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

func archive(t *testing.T, v, name string) []byte {
	var b bytes.Buffer
	z := gzip.NewWriter(&b)
	w := tar.NewWriter(z)
	for _, n := range []string{name, "LICENSE", "NOTICE"} {
		data := []byte("#!/bin/sh\necho 'poli " + v + " (1234567)'\n")
		if e := w.WriteHeader(&tar.Header{Name: n, Size: int64(len(data)), Mode: 0700}); e != nil {
			t.Fatal(e)
		}
		if _, e := w.Write(data); e != nil {
			t.Fatal(e)
		}
	}
	if w.Close() != nil || z.Close() != nil {
		t.Fatal("archive")
	}
	return b.Bytes()
}
func TestLifecycle(t *testing.T) {
	key, e := rsa.GenerateKey(rand.Reader, 3072)
	if e != nil {
		t.Fatal(e)
	}
	old, transport := signature, http.DefaultTransport
	defer func() { signature = old; http.DefaultTransport = transport }()
	signature = func(_ string, m, s []byte) bool {
		d := sha256.Sum256(m)
		return rsa.VerifyPKCS1v15(&key.PublicKey, crypto.SHA256, d[:], s) == nil
	}
	l := layout{t.TempDir(), filepath.Join(t.TempDir(), "poli")}
	if e := os.Mkdir(l.dir(""), 0700); e != nil {
		t.Fatal(e)
	}
	ctx := context.Background()
	for _, v := range []string{"v0.1.0", "v0.1.1"} {
		src := t.TempDir()
		data := archive(t, v, "poli")
		manifest := []byte(fmt.Sprintf("%x  %s\n", sha256.Sum256(data), asset(v)))
		sum := sha256.Sum256(manifest)
		sig, e := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
		if e != nil {
			t.Fatal(e)
		}
		for n, d := range map[string][]byte{asset(v): data, "SHA256SUMS": manifest, proof: sig} {
			if e := os.WriteFile(filepath.Join(src, n), d, 0600); e != nil {
				t.Fatal(e)
			}
		}
		if e := l.install(ctx, v, src); e != nil || l.active() != v {
			t.Fatal(v, e)
		}
		sig[0] ^= 1
		if signature(v, manifest, sig) {
			t.Fatal("accepted modified signature")
		}
	}
	v := "v0.1.0"
	if e := l.install(ctx, v, l.dir(v)); e != nil || l.active() != v {
		t.Fatal("rollback", e)
	}
	path := filepath.Join(l.dir("v0.1.1"), asset("v0.1.1"))
	if os.WriteFile(path, []byte("bad"), 0600) != nil || l.install(ctx, "v0.1.1", l.dir("v0.1.1")) == nil || l.active() != v {
		t.Fatal("tamper")
	}
	if unpack(archive(t, v, "../poli")) != nil || newer("v0.1.0", "v0.2.0") || !newer("v0.10.0", "v0.9.0") || versionPattern.MatchString("v01.2.3") {
		t.Fatal("validation")
	}
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestOfflineUpdate(t *testing.T) {
	key, e := rsa.GenerateKey(rand.Reader, 3072)
	if e != nil {
		t.Fatal(e)
	}
	old, transport := signature, http.DefaultTransport
	defer func() { signature = old; http.DefaultTransport = transport }()
	signature = func(_ string, m, s []byte) bool {
		d := sha256.Sum256(m)
		return rsa.VerifyPKCS1v15(&key.PublicKey, crypto.SHA256, d[:], s) == nil
	}
	v := "v0.2.0"
	data := archive(t, v, "poli")
	manifest := []byte(fmt.Sprintf("%x  %s\n", sha256.Sum256(data), asset(v)))
	sum := sha256.Sum256(manifest)
	sig, e := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if e != nil {
		t.Fatal(e)
	}
	prefix := "https://github.com/" + repo + "/releases/download/" + v + "/"
	replies := map[string][]byte{
		"https://api.github.com/repos/" + repo + "/releases/latest": []byte(`{"tag_name":"v0.2.0"}`),
		prefix + asset(v): data, prefix + "SHA256SUMS": manifest, prefix + proof: sig,
	}
	http.DefaultTransport = roundTrip(func(r *http.Request) (*http.Response, error) {
		b, ok := replies[r.URL.String()]
		if !ok || r.Method != "GET" {
			t.Fatal("unexpected request")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(b))}, nil
	})
	ctx := context.Background()
	endpoint := "https://api.github.com/repos/" + repo + "/releases/latest"
	for _, response := range []string{
		`{"tag_name":"v0.3.0-rc.1"}`,
		`{"tag_name":"v0.3.0","prerelease":true}`,
		`{"tag_name":"v0.3.0","draft":true}`,
	} {
		replies[endpoint] = []byte(response)
		if latest(ctx) != "" {
			t.Fatal("accepted unstable release", response)
		}
	}
	replies[endpoint] = []byte(`{"tag_name":"v0.2.0"}`)
	l := layout{t.TempDir(), filepath.Join(t.TempDir(), "poli")}
	if err := os.Mkdir(l.dir(""), 0700); err != nil {
		t.Fatal(err)
	}
	oldVersion := "v0.1.0"
	if err := os.Symlink(l.bin(oldVersion), l.link); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(l.dir(oldVersion), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(l.bin(oldVersion), []byte("original"), 0700); err != nil {
		t.Fatal(err)
	}
	replies[prefix+asset(v)] = data[:8]
	if l.install(ctx, v, "") == nil || l.active() != oldVersion || string(read(l.bin(oldVersion), 100)) != "original" {
		t.Fatal("interrupted update changed active installation")
	}
	replies[prefix+asset(v)] = data
	if latest(ctx) != v || !newer(v, oldVersion) || l.install(ctx, v, "") != nil || l.active() != v {
		t.Fatal("download")
	}

}
