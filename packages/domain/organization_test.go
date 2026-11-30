package domain_test

import (
	"testing"

	"postren/packages/domain"
)

func TestFoundation_Validate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		foundation domain.Foundation
		wantErr    bool
	}{
		{
			name:       "valid simple subdomain",
			foundation: domain.Foundation{Name: "Yayasan Al-Falah", Subdomain: "alfalah"},
			wantErr:    false,
		},
		{
			name:       "valid hyphenated subdomain with digits",
			foundation: domain.Foundation{Name: "Yayasan 1", Subdomain: "al-falah-2026"},
			wantErr:    false,
		},
		{
			name:       "missing name",
			foundation: domain.Foundation{Subdomain: "alfalah"},
			wantErr:    true,
		},
		{
			name:       "missing subdomain",
			foundation: domain.Foundation{Name: "Yayasan Al-Falah"},
			wantErr:    true,
		},
		{
			name:       "uppercase subdomain rejected",
			foundation: domain.Foundation{Name: "Yayasan", Subdomain: "AlFalah"},
			wantErr:    true,
		},
		{
			name:       "leading hyphen rejected",
			foundation: domain.Foundation{Name: "Yayasan", Subdomain: "-alfalah"},
			wantErr:    true,
		},
		{
			name:       "trailing hyphen rejected",
			foundation: domain.Foundation{Name: "Yayasan", Subdomain: "alfalah-"},
			wantErr:    true,
		},
		{
			name:       "consecutive hyphens rejected",
			foundation: domain.Foundation{Name: "Yayasan", Subdomain: "al--falah"},
			wantErr:    true,
		},
		{
			name:       "underscore rejected",
			foundation: domain.Foundation{Name: "Yayasan", Subdomain: "al_falah"},
			wantErr:    true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := tc.foundation.Validate()
			if (err != nil) != tc.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestInstitution_Validate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		inst    domain.Institution
		wantErr bool
	}{
		{
			name: "valid institution",
			inst: domain.Institution{
				FoundationID:   "fnd-1",
				Name:           "MA Al-Falah",
				Type:           "madrasah",
				EducationLevel: "MA",
			},
			wantErr: false,
		},
		{
			name: "missing foundation id",
			inst: domain.Institution{
				Name:           "MA Al-Falah",
				Type:           "madrasah",
				EducationLevel: "MA",
			},
			wantErr: true,
		},
		{
			name: "missing name",
			inst: domain.Institution{
				FoundationID:   "fnd-1",
				Type:           "madrasah",
				EducationLevel: "MA",
			},
			wantErr: true,
		},
		{
			name: "missing type",
			inst: domain.Institution{
				FoundationID:   "fnd-1",
				Name:           "MA Al-Falah",
				EducationLevel: "MA",
			},
			wantErr: true,
		},
		{
			name: "missing education level",
			inst: domain.Institution{
				FoundationID: "fnd-1",
				Name:         "MA Al-Falah",
				Type:         "madrasah",
			},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := tc.inst.Validate()
			if (err != nil) != tc.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}
