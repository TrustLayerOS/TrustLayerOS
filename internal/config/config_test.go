package config

import (
	"strings"
	"testing"
)

func TestLoadReadsProductionEnvironment(t *testing.T) {
	t.Setenv("ENVIRONMENT", "production")
	t.Setenv("JWT_SECRET", "production-jwt-secret-value-at-least-32-chars")
	t.Setenv("WEBHOOK_SECRET", "production-webhook-secret-value-32-chars")
	t.Setenv("API_KEY_SECRET", "production-api-key-secret-value-32-chars")
	t.Setenv("ENCRYPTION_KEY", "production-encryption-key-value-32-chars")
	t.Setenv("TRUSTLAYER_ML_TOKEN", "production-ml-token-value-at-least-32-chars")
	t.Setenv("CORS_ORIGINS", "https://admin.example.com")
	t.Setenv("TRUSTLAYER_PLATFORM_ADMINS", "admin@example.com")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("load production environment: %v", err)
	}
	if cfg.Environment != "production" {
		t.Fatalf("expected production environment, got %q", cfg.Environment)
	}
	if cfg.JWTSecret != "production-jwt-secret-value-at-least-32-chars" {
		t.Fatal("expected JWT secret from environment")
	}
	if cfg.CorsOrigins != "https://admin.example.com" {
		t.Fatalf("expected CORS origins from environment, got %q", cfg.CorsOrigins)
	}
	if cfg.PlatformAdmins != "admin@example.com" {
		t.Fatalf("expected platform admins from environment, got %q", cfg.PlatformAdmins)
	}
}

func TestValidateProductionRejectsChangeme(t *testing.T) {
	cfg := &Config{
		Environment:   "production",
		JWTSecret:     "changeme-jwt-secret-for-development-only",
		WebhookSecret: "a-strong-webhook-secret-32chars!!",
		APIKeySecret:  "a-strong-apikey-secret-32chars!!!",
		EncryptionKey: "a-strong-encryption-key-32chars!",
		MLToken:       "a-strong-ml-token-secret-value-32chars!",
		CorsOrigins:   "https://app.example.com",
	}
	err := cfg.validate()
	if err == nil || !strings.Contains(err.Error(), "JWT_SECRET") {
		t.Fatalf("expected JWT_SECRET placeholder error, got %v", err)
	}
}

func TestValidateProductionRejectsShortSecret(t *testing.T) {
	cfg := &Config{
		Environment:   "production",
		JWTSecret:     "short",
		WebhookSecret: "a-strong-webhook-secret-32chars!!",
		APIKeySecret:  "a-strong-apikey-secret-32chars!!!",
		EncryptionKey: "a-strong-encryption-key-32chars!",
		MLToken:       "a-strong-ml-token-secret-value-32chars!",
		CorsOrigins:   "https://app.example.com",
	}
	if err := cfg.validate(); err == nil {
		t.Fatal("expected short secret rejection")
	}
}

func TestValidateProductionRequiresCORS(t *testing.T) {
	cfg := &Config{
		Environment:   "production",
		JWTSecret:     "a-strong-jwt-secret-value-32chars!",
		WebhookSecret: "a-strong-webhook-secret-32chars!!",
		APIKeySecret:  "a-strong-apikey-secret-32chars!!!",
		EncryptionKey: "a-strong-encryption-key-32chars!",
		MLToken:       "a-strong-ml-token-secret-value-32chars!",
	}
	err := cfg.validate()
	if err == nil || !strings.Contains(err.Error(), "CORS_ORIGINS") {
		t.Fatalf("expected CORS_ORIGINS error, got %v", err)
	}
}

func TestValidateProductionRejectsStarCORS(t *testing.T) {
	cfg := &Config{
		Environment:   "production",
		JWTSecret:     "a-strong-jwt-secret-value-32chars!",
		WebhookSecret: "a-strong-webhook-secret-32chars!!",
		APIKeySecret:  "a-strong-apikey-secret-32chars!!!",
		EncryptionKey: "a-strong-encryption-key-32chars!",
		MLToken:       "a-strong-ml-token-secret-value-32chars!",
		CorsOrigins:   "*",
	}
	err := cfg.validate()
	if err == nil || !strings.Contains(err.Error(), "*") {
		t.Fatalf("expected star CORS rejection, got %v", err)
	}
}

func TestValidateProductionRejectsDemoFlag(t *testing.T) {
	cfg := &Config{
		Environment:   "production",
		JWTSecret:     "a-strong-jwt-secret-value-32chars!",
		WebhookSecret: "a-strong-webhook-secret-32chars!!",
		APIKeySecret:  "a-strong-apikey-secret-32chars!!!",
		EncryptionKey: "a-strong-encryption-key-32chars!",
		MLToken:       "a-strong-ml-token-secret-value-32chars!",
		CorsOrigins:   "https://app.example.com",
		EnableDemo:    true,
	}
	err := cfg.validate()
	if err == nil || !strings.Contains(err.Error(), "TRUSTLAYER_ENABLE_DEMO") {
		t.Fatalf("expected demo flag rejection, got %v", err)
	}
}

func TestValidateProductionOK(t *testing.T) {
	cfg := &Config{
		Environment:   "production",
		JWTSecret:     "a-strong-jwt-secret-value-32chars!",
		WebhookSecret: "a-strong-webhook-secret-32chars!!",
		APIKeySecret:  "a-strong-apikey-secret-32chars!!!",
		EncryptionKey: "a-strong-encryption-key-32chars!",
		MLToken:       "a-strong-ml-token-secret-value-32chars!",
		CorsOrigins:   "https://app.example.com,https://admin.example.com",
	}
	if err := cfg.validate(); err != nil {
		t.Fatal(err)
	}
}

func TestValidateProductionRequiresMLToken(t *testing.T) {
	cfg := &Config{
		Environment:   "production",
		JWTSecret:     "a-strong-jwt-secret-value-32chars!",
		WebhookSecret: "a-strong-webhook-secret-32chars!!",
		APIKeySecret:  "a-strong-apikey-secret-32chars!!!",
		EncryptionKey: "a-strong-encryption-key-32chars!",
		CorsOrigins:   "https://app.example.com",
	}
	err := cfg.validate()
	if err == nil || !strings.Contains(err.Error(), "TRUSTLAYER_ML_TOKEN") {
		t.Fatalf("expected ML token error, got %v", err)
	}
}

func TestDemoSurfacesNeverInProduction(t *testing.T) {
	cfg := &Config{Environment: "production", EnableDemo: true}
	if cfg.DemoSurfacesEnabled() {
		t.Fatal("demo surfaces must never enable in production")
	}
}

func TestDevelopmentAllowsDefaults(t *testing.T) {
	cfg := &Config{Environment: "development"}
	if err := cfg.validate(); err != nil {
		t.Fatal(err)
	}
	if cfg.JWTSecret == "" {
		t.Fatal("expected development default JWT secret")
	}
	origins := cfg.CorsOriginList()
	if len(origins) == 0 {
		t.Fatal("expected localhost CORS defaults in development")
	}
}
