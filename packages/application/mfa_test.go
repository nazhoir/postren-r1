package application

import (
	"context"
	"errors"
	"testing"
	"time"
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
