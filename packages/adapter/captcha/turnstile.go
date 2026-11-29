// Package captcha contains real verification adapters for public forms.
package captcha

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const defaultEndpoint = "https://challenges.cloudflare.com/turnstile/v0/siteverify"

// Config is read from environment; the secret is never hardcoded.
type Config struct {
	SiteKey    string
	SecretKey  string
	Endpoint   string
	HTTPClient *http.Client
}

// TurnstileVerifier checks a Cloudflare Turnstile token server-side.
type TurnstileVerifier struct {
	cfg    Config
	client *http.Client
}

func NewTurnstileVerifier(cfg Config) (*TurnstileVerifier, error) {
	if cfg.SecretKey == "" {
		return nil, errors.New("captcha: TURNSTILE_SECRET_KEY is required")
	}
	if cfg.Endpoint == "" {
		cfg.Endpoint = defaultEndpoint
	}
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &http.Client{Timeout: 5 * time.Second}
	}
	return &TurnstileVerifier{cfg: cfg, client: cfg.HTTPClient}, nil
}

type verificationResponse struct {
	Success    bool     `json:"success"`
	ErrorCodes []string `json:"error-codes"`
}

// Verify returns nil only when Cloudflare accepts the token.
func (v *TurnstileVerifier) Verify(ctx context.Context, token, remoteIP string) error {
	if token == "" {
		return errors.New("captcha: token is required")
	}
	form := url.Values{
		"secret":   {v.cfg.SecretKey},
		"response": {token},
	}
	if remoteIP != "" {
		form.Set("remoteip", remoteIP)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, v.cfg.Endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := v.client.Do(req)
	if err != nil {
		return fmt.Errorf("captcha request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("captcha status %d", resp.StatusCode)
	}
	var result verificationResponse
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("captcha read: %w", err)
	}
	if err := json.NewDecoder(bytes.NewReader(body)).Decode(&result); err != nil {
		return fmt.Errorf("captcha decode: %w", err)
	}
	if !result.Success {
		return fmt.Errorf("captcha rejected: %s", strings.Join(result.ErrorCodes, ","))
	}
	return nil
}
