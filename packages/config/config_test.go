package config

import (
	"strings"
	"testing"
)

func setValidProdSecrets(t *testing.T) {
	t.Helper()
	t.Setenv("DATABASE_URL", "postgres://postren_app:secret@db:5432/postren?sslmode=disable")
	t.Setenv("SESSION_SECRET", "prod-session-secret-0123456789abcdef")
	t.Setenv("ENCRYPTION_KEY", "AQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQE=")
	t.Setenv("BLIND_INDEX_KEY", "AgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgI=")
	t.Setenv("TURNSTILE_SECRET_KEY", "0x4AAAAAAA_prod_secret_key")
	t.Setenv("WEBHOOK_MASTER_SECRET", "prod-webhook-master-secret-0123456789")
}

func TestLoadPort(t *testing.T) {
	tests := []struct {
		name    string
		port    string
		want    int
		wantErr bool
	}{
		{name: "unset walks range", want: 0},
		{name: "explicit port", port: "8091", want: 8091},
		{name: "invalid", port: "abc", wantErr: true},
		{name: "out of range", port: "70000", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("PORT", tt.port)
			t.Setenv("APP_ENV", "")
			cfg, err := Load()
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if cfg.Port != tt.want {
				t.Fatalf("Port = %d, want %d", cfg.Port, tt.want)
			}
		})
	}
}

