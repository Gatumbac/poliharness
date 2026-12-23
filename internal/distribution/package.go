// Package distribution verifies signed release archives before activation.
package distribution

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"fmt"
	"io"
	"regexp"
	"runtime"
	"strings"
)

var PublicKey string // Base64 PKIX DER injected by the packaging job.
var versionPattern = regexp.MustCompile(`^v(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})(-rc\.[1-9][0-9]{0,8})?$`)

const limit = 128 << 20

func asset(v string) string {
	return fmt.Sprintf("poli_%s_%s_%s.tar.gz", v[1:], runtime.GOOS, runtime.GOARCH)
}
func signature(manifest, sig []byte) bool {
	der, e := base64.StdEncoding.DecodeString(PublicKey)
	if e != nil {
		return false
	}
	key, e := x509.ParsePKIXPublicKey(der)
	if e != nil {
		return false
	}
	k, ok := key.(*rsa.PublicKey)
	sum := sha256.Sum256(manifest)
	return ok && k.N.BitLen() >= 3072 && rsa.VerifyPKCS1v15(k, crypto.SHA256, sum[:], sig) == nil
}
func verified(v string, files map[string][]byte) []byte {
	manifest := files["SHA256SUMS"]
	if !versionPattern.MatchString(v) || !signature(manifest, files["SHA256SUMS.sig"]) {
		return nil
	}
	name := asset(v)
	data := files[name]
	expected := fmt.Sprintf("%x  %s", sha256.Sum256(data), name)
	for _, line := range strings.Split(string(manifest), "\n") {
		if line == expected {
			return unpack(data)
		}
	}
	return nil
}
func unpack(data []byte) []byte {
	z, e := gzip.NewReader(bytes.NewReader(data))
	if e != nil {
		return nil
	}
	defer z.Close()
	t := tar.NewReader(io.LimitReader(z, limit))
	seen := map[string]bool{}
	var bin []byte
	for {
		h, e := t.Next()
		if e == io.EOF && len(seen) == 3 {
			return bin
		}
		if e != nil || h.Typeflag != tar.TypeReg || seen[h.Name] || h.Size <= 0 || h.Size >= limit {
			return nil
		}
		seen[h.Name] = true
		switch h.Name {
		case "poli":
			bin, e = io.ReadAll(t)
			if e != nil {
				return nil
			}
		case "LICENSE", "NOTICE":
		default:
			return nil
		}
	}
}
