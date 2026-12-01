package login

import "testing"

func TestValidate(t *testing.T) {
	tests := []struct {
		name     string
		niy      string
		password string
		want     []string
	}{
		{name: "empty", want: []string{"niy", "password"}},
		{name: "whitespace", niy: "  ", password: "\t", want: []string{"niy", "password"}},
		{name: "missing password", niy: "2026001", want: []string{"password"}},
		{name: "valid", niy: "2026001", password: "rahasia", want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errs := Validate(tt.niy, tt.password)
			if len(errs) != len(tt.want) {
				t.Fatalf("errors = %v, want fields %v", errs, tt.want)
			}
			for _, field := range tt.want {
				if !errs.Has(field) {
					t.Fatalf("missing error for %q: %v", field, errs)
				}
				if errs[field] == "" {
					t.Fatalf("empty message for %q", field)
				}
			}
		})
	}
}

func TestValidateClaim(t *testing.T) {
	tests := []struct {
		name      string
		code      string
		nik       string
		birthDate string
		want      []string
	}{
		{name: "valid", code: "claim-e2e-001", nik: "3207000000000015", birthDate: "1990-06-15"},
		{name: "empty", want: []string{"code", "nik", "birth_date"}},
		{name: "short code", code: "abc", nik: "3207000000000015", birthDate: "1990-06-15", want: []string{"code"}},
		{name: "short nik", code: "claim-e2e-001", nik: "123", birthDate: "1990-06-15", want: []string{"nik"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errs := ValidateClaim(tt.code, tt.nik, tt.birthDate)
			if len(errs) != len(tt.want) {
				t.Fatalf("errors = %v, want fields %v", errs, tt.want)
			}
			for _, field := range tt.want {
				if !errs.Has(field) || errs[field] == "" {
					t.Fatalf("missing or empty error for %q: %v", field, errs)
				}
			}
		})
	}
}

func TestAriaFor(t *testing.T) {
	if len(AriaFor(FieldErrors{}, "niy")) != 0 {
		t.Fatal("clean field should have no ARIA error attributes")
	}
	attrs := AriaFor(FieldErrors{"niy": "wajib"}, "niy")
	if attrs["aria-invalid"] != "true" || attrs["aria-describedby"] != "niy-error" {
		t.Fatalf("unexpected ARIA attributes: %v", attrs)
	}
}

func TestValidateInstitutionAndAttendance(t *testing.T) {
	inst := ValidateInstitution(" ", "", "")
	for _, field := range []string{"name", "type", "education_level"} {
		if !inst.Has(field) || inst[field] == "" {
			t.Fatalf("institution validation missing %q: %v", field, inst)
		}
	}
	if errs := ValidateInstitution(" SD Melati ", "school", "SD"); len(errs) != 0 {
		t.Fatalf("valid institution got errors: %v", errs)
	}

	att := ValidateAttendance("", "2026-12-01", "present")
	if !att.Has("student_id") {
		t.Fatalf("attendance validation missing student_id: %v", att)
	}
	if errs := ValidateAttendance("user-1", "2026-12-01", "present"); len(errs) != 0 {
		t.Fatalf("valid attendance got errors: %v", errs)
	}
}
