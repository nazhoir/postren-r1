// Package notification contains real delivery adapters for the ports used by
// the application layer. R1 sends OTP by email, not through a fake notifier.
package notification

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/smtp"
	"strings"
)

// Config comes from environment variables; no credential is stored in code.
type Config struct {
	Host     string
	Port     string
	User     string
	Password string
	From     string
}

// SMTPNotifier implements application.Notifier with an SMTP relay.
type SMTPNotifier struct {
	cfg  Config
	send func(addr string, auth smtp.Auth, from string, to []string, msg []byte) error
}

func NewSMTPNotifier(cfg Config) (*SMTPNotifier, error) {
	// User/Password are optional: Mailpit on localhost accepts unauthenticated
	// SMTP, which is the R1 development relay.
	switch {
	case cfg.Host == "", cfg.Port == "", cfg.From == "":
		return nil, errors.New("notification: SMTP_HOST, SMTP_PORT and SMTP_FROM are required")
	}
	return &SMTPNotifier{cfg: cfg, send: smtp.SendMail}, nil
}

// SendOTP mails a one-time code to the account email. The password is never
// included in the message or in logs.
func (n *SMTPNotifier) SendOTP(ctx context.Context, niy, email, code string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if email == "" || code == "" {
		return errors.New("notification: email and code are required")
	}
	var msg strings.Builder
	fmt.Fprintf(&msg, "From: %s\r\nTo: %s\r\nSubject: Kode OTP Postren\r\n\r\n", n.cfg.From, email)
	fmt.Fprintf(&msg, "NIY: %s\r\nKode OTP: %s\r\nSegera masukkan kode ini untuk melanjutkan. Jangan bagikan kode ini.\r\n", niy, code)

	var auth smtp.Auth
	if n.cfg.User != "" {
		auth = smtp.PlainAuth("", n.cfg.User, n.cfg.Password, n.cfg.Host)
	}
	addr := net.JoinHostPort(n.cfg.Host, n.cfg.Port)
	return n.send(addr, auth, n.cfg.From, []string{email}, []byte(msg.String()))
}
