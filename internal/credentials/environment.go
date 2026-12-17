// Package credentials resolves development credentials only on explicit request.
package credentials

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

var errFile = errors.New("invalid or insecure development configuration")

// Environment never searches the current workspace or evaluates shell syntax.
func Environment() (provider, model, key string, err error) {
	values := map[string]string{"POLI_PROVIDER": "gemini", "POLI_MODEL": "gemini-3.5-flash-lite", "POLI_API_KEY": ""}
	if path, ok := os.LookupEnv("POLI_ENV_FILE"); ok {
		if !filepath.IsAbs(path) {
			return "", "", "", errFile
		}
		f, e := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
		if e != nil {
			return "", "", "", errFile
		}
		defer f.Close()
		info, e := f.Stat()
		if e != nil || !info.Mode().IsRegular() || info.Mode().Perm()&077 != 0 || int(info.Sys().(*syscall.Stat_t).Uid) != os.Geteuid() {
			return "", "", "", errFile
		}
		const limit = 64 << 10
		data, e := io.ReadAll(io.LimitReader(f, limit+1))
		if e != nil || len(data) > limit {
			return "", "", "", errFile
		}
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			name, v, found := strings.Cut(line, "=")
			if _, known := values[name]; !found || !known {
				return "", "", "", errFile
			}
			values[name] = strings.TrimSpace(v)
		}
	}
	for name := range values {
		if v, ok := os.LookupEnv(name); ok {
			values[name] = strings.TrimSpace(v)
		}
	}
	return values["POLI_PROVIDER"], values["POLI_MODEL"], values["POLI_API_KEY"], nil
}
