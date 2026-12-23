package distribution

import (
	"bytes"
	_ "embed"

	"github.com/sigstore/sigstore-go/pkg/bundle"
	"github.com/sigstore/sigstore-go/pkg/root"
	"github.com/sigstore/sigstore-go/pkg/verify"
)

//go:embed trusted_root.json
var trustedRoot []byte

const issuer = "https://token.actions.githubusercontent.com"
const workflow = "https://github.com/" + repo + "/.github/workflows/distribution.yml@refs/tags/"
const proof = "SHA256SUMS.sigstore.json"

// Use the embedded TUF snapshot so rollback never needs a network connection.
func verifyBundle(v string, manifest, sig []byte) bool {
	if !versionPattern.MatchString(v) || len(manifest) == 0 {
		return false
	}
	tr, e := root.NewTrustedRootFromJSON(trustedRoot)
	if e != nil {
		return false
	}
	var b bundle.Bundle
	if b.UnmarshalJSON(sig) != nil {
		return false
	}
	verifier, e := verify.NewSignedEntityVerifier(tr, verify.WithTransparencyLog(1), verify.WithObserverTimestamps(1), verify.WithSignedCertificateTimestamps(1))
	if e != nil {
		return false
	}
	return verifyIdentity(verifier, &b, v, manifest)
}
func verifyIdentity(verifier *verify.Verifier, b verify.SignedEntity, v string, manifest []byte) bool {
	id, e := verify.NewShortCertificateIdentity(issuer, "", workflow+v, "")
	if e != nil {
		return false
	}
	_, e = verifier.Verify(b, verify.NewPolicy(verify.WithArtifact(bytes.NewReader(manifest)), verify.WithCertificateIdentity(id)))
	return e == nil
}

var signature = verifyBundle