func TestLoadAppEnv(t *testing.T) {
	tests := []struct {
		value   string
		want    string
		wantErr bool
	}{
		{value: "", want: "development"},
		{value: "test", want: "test"},
		{value: "production", want: "production"},
		{value: "staging", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.value, func(t *testing.T) {
			t.Setenv("APP_ENV", tt.value)
			t.Setenv("PORT", "")
			if tt.value == "production" {
				setValidProdSecrets(t)
			}
			cfg, err := Load()
			if tt.wantErr {
				if err == nil || !strings.Contains(err.Error(), "APP_ENV") {
					t.Fatalf("expected APP_ENV error, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if cfg.AppEnv != tt.want {
				t.Fatalf("AppEnv = %q, want %q", cfg.AppEnv, tt.want)
			}
		})
	}
}

func TestLoadProductionFailFastOnMissingOrPlaceholderSecrets(t *testing.T) {
	secretEnvs := []string{
		"DATABASE_URL",
		"SESSION_SECRET",
		"ENCRYPTION_KEY",
		"BLIND_INDEX_KEY",
		"TURNSTILE_SECRET_KEY",
		"WEBHOOK_MASTER_SECRET",
	}

	for _, envKey := range secretEnvs {
		t.Run("empty_"+envKey, func(t *testing.T) {
			t.Setenv("APP_ENV", "production")
			setValidProdSecrets(t)
			t.Setenv(envKey, "")
			_, err := Load()
			if err == nil {
				t.Fatalf("expected error when %s is empty in production", envKey)
			}
			if !strings.Contains(err.Error(), envKey) {
				t.Fatalf("error %q should name missing secret %s", err.Error(), envKey)
			}
		})

		t.Run("placeholder_"+envKey, func(t *testing.T) {
			t.Setenv("APP_ENV", "production")
			setValidProdSecrets(t)
			t.Setenv(envKey, "REPLACE_WITH_REAL_SECRET")
			_, err := Load()
			if err == nil {
				t.Fatalf("expected error when %s has REPLACE_WITH_ placeholder in production", envKey)
			}
			if !strings.Contains(err.Error(), envKey) {
				t.Fatalf("error %q should name placeholder secret %s", err.Error(), envKey)
			}
		})
	}
}

func TestIsPlaceholder(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"", true},
		{"   ", true},
		{"REPLACE_WITH_KEY", true},
		{"  REPLACE_WITH_SECRET  ", true},
		{"real-secret-value", false},
	}
	for _, tc := range cases {
		if got := isPlaceholder(tc.in); got != tc.want {
			t.Errorf("isPlaceholder(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestLoadPoolPIIAndS3Fields(t *testing.T) {
	t.Setenv("APP_ENV", "test")
	t.Setenv("DB_MAX_CONNS", "40")
	t.Setenv("DB_MIN_CONNS", "8")
	t.Setenv("PII_KEY_VERSION", "2")
	t.Setenv("PLATFORM_DATABASE_URL", "postgres://postren_platform_admin:pw@db:5432/postren")
	t.Setenv("S3_ENDPOINT", "http://minio:9000")
	t.Setenv("S3_BUCKET", "postren-files")
	t.Setenv("S3_ACCESS_KEY", "minio-key")
	t.Setenv("S3_SECRET_KEY", "minio-secret")
	t.Setenv("S3_REGION", "ap-southeast-3")
	t.Setenv("TRUSTED_PROXY_CIDR", "172.18.0.0/16")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DBMaxConns != 40 || cfg.DBMinConns != 8 || cfg.PIIKeyVersion != 2 {
		t.Fatalf("unexpected pool/pii config: max=%d min=%d pii=%d", cfg.DBMaxConns, cfg.DBMinConns, cfg.PIIKeyVersion)
	}
	if cfg.PlatformDatabaseURL == "" || cfg.S3Endpoint != "http://minio:9000" || cfg.S3Bucket != "postren-files" ||
		cfg.S3AccessKey != "minio-key" || cfg.S3SecretKey != "minio-secret" || cfg.S3Region != "ap-southeast-3" {
		t.Fatalf("unexpected platform/s3 config: %+v", cfg)
	}
	if cfg.TrustedProxyCIDR != "172.18.0.0/16" {
		t.Fatalf("TrustedProxyCIDR = %q, want 172.18.0.0/16", cfg.TrustedProxyCIDR)
	}
}

func TestLoadDefaults(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("DB_MAX_CONNS", "")
	t.Setenv("DB_MIN_CONNS", "")
	t.Setenv("PII_KEY_VERSION", "")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DBMaxConns != defaultDBMaxConns || cfg.DBMinConns != defaultDBMinConns || cfg.PIIKeyVersion != 1 {
		t.Fatalf("unexpected defaults: max=%d min=%d pii=%d", cfg.DBMaxConns, cfg.DBMinConns, cfg.PIIKeyVersion)
	}
}

func TestLoadDevelopmentSignals(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		want bool
	}{
		{name: "none", want: false},
		{name: "shadcn dev", env: map[string]string{"SHADCN_TEMPL_DEV": "true"}, want: true},
		{name: "templ dev", env: map[string]string{"TEMPL_DEV_MODE": "true"}, want: true},
		{name: "legacy alias", env: map[string]string{"GO_ENV": "development"}, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("SHADCN_TEMPL_DEV", "")
			t.Setenv("TEMPL_DEV_MODE", "")
			t.Setenv("GO_ENV", "")
			for key, value := range tt.env {
				t.Setenv(key, value)
			}
			cfg, err := Load()
			if err != nil {
				t.Fatal(err)
			}
			if cfg.Development != tt.want {
				t.Fatalf("Development = %v, want %v", cfg.Development, tt.want)
			}
		})
	}
}

func TestLoadOptionalSecretsInDevAndTest(t *testing.T) {
	for _, env := range []string{"development", "test"} {
		t.Run(env, func(t *testing.T) {
			t.Setenv("PORT", "")
			t.Setenv("APP_ENV", env)
			t.Setenv("DATABASE_URL", "")
			t.Setenv("SESSION_SECRET", "")
			t.Setenv("ENCRYPTION_KEY", "")
			t.Setenv("BLIND_INDEX_KEY", "")
			t.Setenv("TURNSTILE_SECRET_KEY", "")
			t.Setenv("WEBHOOK_MASTER_SECRET", "")
			cfg, err := Load()
			if err != nil {
				t.Fatalf("%s optional secrets must not fail startup: %v", env, err)
			}
			if cfg.DatabaseURL != "" || cfg.SessionSecret != "" {
				t.Fatal("expected empty optional values")
			}
			if cfg.ShutdownTimeout <= 0 {
				t.Fatal("ShutdownTimeout must be positive")
			}
		})
	}
}
