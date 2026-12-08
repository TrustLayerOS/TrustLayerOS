package config

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	// Server
	Port        string `mapstructure:"PORT"`
	Environment string `mapstructure:"ENVIRONMENT"`

	// Database
	DatabaseURL string `mapstructure:"DATABASE_URL"`

	// Redis
	RedisURL string `mapstructure:"REDIS_URL"`

	// Security
	JWTSecret     string `mapstructure:"JWT_SECRET"`
	WebhookSecret string `mapstructure:"WEBHOOK_SECRET"`
	APIKeySecret  string `mapstructure:"API_KEY_SECRET"`
	EncryptionKey string `mapstructure:"ENCRYPTION_KEY"`
	DemoPublicKey string `mapstructure:"DEMO_PUBLIC_KEY"`
	DemoSecretKey string `mapstructure:"DEMO_SECRET_KEY"`

	// Org the demo API keys are issued against, plus a console login seeded into
	// that same org so demo runs are visible in the dashboard. Development only.
	DemoOrgID        string `mapstructure:"DEMO_ORG_ID"`
	DemoUserEmail    string `mapstructure:"DEMO_USER_EMAIL"`
	DemoUserPassword string `mapstructure:"DEMO_USER_PASSWORD"`

	// Comma-separated browser origins allowed by CORS. Empty in development
	// falls back to localhost defaults; production requires an explicit list.
	CorsOrigins string `mapstructure:"CORS_ORIGINS"`

	// When true (or ENVIRONMENT=development), the ML /demo page is served.
	// Production refuses to enable this unless TRUSTLAYER_ENABLE_DEMO=true is
	// set deliberately — prefer leaving it off.
	EnableDemo bool `mapstructure:"TRUSTLAYER_ENABLE_DEMO"`

	// Shared secret the API sends to the ML service (X-TrustLayer-ML-Token).
	MLToken string `mapstructure:"TRUSTLAYER_ML_TOKEN"`

	// ML Service
	MLServiceURL string `mapstructure:"ML_SERVICE_URL"`

	// ClickHouse (analytics)
	ClickHouseURL string `mapstructure:"CLICKHOUSE_URL"`

	// Rate limiting
	RateLimitRequests int `mapstructure:"RATE_LIMIT_REQUESTS"`
	RateLimitWindow   int `mapstructure:"RATE_LIMIT_WINDOW_SECONDS"`

	// Session TTL in hours
	SessionTTLHours int `mapstructure:"SESSION_TTL_HOURS"`

	// Event processing
	EventBatchSize   int `mapstructure:"EVENT_BATCH_SIZE"`
	EventWorkerCount int `mapstructure:"EVENT_WORKER_COUNT"`

	// SMTP / Mailpit
	SMTPHost     string `mapstructure:"SMTP_HOST"`
	SMTPPort     int    `mapstructure:"SMTP_PORT"`
	SMTPFrom     string `mapstructure:"SMTP_FROM"`
	SMTPUser     string `mapstructure:"SMTP_USER"`
	SMTPPassword string `mapstructure:"SMTP_PASSWORD"`

	// Dashboard URL (used in invitation emails)
	DashboardURL string `mapstructure:"DASHBOARD_URL"`

	// Comma-separated emails granted TrustLayer HQ (all-tenant) access.
	PlatformAdmins string `mapstructure:"TRUSTLAYER_PLATFORM_ADMINS"`
}

func Load() (*Config, error) {
	v := viper.New()

	// Set defaults
	v.SetDefault("PORT", "8080")
	v.SetDefault("ENVIRONMENT", "development")
	v.SetDefault("DATABASE_URL", "postgres://postgres:password@localhost:5432/trustlayer?sslmode=disable")
	v.SetDefault("REDIS_URL", "redis://localhost:6379")
	v.SetDefault("ML_SERVICE_URL", "http://localhost:8001")
	v.SetDefault("CLICKHOUSE_URL", "http://localhost:8123")
	v.SetDefault("RATE_LIMIT_REQUESTS", 100)
	v.SetDefault("RATE_LIMIT_WINDOW_SECONDS", 60)
	v.SetDefault("SESSION_TTL_HOURS", 24)
	v.SetDefault("EVENT_BATCH_SIZE", 100)
	v.SetDefault("EVENT_WORKER_COUNT", 4)
	v.SetDefault("SMTP_HOST", "localhost")
	v.SetDefault("SMTP_PORT", 1025)
	v.SetDefault("SMTP_FROM", "noreply@trustlayer.local")
	v.SetDefault("DASHBOARD_URL", "http://localhost:3000")
	v.SetDefault("DEMO_ORG_ID", "org_dev")
	v.SetDefault("DEMO_USER_EMAIL", "demo@trustlayer.local")
	v.SetDefault("DEMO_USER_PASSWORD", "trustlayer-demo")
	v.SetDefault("CORS_ORIGINS", "")
	v.SetDefault("TRUSTLAYER_ENABLE_DEMO", false)

	// Read from .env file if present
	v.SetConfigFile(".env")
	v.SetConfigType("env")
	_ = v.ReadInConfig() // ok if file doesn't exist

	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	for i := 0; i < reflect.TypeOf(Config{}).NumField(); i++ {
		key := reflect.TypeOf(Config{}).Field(i).Tag.Get("mapstructure")
		if key == "" {
			continue
		}
		if err := v.BindEnv(key); err != nil {
			return nil, fmt.Errorf("failed to bind %s environment variable: %w", key, err)
		}
	}
	v.AutomaticEnv()

	cfg := &Config{}
	if err := v.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	return cfg, nil
}

