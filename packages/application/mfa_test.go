package application

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"postren/packages/domain"
)

type fakeMFASecretStore struct {
	secret  string
	saveErr error
}

func (f *fakeMFASecretStore) Save(_ context.Context, _, _, secret string) error {
	if f.saveErr != nil {
		return f.saveErr
	}
	f.secret = secret
	return nil
}

func (f *fakeMFASecretStore) Load(_ context.Context, _, _ string) (string, error) {
	return f.secret, nil
}

func (f *fakeMFASecretStore) Enable(context.Context, string, string) error { return nil }

type fakeTOTP struct{}

func (fakeTOTP) Generate(issuer, accountName string) (string, string, error) {
	return "JBSWY3DPEHPK3PXP", "otpauth://totp/" + issuer + ":" + accountName, nil
}

func (fakeTOTP) Validate(secret, code string, _ time.Time) bool {
	return secret == "JBSWY3DPEHPK3PXP" && code == "123456"
}

func TestMFAEnrollAndVerify(t *testing.T) {
	store := &fakeMFASecretStore{}
	svc := NewMFAService(store, fakeTOTP{}, time.Now)
	secret, uri, err := svc.Enroll(context.Background(), "foundation-1", "account-1", "Postren", "platform")
	if err != nil {
		t.Fatal(err)
	}
	if secret != "JBSWY3DPEHPK3PXP" || uri == "" || store.secret != secret {
		t.Fatalf("enroll = %q %q, stored %q", secret, uri, store.secret)
	}
	if err := svc.Verify(context.Background(), "foundation-1", "account-1", "123456"); err != nil {
		t.Fatalf("valid code rejected: %v", err)
	}
	if err := svc.Verify(context.Background(), "foundation-1", "account-1", "000000"); !errors.Is(err, ErrMFAInvalidCode) {
		t.Fatalf("invalid code = %v, want ErrMFAInvalidCode", err)
	}
	if err := svc.Confirm(context.Background(), "foundation-1", "account-1", "000000"); !errors.Is(err, ErrMFAInvalidCode) {
		t.Fatalf("confirm invalid code = %v, want ErrMFAInvalidCode", err)
	}
	if err := svc.Confirm(context.Background(), "foundation-1", "account-1", "123456"); err != nil {
		t.Fatalf("confirm valid code rejected: %v", err)
	}
	if _, _, err := svc.Enroll(context.Background(), "", "account-1", "Postren", "platform"); err == nil {
		t.Fatal("missing foundation accepted")
	}
}

func TestMFAVerifyWithoutEnrollment(t *testing.T) {
	svc := NewMFAService(&fakeMFASecretStore{}, fakeTOTP{}, time.Now)
	if err := svc.Verify(context.Background(), "foundation-1", "account-1", "123456"); !errors.Is(err, ErrMFANotEnrolled) {
		t.Fatalf("verify without enrollment = %v, want ErrMFANotEnrolled", err)
	}
}

func TestMFAService_Enroll_Audit(t *testing.T) {
	auditErr := errors.New("audit store unavailable")

	tests := []struct {
		name      string
		ctx       context.Context
		auditErr  error
		wantActor string
		wantErr   error
	}{
		{
			name:      "uses actor from context",
			ctx:       domain.WithActor(context.Background(), "admin-1"),
			wantActor: "admin-1",
		},
		{
			name:      "falls back to userID when actor absent",
			ctx:       context.Background(),
			wantActor: "account-1",
		},
		{
			name:     "propagates audit store failure",
			ctx:      domain.WithActor(context.Background(), "admin-1"),
			auditErr: auditErr,
			wantErr:  auditErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			auditStore := &recordingAuditStore{err: tt.auditErr}
			svc := NewMFAService(&fakeMFASecretStore{}, fakeTOTP{}, time.Now).
				WithAudit(NewAuditService(auditStore, nil))

			secret, uri, err := svc.Enroll(tt.ctx, "foundation-1", "account-1", "Postren", "platform")
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				if secret != "" || uri != "" {
					t.Fatalf("got secret=%q uri=%q on error, want empty", secret, uri)
				}
				return
			}
			if len(auditStore.entries) != 1 {
				t.Fatalf("audit entries = %d, want 1", len(auditStore.entries))
			}
			entry := auditStore.entries[0]
			if entry.FoundationID != "foundation-1" || entry.ActorID != tt.wantActor ||
				entry.Action != "mfa.enroll" || entry.Entity != "account" ||
				entry.EntityID != "account-1" || entry.Reason != "mfa enrolled" ||
				entry.Before != nil {
				t.Fatalf("unexpected audit entry: %+v", entry)
			}
			afterStr := string(entry.After)
			if strings.Contains(afterStr, secret) {
				t.Fatalf("audit After leaked TOTP secret: %s", afterStr)
			}
			if strings.Contains(afterStr, uri) || strings.Contains(afterStr, "otpauth://") {
				t.Fatalf("audit After leaked otpauth URI: %s", afterStr)
			}
			var after string
			if err := json.Unmarshal(entry.After, &after); err != nil {
				t.Fatalf("unmarshal after: %v", err)
			}
			if after != "enrolled" {
				t.Fatalf("after = %q, want %q", after, "enrolled")
			}
		})
	}
}

func TestMFAService_Confirm_Audit(t *testing.T) {
	auditErr := errors.New("audit store unavailable")

	tests := []struct {
		name      string
		ctx       context.Context
		auditErr  error
		wantActor string
		wantErr   error
	}{
		{
			name:      "uses actor from context",
			ctx:       domain.WithActor(context.Background(), "admin-1"),
			wantActor: "admin-1",
		},
		{
			name:      "falls back to userID when actor absent",
			ctx:       context.Background(),
			wantActor: "account-1",
		},
		{
			name:     "propagates audit store failure",
			ctx:      domain.WithActor(context.Background(), "admin-1"),
			auditErr: auditErr,
			wantErr:  auditErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			store := &fakeMFASecretStore{secret: "JBSWY3DPEHPK3PXP"}
			auditStore := &recordingAuditStore{err: tt.auditErr}
			svc := NewMFAService(store, fakeTOTP{}, time.Now).
				WithAudit(NewAuditService(auditStore, nil))

			err := svc.Confirm(tt.ctx, "foundation-1", "account-1", "123456")
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}
			if len(auditStore.entries) != 1 {
				t.Fatalf("audit entries = %d, want 1", len(auditStore.entries))
			}
			entry := auditStore.entries[0]
			if entry.FoundationID != "foundation-1" || entry.ActorID != tt.wantActor ||
				entry.Action != "mfa.confirm" || entry.Entity != "account" ||
				entry.EntityID != "account-1" || entry.Reason != "mfa confirmed" ||
				entry.Before != nil {
				t.Fatalf("unexpected audit entry: %+v", entry)
			}
			afterStr := string(entry.After)
			if strings.Contains(afterStr, store.secret) || strings.Contains(afterStr, "otpauth://") {
				t.Fatalf("audit After leaked TOTP secret or URI: %s", afterStr)
			}
			var after string
			if err := json.Unmarshal(entry.After, &after); err != nil {
				t.Fatalf("unmarshal after: %v", err)
			}
			if after != "enabled" {
				t.Fatalf("after = %q, want %q", after, "enabled")
			}
		})
	}
}
