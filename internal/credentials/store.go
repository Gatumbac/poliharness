package credentials

import (
	"context"
	"github.com/Gatumbac/poliharness/internal/private"
	"os"
	"sync"
)

type MemoryStore struct {
	mu   sync.Mutex
	keys map[string]string
}

func (m *MemoryStore) Get(ctx context.Context, p string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	k, ok := m.keys[p]
	if !ok {
		return "", os.ErrNotExist
	}
	return k, nil
}
func (m *MemoryStore) Set(ctx context.Context, p, k string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if k == "" || len(k) > 4096 {
		return private.ErrUnsafe
	}
	if m.keys == nil {
		m.keys = map[string]string{}
	}
	m.keys[p] = k
	return nil
}
func (m *MemoryStore) Delete(ctx context.Context, p string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	delete(m.keys, p)
	return nil
}

type FileStore struct{ Dir private.Dir }
type entry struct {
	Key string `json:"apiKey"`
}
type document struct {
	Version int              `json:"version"`
	Keys    map[string]entry `json:"credentials"`
}

const filename = "credentials.json"

func load(r *os.Root) (document, error) {
	var d document
	e := private.Read(r, filename, &d)
	if e == os.ErrNotExist {
		return document{1, map[string]entry{}}, nil
	}
	if e != nil || d.Version != 1 || d.Keys == nil {
		return document{}, private.ErrUnsafe
	}
	for _, v := range d.Keys {
		if v.Key == "" || len(v.Key) > 4096 {
			return document{}, private.ErrUnsafe
		}
	}
	return d, nil
}
func (s FileStore) Get(ctx context.Context, p string) (k string, e error) {
	e = s.Dir.With(ctx, false, func(r *os.Root) error {
		d, err := load(r)
		if err != nil {
			return err
		}
		k = d.Keys[p].Key
		if k == "" {
			return os.ErrNotExist
		}
		return nil
	})
	return
}
func (s FileStore) Set(ctx context.Context, p, k string) error {
	if k == "" || len(k) > 4096 {
		return private.ErrUnsafe
	}
	return s.update(ctx, p, k)
}
func (s FileStore) Delete(ctx context.Context, p string) error { return s.update(ctx, p, "") }
func (s FileStore) update(ctx context.Context, p, k string) error {
	return s.Dir.With(ctx, true, func(r *os.Root) error {
		d, e := load(r)
		if e != nil {
			return e
		}
		if k == "" {
			if _, ok := d.Keys[p]; !ok {
				return nil
			}
			delete(d.Keys, p)
			if len(d.Keys) == 0 {
				return r.Remove(filename)
			}
		} else {
			d.Keys[p] = entry{k}
		}
		return private.Write(ctx, r, filename, d)
	})
}
