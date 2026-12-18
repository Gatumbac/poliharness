package provider

import (
	"errors"
	"net/url"
	"regexp"
	"strings"
)

// Info is the presentation-safe part of an integration.
type Info struct {
	ID, DisplayName, CredentialURL, CredentialTarget string
}

type Descriptor struct {
	Info
	BaseURL         string
	Catalog         Catalog
	ValidateModelID func(string) bool
}

// Registry preserves registration order independently of map iteration.
type Registry struct {
	ordered []Info
	entries map[string]Descriptor
}

var providerID = regexp.MustCompile("^[a-z][a-z0-9_-]*$")

func trustedURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && u.RawQuery == "" && !u.ForceQuery && u.Fragment == ""
}

func NewRegistry(entries ...Descriptor) (Registry, error) {
	r := Registry{entries: make(map[string]Descriptor)}
	for _, d := range entries {
		_, duplicate := r.entries[d.ID]
		if duplicate || !providerID.MatchString(d.ID) || strings.TrimSpace(d.DisplayName) == "" || strings.TrimSpace(d.CredentialTarget) == "" || !trustedURL(d.CredentialURL) || !trustedURL(d.BaseURL) || d.Catalog == nil || d.ValidateModelID == nil {
			return Registry{}, errors.New("invalid provider registration")
		}
		r.entries[d.ID] = d
		r.ordered = append(r.ordered, d.Info)
	}
	return r, nil
}

func (r Registry) ValidModel(id, model string) bool {
	d, ok := r.entries[id]
	return ok && d.ValidateModelID(model)
}

func (r Registry) BaseURL(id string) (string, error) {
	d, ok := r.entries[id]
	if !ok {
		return "", ErrUnknownProvider
	}
	return d.BaseURL, nil
}
