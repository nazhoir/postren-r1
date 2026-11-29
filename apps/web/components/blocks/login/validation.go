// Package login holds the login/claim form and its shared server-side
// validation. Validation is intentionally independent of authentication
// (TASK-011) so the form can show correct field errors today.
package login

import (
	"strings"

	"github.com/a-h/templ"
)

// FieldErrors maps a form field name to a user-facing error message.
type FieldErrors map[string]string

// Has reports whether field has an error.
func (e FieldErrors) Has(field string) bool {
	_, ok := e[field]
	return ok
}

// Validate checks the currently available login fields. Messages name a cause
// and an action; they never reveal which value was wrong.
func Validate(niy, password string) FieldErrors {
	errs := FieldErrors{}
	if strings.TrimSpace(niy) == "" {
		errs["niy"] = "NIY wajib diisi. Masukkan NIY yang diberikan lembaga."
	}
	if strings.TrimSpace(password) == "" {
		errs["password"] = "Password wajib diisi."
	}
	return errs
}

// AriaFor returns ARIA attributes for a field with an error.
func AriaFor(errs FieldErrors, field string) templ.Attributes {
	if !errs.Has(field) {
		return templ.Attributes{}
	}
	return templ.Attributes{
		"aria-invalid":     "true",
		"aria-describedby": field + "-error",
	}
}
