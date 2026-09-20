package config

import (
	"fmt"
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
	APIKeySecret    string `mapstructure:"API_KEY_SECRET"`
	EncryptionKey   string `mapstructure:"ENCRYPTION_KEY"`
	DemoPublicKey   string `mapstructure:"DEMO_PUBLIC_KEY"`
	DemoSecretKey   string `mapstructure:"DEMO_SECRET_KEY"`

	// Org the demo API keys are issued against, plus a console login seeded into
	// that same org so demo runs are visible in the dashboard. Development only.
	DemoOrgID        string `mapstructure:"DEMO_ORG_ID"`
	DemoUserEmail    string `mapstructure:"DEMO_USER_EMAIL"`
	DemoUserPassword string `mapstructure:"DEMO_USER_PASSWORD"`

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

	// Read from .env file if present
	v.SetConfigFile(".env")
	v.SetConfigType("env")
	_ = v.ReadInConfig() // ok if file doesn't exist

	// Override with actual env vars
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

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
	if c.JWTSecret == "" {
		c.JWTSecret = "changeme-jwt-secret-for-development-only"
	}
	if c.WebhookSecret == "" {
		c.WebhookSecret = "changeme-webhook-secret"
	}
	if c.APIKeySecret == "" {
		c.APIKeySecret = "changeme-apikey-secret"
	}
	return nil
}

func (c *Config) IsDevelopment() bool {
	return c.Environment == "development"
}

func (c *Config) IsProduction() bool {
	return c.Environment == "production"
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
