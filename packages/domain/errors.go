package domain

import "errors"

// ErrNotFound is the domain-level answer when a requested row does not exist.
var ErrNotFound = errors.New("not found")
