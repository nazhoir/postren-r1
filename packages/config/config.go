// Package config loads runtime configuration from environment variables.
// Values are read once at startup and passed into the composition root.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultDBMaxConns    int32 = 25
	defaultDBMinConns    int32 = 5
	defaultPIIKeyVersion int   = 1
)

// Config is the runtime configuration for the web application.
type Config struct {
	Port                int
	DatabaseURL         string
	PlatformDatabaseURL string
	DBMaxConns          int32
	DBMinConns          int32
	SessionSecret       string
	AppEnv              string
	Development         bool
	ShutdownTimeout     time.Duration
	TrustedProxyCIDR    string

	SMTPHost     string
	SMTPPort     string
	SMTPUser     string
	SMTPPassword string
	SMTPFrom     string

	TurnstileSiteKey   string
	TurnstileSecretKey string

	// Base64-encoded 32-byte keys. Never logged or written to templates.
	EncryptionKey string
	BlindIndexKey string
	PIIKeyVersion int

	WebhookURL       string
	WebhookMasterKey string

	S3Endpoint  string
	S3Bucket    string
	S3AccessKey string
	S3SecretKey string
	S3Region    string
}

// isPlaceholder reports whether a secret value is empty or still contains a
// template placeholder (e.g. REPLACE_WITH_*).
func isPlaceholder(v string) bool {
	trimmed := strings.TrimSpace(v)
	return trimmed == "" || strings.HasPrefix(trimmed, "REPLACE_WITH_")
}

// Validate enforces runtime configuration invariants, failing fast in
// production if any mandatory secret is missing or still a placeholder.
func (c Config) Validate() error {
	switch c.AppEnv {
	case "development", "test", "production":
	default:
		return fmt.Errorf("invalid APP_ENV %q", c.AppEnv)
	}
	if c.DBMaxConns < 1 {
		return fmt.Errorf("invalid DB_MAX_CONNS %d: must be >= 1", c.DBMaxConns)
	}
	if c.DBMinConns < 0 || c.DBMinConns > c.DBMaxConns {
		return fmt.Errorf("invalid DB_MIN_CONNS %d: must be between 0 and DB_MAX_CONNS (%d)", c.DBMinConns, c.DBMaxConns)
	}
	if c.PIIKeyVersion < 1 {
		return fmt.Errorf("invalid PII_KEY_VERSION %d: must be >= 1", c.PIIKeyVersion)
	}
	if c.AppEnv == "production" {
		required := []struct {
			name  string
			value string
		}{
			{"DATABASE_URL", c.DatabaseURL},
			{"SESSION_SECRET", c.SessionSecret},
			{"ENCRYPTION_KEY", c.EncryptionKey},
			{"BLIND_INDEX_KEY", c.BlindIndexKey},
			{"TURNSTILE_SECRET_KEY", c.TurnstileSecretKey},
			{"WEBHOOK_MASTER_SECRET", c.WebhookMasterKey},
		}
		var invalid []string
		for _, item := range required {
			if isPlaceholder(item.value) {
				invalid = append(invalid, item.name)
			}
		}
		if len(invalid) > 0 {
			return fmt.Errorf("production config requires non-placeholder values for: %s", strings.Join(invalid, ", "))
		}
	}
	return nil
}

// Load reads and validates configuration. PORT=0 means the caller should walk
// the development port range; in production mandatory secrets fail fast.
func Load() (Config, error) {
	port := 0
	if raw := os.Getenv("PORT"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 || value > 65535 {
			return Config{}, fmt.Errorf("invalid PORT %q", raw)
		}
		port = value
	}

	appEnv := os.Getenv("APP_ENV")
	if appEnv == "" {
		appEnv = "development"
	}

	dbMaxConns, err := parseInt32Env("DB_MAX_CONNS", defaultDBMaxConns)
	if err != nil {
		return Config{}, err
	}
	dbMinConns, err := parseInt32Env("DB_MIN_CONNS", defaultDBMinConns)
	if err != nil {
		return Config{}, err
	}
	if os.Getenv("DB_MIN_CONNS") == "" && dbMinConns > dbMaxConns {
		dbMinConns = dbMaxConns
	}
	piiKeyVersion, err := parseIntEnv("PII_KEY_VERSION", defaultPIIKeyVersion)
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		Port:                port,
		DatabaseURL:         os.Getenv("DATABASE_URL"),
		PlatformDatabaseURL: os.Getenv("PLATFORM_DATABASE_URL"),
		DBMaxConns:          dbMaxConns,
		DBMinConns:          dbMinConns,
		SessionSecret:       os.Getenv("SESSION_SECRET"),
		AppEnv:              appEnv,
		Development:         isDevelopment(),
		ShutdownTimeout:     10 * time.Second,
		TrustedProxyCIDR:    os.Getenv("TRUSTED_PROXY_CIDR"),
		SMTPHost:            os.Getenv("SMTP_HOST"),
		SMTPPort:            os.Getenv("SMTP_PORT"),
		SMTPUser:            os.Getenv("SMTP_USER"),
		SMTPPassword:        os.Getenv("SMTP_PASSWORD"),
		SMTPFrom:            os.Getenv("SMTP_FROM"),
		TurnstileSiteKey:    os.Getenv("TURNSTILE_SITE_KEY"),
		TurnstileSecretKey:  os.Getenv("TURNSTILE_SECRET_KEY"),
		EncryptionKey:       os.Getenv("ENCRYPTION_KEY"),
		BlindIndexKey:       os.Getenv("BLIND_INDEX_KEY"),
		PIIKeyVersion:       piiKeyVersion,
		WebhookURL:          os.Getenv("WEBHOOK_URL"),
		WebhookMasterKey:    os.Getenv("WEBHOOK_MASTER_SECRET"),
		S3Endpoint:          os.Getenv("S3_ENDPOINT"),
		S3Bucket:            os.Getenv("S3_BUCKET"),
		S3AccessKey:         os.Getenv("S3_ACCESS_KEY"),
		S3SecretKey:         os.Getenv("S3_SECRET_KEY"),
		S3Region:            os.Getenv("S3_REGION"),
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func parseIntEnv(key string, fallback int) (int, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid %s %q", key, raw)
	}
	return v, nil
}

func parseInt32Env(key string, fallback int32) (int32, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	v, err := strconv.ParseInt(raw, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("invalid %s %q", key, raw)
	}
	return int32(v), nil
}

// isDevelopment preserves the existing templ/Tailwind signals. APP_ENV only
// controls log level; changing asset mode here would break hot reload.
func isDevelopment() bool {
	return os.Getenv("SHADCN_TEMPL_DEV") == "true" ||
		os.Getenv("TEMPL_DEV_MODE") == "true" ||
		strings.EqualFold(os.Getenv("GO_ENV"), "development")
}
