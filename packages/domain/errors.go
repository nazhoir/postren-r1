package domain

import "errors"

// ErrNotFound is the domain-level answer when a requested row does not exist.
var ErrNotFound = errors.New("not found")

// ErrForbidden indicates an authenticated caller lacks permission or active
// membership in the target tenant context.
var ErrForbidden = errors.New("forbidden")
