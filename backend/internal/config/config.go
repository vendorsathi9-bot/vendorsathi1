package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	AppEnv                string
	Port                  string
	DatabaseURL           string
	DBMaxConns            int
	DBConnMaxLifetime     time.Duration
	DBQueryTimeout        time.Duration
	JWTSigningSecret      string
	CORSAllowedOrigins    []string
	LogLevel              string
	SessionTTL            time.Duration
	RefreshTTL            time.Duration
	SupabaseURL           string
	SupabaseServiceKey    string
	SupabaseAgentBucket   string
	SupabaseProductBucket string
	OSRMBaseURL           string
	OSRMProfile           string
	OSRMRequestTimeout    time.Duration
	OSRMMaxRetries        int
	RazorpayKeyID         string
	RazorpayKeySecret     string
	RazorpayWebhookSecret string
	RazorpayMode          string // test, live
	OpenWeatherAPIKey     string
	OpenWeatherBaseURL    string
	OpenWeatherCacheTTL   time.Duration
}

const (
	defaultPort       = "8080"
	defaultLogLevel   = "info"
	defaultSessionTTL = 15 * time.Minute
	defaultRefreshTTL = 7 * 24 * time.Hour
)

func Load() (Config, error) {
	appEnv := strings.ToLower(strings.TrimSpace(getenvFirst("development", "APP_ENV")))
	if appEnv == "" {
		appEnv = "development"
	}
	switch appEnv {
	case "development", "test", "demo", "production":
	default:
		return Config{}, fmt.Errorf("APP_ENV must be development, test, demo, or production")
	}

	port := strings.TrimSpace(os.Getenv("APP_PORT"))
	if port == "" {
		port = strings.TrimSpace(os.Getenv("PORT"))
	}
	if port == "" {
		port = defaultPort
	}
	if _, err := strconv.Atoi(port); err != nil {
		return Config{}, fmt.Errorf("APP_PORT must be a number")
	}

	dbURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dbURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}
	// Normalize accidental surrounding quotes from env files.
	if len(dbURL) >= 2 && dbURL[0] == '"' && dbURL[len(dbURL)-1] == '"' {
		dbURL = strings.TrimSpace(dbURL[1 : len(dbURL)-1])
	}
	parsed, err := url.Parse(dbURL)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is invalid")
	}
	switch strings.ToLower(parsed.Scheme) {
	case "postgres", "postgresql":
	default:
		return Config{}, fmt.Errorf("DATABASE_URL must be a PostgreSQL URL")
	}
	host := strings.ToLower(parsed.Hostname())
	isLocalHost := host == "localhost" || host == "127.0.0.1" || host == "::1" || host == "postgres"
	if isLocalHost && strings.TrimSpace(os.Getenv("ALLOW_LOCAL_DATABASE")) != "true" {
		return Config{}, fmt.Errorf("DATABASE_URL must point to the configured Supabase PostgreSQL database (local PostgreSQL is disabled for VendorSaathi; set ALLOW_LOCAL_DATABASE=true only for explicit local integration tests)")
	}
	q := parsed.Query()
	if !isLocalHost && q.Get("sslmode") == "" {
		q.Set("sslmode", "require")
		parsed.RawQuery = q.Encode()
		dbURL = parsed.String()
	}

	jwtSecret := strings.TrimSpace(os.Getenv("JWT_SIGNING_SECRET"))
	if len(jwtSecret) < 32 {
		return Config{}, fmt.Errorf("JWT_SIGNING_SECRET must be at least 32 characters")
	}

	origins := parseCSV(getenvFirst("", "CORS_ALLOWED_ORIGINS", "APP_ALLOWED_ORIGINS"))
	if len(origins) == 0 {
		origins = []string{"http://localhost:5173", "http://localhost:3000"}
	}

	logLevel := strings.ToLower(strings.TrimSpace(getenvFirst(defaultLogLevel, "LOG_LEVEL")))
	switch logLevel {
	case "debug", "info", "warn", "error":
	default:
		return Config{}, fmt.Errorf("LOG_LEVEL must be debug, info, warn, or error")
	}

	sessionTTL, err := parseDurationEnv("SESSION_TTL", defaultSessionTTL)
	if err != nil {
		return Config{}, err
	}
	refreshTTL, err := parseDurationEnv("REFRESH_TTL", defaultRefreshTTL)
	if err != nil {
		return Config{}, err
	}
	if sessionTTL <= 0 || refreshTTL <= 0 || refreshTTL <= sessionTTL {
		return Config{}, fmt.Errorf("REFRESH_TTL must be greater than SESSION_TTL")
	}

	dbMaxConns := 10
	if raw := strings.TrimSpace(os.Getenv("DB_MAX_CONNS")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > 100 {
			return Config{}, fmt.Errorf("DB_MAX_CONNS must be 1 to 100")
		}
		dbMaxConns = n
	}
	dbConnMaxLifetime := 30 * time.Minute
	if raw := strings.TrimSpace(os.Getenv("DB_CONN_MAX_LIFETIME")); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil || d <= 0 {
			return Config{}, fmt.Errorf("DB_CONN_MAX_LIFETIME must be a valid duration")
		}
		dbConnMaxLifetime = d
	}
	dbQueryTimeout := 10 * time.Second
	if raw := strings.TrimSpace(os.Getenv("DB_QUERY_TIMEOUT")); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil || d <= 0 {
			return Config{}, fmt.Errorf("DB_QUERY_TIMEOUT must be a valid duration")
		}
		dbQueryTimeout = d
	}

	osrmTimeout := 1500 * time.Millisecond
	if raw := strings.TrimSpace(os.Getenv("OSRM_REQUEST_TIMEOUT_MS")); raw != "" {
		ms, err := strconv.Atoi(raw)
		if err != nil || ms < 200 || ms > 10000 {
			return Config{}, fmt.Errorf("OSRM_REQUEST_TIMEOUT_MS must be 200 to 10000")
		}
		osrmTimeout = time.Duration(ms) * time.Millisecond
	}
	osrmRetries := 1
	if raw := strings.TrimSpace(os.Getenv("OSRM_MAX_RETRIES")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 || n > 3 {
			return Config{}, fmt.Errorf("OSRM_MAX_RETRIES must be 0 to 3")
		}
		osrmRetries = n
	}

	razorpayKeyID := strings.TrimSpace(os.Getenv("RAZORPAY_KEY_ID"))
	razorpayKeySecret := strings.TrimSpace(os.Getenv("RAZORPAY_KEY_SECRET"))
	razorpayWebhookSecret := strings.TrimSpace(os.Getenv("RAZORPAY_WEBHOOK_SECRET"))
	razorpayMode := strings.ToLower(strings.TrimSpace(getenvFirst("test", "RAZORPAY_MODE")))
	if razorpayMode != "test" && razorpayMode != "live" {
		return Config{}, fmt.Errorf("RAZORPAY_MODE must be test or live")
	}
	if razorpayMode == "live" {
		return Config{}, fmt.Errorf("RAZORPAY_MODE=live is not enabled in this build")
	}
	if (razorpayKeyID != "" || razorpayKeySecret != "" || razorpayWebhookSecret != "") && (razorpayKeyID == "" || razorpayKeySecret == "" || razorpayWebhookSecret == "") {
		return Config{}, fmt.Errorf("RAZORPAY_KEY_ID, RAZORPAY_KEY_SECRET and RAZORPAY_WEBHOOK_SECRET must all be set for Razorpay mode")
	}

	weatherTTL := 10 * time.Minute
	if raw := strings.TrimSpace(os.Getenv("OPENWEATHER_CACHE_TTL_SECONDS")); raw != "" {
		seconds, err := strconv.Atoi(raw)
		if err != nil || seconds < 60 || seconds > 3600 {
			return Config{}, fmt.Errorf("OPENWEATHER_CACHE_TTL_SECONDS must be 60 to 3600")
		}
		weatherTTL = time.Duration(seconds) * time.Second
	}

	supabaseURL := strings.TrimSuffix(strings.TrimRight(strings.TrimSpace(os.Getenv("SUPABASE_URL")), "/"), "/rest/v1")
	supabaseServiceKey := strings.TrimSpace(os.Getenv("SUPABASE_SERVICE_ROLE_KEY"))
	if supabaseURL == "" || supabaseServiceKey == "" {
		return Config{}, fmt.Errorf("SUPABASE_URL and SUPABASE_SERVICE_ROLE_KEY are required")
	}

	return Config{
		AppEnv:                appEnv,
		Port:                  port,
		DatabaseURL:           dbURL,
		DBMaxConns:            dbMaxConns,
		DBConnMaxLifetime:     dbConnMaxLifetime,
		DBQueryTimeout:        dbQueryTimeout,
		JWTSigningSecret:      jwtSecret,
		CORSAllowedOrigins:    origins,
		LogLevel:              logLevel,
		SessionTTL:            sessionTTL,
		RefreshTTL:            refreshTTL,
		SupabaseURL:           supabaseURL,
		SupabaseServiceKey:    supabaseServiceKey,
		SupabaseAgentBucket:   strings.TrimSpace(getenvFirst("agent-licences-private", "SUPABASE_STORAGE_AGENT_BUCKET")),
		SupabaseProductBucket: strings.TrimSpace(getenvFirst("product-images", "SUPABASE_STORAGE_PRODUCT_BUCKET")),
		OSRMBaseURL:           strings.TrimRight(strings.TrimSpace(os.Getenv("OSRM_BASE_URL")), "/"),
		OSRMProfile:           strings.TrimSpace(getenvFirst("driving", "OSRM_PROFILE")),
		OSRMRequestTimeout:    osrmTimeout,
		OSRMMaxRetries:        osrmRetries,
		RazorpayKeyID:         razorpayKeyID,
		RazorpayKeySecret:     razorpayKeySecret,
		RazorpayWebhookSecret: razorpayWebhookSecret,
		RazorpayMode:          razorpayMode,
		OpenWeatherAPIKey:     strings.TrimSpace(os.Getenv("OPENWEATHER_API_KEY")),
		OpenWeatherBaseURL:    strings.TrimSpace(getenvFirst("https://api.openweathermap.org/data/2.5", "OPENWEATHER_BASE_URL")),
		OpenWeatherCacheTTL:   weatherTTL,
	}, nil
}