func (c *Config) validate() error {
	if c.IsDevelopment() {
		if c.JWTSecret == "" {
			c.JWTSecret = "changeme-jwt-secret-for-development-only"
		}
		if c.WebhookSecret == "" {
			c.WebhookSecret = "changeme-webhook-secret"
		}
		if c.APIKeySecret == "" {
			c.APIKeySecret = "changeme-apikey-secret"
		}
		if c.EncryptionKey == "" {
			c.EncryptionKey = c.APIKeySecret
		}
		return nil
	}

	// Staging and production: refuse weak / missing secrets.
	required := map[string]string{
		"JWT_SECRET":     c.JWTSecret,
		"WEBHOOK_SECRET": c.WebhookSecret,
		"API_KEY_SECRET": c.APIKeySecret,
		"ENCRYPTION_KEY": c.EncryptionKey,
	}
	for name, val := range required {
		if err := requireStrongSecret(name, val); err != nil {
			return err
		}
	}

	if c.IsProduction() {
		if err := requireStrongSecret("TRUSTLAYER_ML_TOKEN", c.MLToken); err != nil {
			return err
		}
		if len(c.CorsOriginList()) == 0 {
			return fmt.Errorf("CORS_ORIGINS must be set in production (comma-separated allowlist; * is forbidden)")
		}
		for _, o := range c.CorsOriginList() {
			if o == "*" {
				return fmt.Errorf("CORS_ORIGINS must not include * in production")
			}
		}
		if c.EnableDemo {
			return fmt.Errorf("TRUSTLAYER_ENABLE_DEMO cannot be true when ENVIRONMENT=production")
		}
	}

	return nil
}

func requireStrongSecret(name, value string) error {
	v := strings.TrimSpace(value)
	if v == "" {
		return fmt.Errorf("%s is required when ENVIRONMENT is not development", name)
	}
	lower := strings.ToLower(v)
	if strings.Contains(lower, "changeme") || strings.HasPrefix(lower, "dev-") || strings.Contains(lower, "for-development") {
		return fmt.Errorf("%s looks like a development placeholder; set a strong random secret", name)
	}
	if len(v) < 32 {
		return fmt.Errorf("%s must be at least 32 characters", name)
	}
	return nil
}

func (c *Config) IsDevelopment() bool {
	return strings.EqualFold(c.Environment, "development")
}

func (c *Config) IsProduction() bool {
	return strings.EqualFold(c.Environment, "production")
}

// DemoSurfacesEnabled reports whether well-known demo keys/users and the ML
// /demo page should be available. Never true in production.
func (c *Config) DemoSurfacesEnabled() bool {
	if c.IsProduction() {
		return false
	}
	return c.IsDevelopment() || c.EnableDemo
}

// CorsOriginList returns the browser origins allowed by CORS.
func (c *Config) CorsOriginList() []string {
	raw := strings.TrimSpace(c.CorsOrigins)
	if raw == "" {
		if c.IsDevelopment() {
			return []string{
				"http://localhost:3000",
				"http://127.0.0.1:3000",
				"http://localhost:8001",
				"http://127.0.0.1:8001",
				"http://localhost:8080",
				"http://127.0.0.1:8080",
			}
		}
		if c.DashboardURL != "" {
			return []string{strings.TrimRight(c.DashboardURL, "/")}
		}
		return nil
	}
	return SplitEmails(raw)
}

// SplitEmails parses a comma-separated email list.
func SplitEmails(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
