package config

import (
	"os"
	"strings"

	"github.com/joho/godotenv"
)

// Config holds every runtime setting the server needs. Values come from the
// environment (optionally loaded from a local .env file).
type Config struct {
	Env  string // "development" or "production"
	Addr string // listen address, e.g. ":8080"
	// BaseURL is used to build absolute redirect URLs (OAuth, Stripe).
	BaseURL string

	DatabaseURL string
	DBLogMode   bool

	SessionSecret string // used to derive the session token HMAC
	CookieSecure  bool

	GitHubClientID     string
	GitHubClientSecret string
	GitHubRedirectURL  string

	StripeSecretKey     string
	StripeWebhookSecret string
	StripeCurrency      string

	SeedAdminEmail    string
	SeedAdminPassword string
	SeedAdminName     string
}

// Load reads configuration from the environment. A .env file in the working
// directory is loaded if present; real environment variables always win.
func Load() Config {
	_ = godotenv.Load()

	env := getenv("APP_ENV", "development")
	baseURL := strings.TrimRight(getenv("BASE_URL", "http://localhost:8080"), "/")

	cfg := Config{
		Env:     env,
		Addr:    getenv("ADDR", ":8080"),
		BaseURL: baseURL,

		DatabaseURL: getenv("DATABASE_URL", "postgres://petal:petal@localhost:5433/petalstudio?sslmode=disable"),
		DBLogMode:   getenvBool("DB_LOG", false),

		SessionSecret: getenv("SESSION_SECRET", "dev-insecure-session-secret-change-me"),

		GitHubClientID:     os.Getenv("GITHUB_CLIENT_ID"),
		GitHubClientSecret: os.Getenv("GITHUB_CLIENT_SECRET"),
		GitHubRedirectURL:  getenv("GITHUB_REDIRECT_URL", baseURL+"/auth/github/callback"),

		StripeSecretKey:     os.Getenv("STRIPE_SECRET_KEY"),
		StripeWebhookSecret: os.Getenv("STRIPE_WEBHOOK_SECRET"),
		StripeCurrency:      getenv("STRIPE_CURRENCY", "ron"),

		SeedAdminEmail:    getenv("SEED_ADMIN_EMAIL", "admin@petalstudio.ro"),
		SeedAdminPassword: getenv("SEED_ADMIN_PASSWORD", "admin12345"),
		SeedAdminName:     getenv("SEED_ADMIN_NAME", "Administrator PetalStudio"),
	}

	cfg.CookieSecure = getenvBool("COOKIE_SECURE", env == "production")
	return cfg
}

// IsProd reports whether the app runs in production mode.
func (c Config) IsProd() bool { return c.Env == "production" }

// OAuthEnabled reports whether GitHub OAuth credentials are configured.
func (c Config) OAuthEnabled() bool {
	return c.GitHubClientID != "" && c.GitHubClientSecret != ""
}

// StripeEnabled reports whether a Stripe secret key is configured.
func (c Config) StripeEnabled() bool { return c.StripeSecretKey != "" }

func getenv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func getenvBool(key string, fallback bool) bool {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return fallback
	}
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return fallback
	}
}