// AgentStorageEnabled is intentionally fail-closed: without both the project
// URL and a server-side service key the backend must not accept licence uploads.
func (c Config) AgentStorageEnabled() bool {
	return c.SupabaseURL != "" && c.SupabaseServiceKey != "" && c.SupabaseAgentBucket != ""
}

// ProductStorageEnabled is also fail-closed. Product images go to a separate
// bucket from private licence documents.
func (c Config) ProductStorageEnabled() bool {
	return c.SupabaseURL != "" && c.SupabaseServiceKey != "" && c.SupabaseProductBucket != ""
}

// RazorpayEnabled returns true only when Razorpay Test Mode is fully configured.
func (c Config) RazorpayEnabled() bool {
	return c.RazorpayKeyID != "" && c.RazorpayKeySecret != "" && c.RazorpayWebhookSecret != "" && c.RazorpayMode == "test"
}

// RazorpayBaseURL is the API base for the configured mode. Only test mode is
// supported by this build; live mode is rejected by RazorpayEnabled.
func (c Config) RazorpayBaseURL() string {
	return "https://api.razorpay.com/v1"
}

func getenvFirst(def string, keys ...string) string {
	for _, k := range keys {
		if v, ok := os.LookupEnv(k); ok && strings.TrimSpace(v) != "" {
			return v
		}
	}
	return def
}

func parseCSV(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	seen := map[string]struct{}{}
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if _, ok := seen[p]; ok {
			continue
		}
		seen[p] = struct{}{}
		out = append(out, p)
	}
	return out
}

func parseDurationEnv(key string, def time.Duration) (time.Duration, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return def, nil
	}
	if d, err := time.ParseDuration(raw); err == nil {
		return d, nil
	}
	if secs, err := strconv.Atoi(raw); err == nil && secs > 0 {
		return time.Duration(secs) * time.Second, nil
	}
	return 0, fmt.Errorf("%s must be a duration (e.g. 15m) or positive seconds", key)
}
