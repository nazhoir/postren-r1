// Package login holds the login/claim form and its shared server-side
// validation. Validation is intentionally independent of authentication
// (TASK-011) so the form can show correct field errors today.
package login

import (
	"strings"

	"github.com/a-h/templ"
	"github.com/go-playground/validator/v10"
)

var formValidator = validator.New()

type claimForm struct {
	Code      string `validate:"required,min=4,max=128"`
	NIK       string `validate:"required,min=12,max=20"`
	BirthDate string `validate:"required"`
}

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

// ValidateClaim applies the shared validator/v10 rules to public claim input.
// It checks shape only; identity matching remains in ClaimService.
func ValidateClaim(code, nik, birthDate string) FieldErrors {
	errs := FieldErrors{}
	err := formValidator.Struct(claimForm{
		Code: strings.TrimSpace(code), NIK: strings.TrimSpace(nik), BirthDate: strings.TrimSpace(birthDate),
	})
	if err == nil {
		return errs
	}
	validationErrors, ok := err.(validator.ValidationErrors)
	if !ok {
		errs["form"] = "Form klaim tidak dapat diverifikasi."
		return errs
	}
	for _, fieldErr := range validationErrors {
		switch fieldErr.Field() {
		case "Code":
			errs["code"] = "Kode aktivasi wajib diisi (4 sampai 128 karakter)."
		case "NIK":
			errs["nik"] = "NIK wajib diisi (12 sampai 20 digit)."
		case "BirthDate":
			errs["birth_date"] = "Tanggal lahir wajib diisi."
		}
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
