// Package private manages user-owned JSON files outside coursework.
package private

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

var ErrUnsafe = errors.New("unsafe or invalid private configuration")

type Dir string

func New() (Dir, error) {
	base, e := os.UserConfigDir()
	if e != nil || !filepath.IsAbs(base) {
		return "", ErrUnsafe
	}
	target := filepath.Join(base, "poliharness")
	cwd, e := os.Getwd()
	if e != nil {
		return "", ErrUnsafe
	}
	home, _ := os.UserHomeDir()
	// Running from home is common. Reject project-local configuration overrides.
	for path := target; path != "/"; path = filepath.Dir(path) {
		if path == cwd && cwd != home {
			return "", ErrUnsafe
		}
		if _, e := os.Lstat(filepath.Join(path, ".git")); e == nil {
			return "", ErrUnsafe
		}
		if i, e := os.Lstat(path); e == nil && i.Mode()&os.ModeSymlink != 0 {
			return "", ErrUnsafe
		}
	}
	return Dir(target), nil
}
func valid(i os.FileInfo, dir bool) bool {
	s, ok := i.Sys().(*syscall.Stat_t)
	return ok && s.Uid == uint32(os.Geteuid()) && i.Mode().Perm()&077 == 0 && ((dir && i.IsDir()) || (!dir && i.Mode().IsRegular() && s.Nlink == 1))
}
func (d Dir) With(ctx context.Context, write bool, fn func(*os.Root) error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	p := string(d)
	if write {
		if os.MkdirAll(p, 0700) != nil {
			return ErrUnsafe
		}
	}
	i, e := os.Lstat(p)
	if !write && os.IsNotExist(e) {
		return os.ErrNotExist
	}
	if e != nil || !valid(i, true) {
		return ErrUnsafe
	}
	r, e := os.OpenRoot(p)
	if e != nil {
		return ErrUnsafe
	}
	defer r.Close()
	f, e := r.Open(".")
	if e != nil {
		return ErrUnsafe
	}
	defer f.Close()
	j, e := f.Stat()
	if e != nil || !os.SameFile(i, j) {
		return ErrUnsafe
	}
	mode := syscall.LOCK_SH
	if write {
		mode = syscall.LOCK_EX
	}
	for {
		e = syscall.Flock(int(f.Fd()), mode|syscall.LOCK_NB)
		if e == nil {
			break
		}
		if e != syscall.EWOULDBLOCK {
			return ErrUnsafe
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(10 * time.Millisecond):
		}
	}
	return fn(r)
}
func Read(r *os.Root, name string, v any) error {
	i, e := r.Lstat(name)
	if os.IsNotExist(e) {
		return os.ErrNotExist
	}
	if e != nil || !valid(i, false) || i.Size() > 65536 {
		return ErrUnsafe
	}
	f, e := r.OpenFile(name, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if e != nil {
		return ErrUnsafe
	}
	defer f.Close()
	j, e := f.Stat()
	if e != nil || !os.SameFile(i, j) || !valid(j, false) {
		return ErrUnsafe
	}
	dec := json.NewDecoder(io.LimitReader(f, 65537))
	dec.DisallowUnknownFields()
	if dec.Decode(v) != nil || dec.Decode(new(any)) != io.EOF {
		return ErrUnsafe
	}
	return nil
}
func Write(ctx context.Context, r *os.Root, name string, v any) error {
	tmp := "." + name + ".tmp"
	f, e := r.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return ErrUnsafe
	}
	defer r.Remove(tmp)
	e = json.NewEncoder(f).Encode(v)
	if i, err := f.Stat(); err != nil || i.Size() > 65536 {
		e = ErrUnsafe
	}
	if f.Close() != nil || e != nil {
		return ErrUnsafe
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return r.Rename(tmp, name)
}
