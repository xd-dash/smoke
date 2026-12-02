// Package sopsage is Smoke's optional SOPS/age capability boundary.
//
// The implementation is intentionally separate from Smoke core and GHXD. A
// caller that does not compose secret-store behavior does not need to import
// SOPS or age dependencies.
package sopsage

import "context"

// Resolver describes the minimal secret-resolution contract used by Smoke
// qualifications. Implementations may use SOPS/age, repository secrets, or a
// test fixture without changing callers.
type Resolver interface {
	Resolve(context.Context, []byte) ([]byte, error)
}
