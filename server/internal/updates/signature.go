package updates

import (
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"os"
	"strings"
)

// Release signatures. The release workflow signs SHA256SUMS with an Ed25519 key that only GitHub
// Actions holds (the RELEASE_SIGNING_KEY secret) and publishes SHA256SUMS.sig next to it. The
// updater asks the installed kiestoon binary to check that signature before it trusts any checksum,
// so somebody who can only change release files (or the download mirror) cannot install a package.

// TrustedKeys are the public keys (base64, 32 bytes) whose signatures are accepted. While the list
// is empty, releases are not signed and VerifyRelease reports ErrSigningOff. To change the key,
// release a version that trusts both the old and the new key first.
var TrustedKeys = []string{
	"aSH3dRaUcjTodP7XBr1Ue+DdxnSNhHM5/K3H+F6rf14=", // release key since December 2026
}

var (
	// ErrSigningOff: this build trusts no signing key, so there is nothing to check.
	ErrSigningOff = errors.New("release signing is not configured in this build")
	// ErrBadSignature: the signature is missing or made by another key.
	ErrBadSignature = errors.New("the release signature is missing or not valid")
)

// VerifyRelease checks sig (a raw 64-byte Ed25519 signature) over data against the trusted keys.
func VerifyRelease(data, sig []byte, keys []string) error {
	if len(keys) == 0 {
		return ErrSigningOff
	}
	if len(sig) != ed25519.SignatureSize {
		return ErrBadSignature
	}
	for _, k := range keys {
		pub, err := base64.StdEncoding.DecodeString(strings.TrimSpace(k))
		if err != nil || len(pub) != ed25519.PublicKeySize {
			continue
		}
		if ed25519.Verify(ed25519.PublicKey(pub), data, sig) {
			return nil
		}
	}
	return ErrBadSignature
}

// VerifyReleaseFiles checks a signature file against a signed file with the trusted keys. A missing
// signature file counts as a bad signature.
func VerifyReleaseFiles(file, sigFile string) error {
	if len(TrustedKeys) == 0 {
		return ErrSigningOff
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	sig, err := os.ReadFile(sigFile)
	if err != nil {
		return ErrBadSignature
	}
	return VerifyRelease(data, sig, TrustedKeys)
}
