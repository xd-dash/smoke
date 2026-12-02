// Package sopsage is Smoke's optional SOPS/age capability boundary.
//
// The implementation is intentionally separate from Smoke core and GHXD. A
// caller that does not compose secret-store behavior does not need to import
// SOPS or age dependencies.
package sopsage

import (
	"context"

	"github.com/getsops/sops/v3/decrypt"
)

// Resolver describes the minimal secret-resolution contract used by Smoke
// qualifications. Implementations may use SOPS/age, repository secrets, or a
// test fixture without changing callers.
type Resolver interface {
	Resolve(context.Context, []byte) ([]byte, error)
}

// File decrypts a SOPS-encrypted file using the SOPS/age configuration exposed
// to the process (for example SOPS_AGE_KEY_FILE). The dependency is confined
// to this module; callers that do not import sopsage do not link SOPS or age.
func File(path, format string) ([]byte, error) {
	return decrypt.File(path, format)
}

// Data decrypts SOPS-encrypted bytes in the requested format.
func Data(encrypted []byte, format string) ([]byte, error) {
	return decrypt.Data(encrypted, format)
}
