package private

import (
	"runtime"
	"testing"
)

func TestProjectOverride(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("XDG override")
	}
	d := t.TempDir()
	t.Chdir(d)
	t.Setenv("XDG_CONFIG_HOME", d+"/settings")
	if _, e := New(); e == nil {
		t.Fatal("accepted project directory")
	}
}
