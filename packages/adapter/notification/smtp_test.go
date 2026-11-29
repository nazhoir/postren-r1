package notification

import (
	"context"
	"net/smtp"
	"strings"
	"testing"
)

func validConfig() Config {
	return Config{Host: "relay.internal", Port: "587", User: "postren", Password: "relay-secret", From: "no-reply@pilot.postren.example"}
}

func TestNewSMTPNotifierRequiresConfig(t *testing.T) {
	for _, cfg := range []Config{
		{},
		{Port: "587", User: "u", Password: "p", From: "f"},
		{Host: "h", User: "u", Password: "p", From: "f"},
	} {
		if _, err := NewSMTPNotifier(cfg); err == nil {
			t.Fatalf("accepted incomplete config: %+v", cfg)
		}
	}
}

func TestSendOTP(t *testing.T) {
	n, err := NewSMTPNotifier(validConfig())
	if err != nil {
		t.Fatal(err)
	}
	var gotAddr, gotFrom string
	var gotTo []string
	var gotMsg []byte
	n.send = func(addr string, _ smtp.Auth, from string, to []string, msg []byte) error {
		gotAddr, gotFrom, gotTo, gotMsg = addr, from, to, msg
		return nil
	}
	if err := n.SendOTP(context.Background(), "20260021", "user@pilot.postren.example", "123456"); err != nil {
		t.Fatal(err)
	}
	if gotAddr != "relay.internal:587" || gotFrom != validConfig().From || len(gotTo) != 1 || gotTo[0] != "user@pilot.postren.example" {
		t.Fatalf("addr=%q from=%q to=%v", gotAddr, gotFrom, gotTo)
	}
	body := string(gotMsg)
	if !strings.Contains(body, "123456") || !strings.Contains(body, "20260021") {
		t.Fatalf("message missing OTP/NIY: %s", body)
	}
	if strings.Contains(body, "relay-secret") {
		t.Fatal("SMTP password leaked into message")
	}
}

func TestSendOTPWithMailpitWithoutAuth(t *testing.T) {
	n, err := NewSMTPNotifier(Config{Host: "localhost", Port: "1025", From: "no-reply@pilot.postren.example"})
	if err != nil {
		t.Fatal(err)
	}
	var gotAuth smtp.Auth
	n.send = func(_ string, auth smtp.Auth, _ string, _ []string, _ []byte) error {
		gotAuth = auth
		return nil
	}
	if err := n.SendOTP(context.Background(), "20260021", "user@pilot.postren.example", "123456"); err != nil {
		t.Fatal(err)
	}
	if gotAuth != nil {
		t.Fatalf("Mailpit must not require SMTP auth, got %T", gotAuth)
	}
}

func TestSendOTPRejectsEmptyRecipient(t *testing.T) {
	n, _ := NewSMTPNotifier(validConfig())
	if err := n.SendOTP(context.Background(), "20260021", "", "123456"); err == nil {
		t.Fatal("empty recipient accepted")
	}
}
