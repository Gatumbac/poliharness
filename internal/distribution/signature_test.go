package distribution

import (
	"github.com/sigstore/sigstore-go/pkg/root"
	"github.com/sigstore/sigstore-go/pkg/testing/ca"
	"github.com/sigstore/sigstore-go/pkg/verify"
	"testing"
)

func TestSigstoreIdentity(t *testing.T) {
	if _, err := root.NewTrustedRootFromJSON(trustedRoot); err != nil {
		t.Fatal(err)
	}
	const v = "v0.1.0-rc.1"
	manifest := []byte("synthetic manifest")
	if verifyBundle(v, manifest, []byte("{}")) {
		t.Fatal("empty bundle")
	}
	authority, err := ca.NewVirtualSigstore()
	if err != nil {
		t.Fatal(err)
	}
	// The local authority provides synthetic timestamps and log entries, without a CT service.
	verifier, err := verify.NewSignedEntityVerifier(authority, verify.WithObserverTimestamps(1), verify.WithTransparencyLog(1))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		identity, provider string
		want               bool
	}{
		{workflow + v, issuer, true},
		{workflow + "v0.2.0", issuer, false},
		{workflow + v, "https://invalid.example", false},
		{"https://github.com/other/repo/.github/workflows/distribution.yml@refs/tags/" + v, issuer, false},
		{"https://github.com/" + repo + "/.github/workflows/ci.yml@refs/tags/" + v, issuer, false},
	} {
		entity, e := authority.Sign(tc.identity, tc.provider, manifest)
		if e != nil {
			t.Fatal(e)
		}
		if verifyIdentity(verifier, entity, v, manifest) != tc.want || verifyIdentity(verifier, entity, v, []byte("modified")) {
			t.Fatalf("unexpected policy result for %s", tc.identity)
		}
	}
}
