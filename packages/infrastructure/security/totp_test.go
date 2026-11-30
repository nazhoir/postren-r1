package security

import (
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
)

func TestTOTPGenerateAndValidate(t *testing.T) {
	now := time.Now()
	secret, uri, err := (TOTP{}).Generate("Postren", "platform-admin")
	if err != nil {
		t.Fatal(err)
	}
	if secret == "" || uri == "" {
		t.Fatal("empty secret or otpauth URI")
	}
	code, err := totp.GenerateCode(secret, now)
	if err != nil {
		t.Fatal(err)
	}
	if !(TOTP{}).Validate(secret, code, now) {
		t.Fatal("freshly generated code rejected")
	}
	if (TOTP{}).Validate(secret, "000000", now) {
		t.Fatal("wrong code accepted")
	}
	stale := now.Add(-3 * time.Minute)
	oldCode, err := totp.GenerateCode(secret, stale)
	if err != nil {
		t.Fatal(err)
	}
	if (TOTP{}).Validate(secret, oldCode, now) {
		t.Fatal("code outside one-step skew accepted")
	}
}
