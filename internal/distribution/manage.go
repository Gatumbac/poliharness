package distribution

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

var failed = errors.New("No se pudo completar la operación. Comprueba la instalación, la conexión y la firma.")

type layout struct{ root, link string }

func (l layout) dir(v string) string { return filepath.Join(l.root, "versions", v) }
func (l layout) bin(v string) string { return filepath.Join(l.dir(v), "poli") }
func (l layout) active() string {
	target, _ := os.Readlink(l.link)
	v := filepath.Base(filepath.Dir(target))
	if versionPattern.MatchString(v) && target == l.bin(v) {
		return v
	}
	return ""
}
func read(path string, n int64) []byte {
	i, e := os.Lstat(path)
	if e != nil || !i.Mode().IsRegular() || i.Size() > n {
		return nil
	}
	f, e := os.Open(path)
	if e != nil {
		return nil
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, n+1))
	if e != nil || int64(len(b)) > n {
		return nil
	}
	return b
}
func load(ctx context.Context, v, src string) map[string][]byte {
	files := map[string][]byte{}
	for _, name := range []string{"SHA256SUMS", "SHA256SUMS.sig", asset(v)} {
		n := int64(1 << 20)
		if name == asset(v) {
			n = limit
		}
		if src != "" {
			files[name] = read(filepath.Join(src, name), n)
		} else {
			files[name] = fetch(ctx, "https://github.com/"+repo+"/releases/download/"+v+"/"+name, n)
		}
		if len(files[name]) == 0 {
			return nil
		}
	}
	return files
}
func (l layout) install(ctx context.Context, v, src string) error {
	if !versionPattern.MatchString(v) {
		return failed
	}
	files := load(ctx, v, src)
	bin := verified(v, files)
	if len(bin) == 0 {
		return failed
	}
	tmp, e := os.MkdirTemp(l.root, "stage-")
	if e != nil {
		return failed
	}
	defer os.RemoveAll(tmp)
	for name, data := range files {
		if os.WriteFile(filepath.Join(tmp, name), data, 0600) != nil {
			return failed
		}
	}
	exe := filepath.Join(tmp, "poli")
	if os.WriteFile(exe, bin, 0700) != nil {
		return failed
	}
	out, e := exec.CommandContext(ctx, exe, "version").Output()
	if e != nil || !strings.HasPrefix(string(out), "poli "+v+" (") {
		return failed
	}
	old := l.active()
	if old == v {
		return failed
	}
	if old != "" {
		if os.WriteFile(filepath.Join(tmp, "previous"), []byte(old), 0600) != nil {
			return failed
		}
	}
	if ctx.Err() != nil {
		return failed
	}
	if !l.remove(v) || os.Rename(tmp, l.dir(v)) != nil {
		return failed
	}
	if old == "" {
		if os.Symlink(l.bin(v), l.link) != nil {
			return failed
		}
	} else {
		stage, e := os.MkdirTemp(filepath.Dir(l.link), ".poli-")
		if e != nil {
			return failed
		}
		defer os.RemoveAll(stage)
		link := filepath.Join(stage, "poli")
		if os.Symlink(l.bin(v), link) != nil || l.active() != old || os.Rename(link, l.link) != nil {
			return failed
		}
	}
	entries, _ := os.ReadDir(filepath.Join(l.root, "versions"))
	for _, entry := range entries {
		if entry.Name() != old && entry.Name() != v {
			l.remove(entry.Name())
		}
	}
	return nil
}

// Only delete known files inside a directory with a signed release.
func (l layout) remove(v string) bool {
	if !versionPattern.MatchString(v) {
		return false
	}
	d := l.dir(v)
	i, e := os.Lstat(d)
	if os.IsNotExist(e) {
		return true
	}
	if e != nil || !i.IsDir() || !signature(read(filepath.Join(d, "SHA256SUMS"), 1<<20), read(filepath.Join(d, "SHA256SUMS.sig"), 1<<20)) {
		return false
	}
	for _, name := range []string{"previous", "poli", asset(v), "SHA256SUMS.sig", "SHA256SUMS"} {
		path := filepath.Join(d, name)
		if info, e := os.Lstat(path); e == nil && info.Mode().IsRegular() {
			if os.Remove(path) != nil {
				return false
			}
		}
	}
	return os.Remove(d) == nil
}
func Run(ctx context.Context, args []string, version string) error {
	home, e := os.UserHomeDir()
	if e != nil || !filepath.IsAbs(home) || PublicKey == "" {
		return errors.New("Esta compilación no admite la instalación administrada.")
	}
	base := filepath.Join(home, ".local")
	l := layout{filepath.Join(base, "share", "poliharness", "distribution"), filepath.Join(base, "bin", "poli")}
	for _, d := range []string{base, filepath.Dir(l.link), filepath.Join(base, "share"), filepath.Dir(l.root), l.root, l.dir("")} {
		if e := os.Mkdir(d, 0700); e != nil && !os.IsExist(e) {
			return failed
		}
		i, e := os.Lstat(d)
		if e != nil || !i.IsDir() || i.Mode().Perm()&0022 != 0 || i.Sys().(*syscall.Stat_t).Uid != uint32(os.Geteuid()) {
			return failed
		}
	}
	lock, e := os.Open(l.root)
	if e != nil {
		return failed
	}
	defer lock.Close()
	if syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		return errors.New("Ya hay una instalación en curso.")
	}
	current := l.active()
	if args[0] == "install" && len(args) == 2 {
		if _, err := os.Lstat(l.link); !os.IsNotExist(err) {
			return errors.New("Ya existe poli en el destino.")
		}
		return l.install(ctx, version, args[1])
	}
	self, _ := os.Executable()
	a, _ := os.Stat(self)
	b, _ := os.Stat(l.link)
	if current != version || a == nil || b == nil || !os.SameFile(a, b) {
		return errors.New("Ejecuta la versión activa de la instalación administrada.")
	}
	switch strings.Join(args, " ") {
	case "uninstall":
		fmt.Print("¿Eliminar Poli y conservar tus datos personales? [s/N] ")
		var answer string
		fmt.Scanln(&answer)
		if strings.ToLower(answer) != "s" {
			return nil
		}
		if os.Remove(l.link) != nil {
			return failed
		}
		entries, _ := os.ReadDir(l.dir(""))
		for _, item := range entries {
			if !l.remove(item.Name()) {
				return failed
			}
		}
		return nil
	case "rollback":
		v := string(read(filepath.Join(l.dir(current), "previous"), 64))
		return l.install(ctx, v, l.dir(v))
	case "update", "update --check":
		v := latest(ctx)
		if !versionPattern.MatchString(v) {
			return failed
		}
		fmt.Println("Versión instalada:", current, "Última estable:", v)
		if len(args) > 1 || !newer(v, current) {
			return nil
		}
		return l.install(ctx, v, "")
	}
	if len(args) == 3 && args[0] == "update" && args[1] == "--version" {
		return l.install(ctx, args[2], "")
	}
	return failed
}
