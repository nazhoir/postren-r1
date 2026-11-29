package domain

import (
	"errors"
	"regexp"
	"time"
)

var (
	ErrConflict      = errors.New("conflict")
	validSubdomainRe = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
)

// Foundation is the root tenant. It is deliberately not tenant-scoped.
type Foundation struct {
	ID        string     `db:"id"`
	Name      string     `db:"name"`
	Subdomain string     `db:"subdomain"`
	CreatedAt time.Time  `db:"created_at"`
	UpdatedAt time.Time  `db:"updated_at"`
	DeletedAt *time.Time `db:"deleted_at"`
}

func (f Foundation) Validate() error {
	if f.Name == "" || f.Subdomain == "" {
		return errors.New("foundation name and subdomain are required")
	}
	if !validSubdomainRe.MatchString(f.Subdomain) {
		return errors.New("subdomain must be lowercase letters, digits or hyphens")
	}
	return nil
}

// Institution belongs to one foundation and has exactly one education level.
type Institution struct {
	ID             string     `db:"id"`
	FoundationID   string     `db:"foundation_id"`
	Name           string     `db:"name"`
	Type           string     `db:"type"`
	EducationLevel string     `db:"education_level"`
	CreatedAt      time.Time  `db:"created_at"`
	UpdatedAt      time.Time  `db:"updated_at"`
	DeletedAt      *time.Time `db:"deleted_at"`
}

func (i Institution) Validate() error {
	if i.FoundationID == "" || i.Name == "" || i.Type == "" || i.EducationLevel == "" {
		return errors.New("institution foundation, name, type and education level are required")
	}
	return nil
}

// Position is a jabatan in the foundation hierarchy.
type Position struct {
	ID           string     `db:"id"`
	FoundationID string     `db:"foundation_id"`
	Name         string     `db:"name"`
	ParentID     string     `db:"parent_id"`
	CreatedAt    time.Time  `db:"created_at"`
	UpdatedAt    time.Time  `db:"updated_at"`
	DeletedAt    *time.Time `db:"deleted_at"`
}
