package credentials

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnvironment(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, k := range []string{"POLI_ENV_FILE", "POLI_API_KEY", "POLI_MODEL", "POLI_PROVIDER"} {
		t.Setenv(k, "")
		os.Unsetenv(k)
	}
	path, _ := filepath.Abs(".env")
	if e := os.WriteFile(path, []byte("# test\n\nPOLI_PROVIDER=gemini\nPOLI_MODEL=test\nPOLI_API_KEY=synthetic=\n"), 0600); e != nil {
		t.Fatal(e)
	}
	provider, model, key, e := Environment()
	if e != nil || key != "" || provider != "" || model != "" {
		t.Fatal("unexpected ambient configuration")
	}
	t.Setenv("POLI_ENV_FILE", path)
	p, m, k, e := Environment()
	if e != nil || p != "gemini" || m != "test" || k != "synthetic=" {
		t.Fatal("file configuration")
	}
	t.Setenv("POLI_API_KEY", "override")
	_, _, k, e = Environment()
	if e != nil || k != "override" {
		t.Fatal("precedence")
	}
	if e = os.Symlink(path, "alias"); e != nil {
		t.Fatal(e)
	}
	if e = os.Chmod(path, 0644); e != nil {
		t.Fatal(e)
	}
	for _, name := range []string{path, path + ".missing", filepath.Join(filepath.Dir(path), "alias"), ".env"} {
		if strings.HasSuffix(name, "alias") {
			if e = os.Chmod(path, 0600); e != nil {
				t.Fatal(e)
			}
		}
		t.Setenv("POLI_ENV_FILE", name)
		if _, _, _, e = Environment(); e == nil || strings.Contains(e.Error(), path) {
			t.Fatal("unsafe configuration")
		}
	}
}
