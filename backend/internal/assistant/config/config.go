package config

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Enabled             bool
	Provider            string
	APIKey              string
	PrimaryModel        string
	FallbackModels      []string
	AllowPaidFallback   bool
	MaxInputChars       int
	MaxContextMessages  int
	RequestTimeout      time.Duration
	ConfirmationTTL     time.Duration
	RetentionDays       int
	RateLimitPerMinute  int
	RateLimitPerSession int
}

func Load() (Config, error) {
	enabled := strings.ToLower(strings.TrimSpace(os.Getenv("ASSISTANT_ENABLED"))) == "true"
	if !enabled {
		return Config{Enabled: false}, nil
	}

	provider := strings.TrimSpace(os.Getenv("ASSISTANT_PROVIDER"))
	if provider != "groq" {
		return Config{}, errors.New("ASSISTANT_PROVIDER must be 'groq'")
	}

	apiKey := strings.TrimSpace(os.Getenv("GROQ_API_KEY"))
	if apiKey == "" {
		return Config{}, errors.New("GROQ_API_KEY is required when assistant is enabled")
	}

	primaryModel := strings.TrimSpace(os.Getenv("ASSISTANT_PRIMARY_MODEL"))
	if primaryModel == "" {
		return Config{}, errors.New("ASSISTANT_PRIMARY_MODEL is required")
	}

	fallbackRaw := strings.TrimSpace(os.Getenv("ASSISTANT_FALLBACK_MODELS"))
	var fallbackModels []string
	if fallbackRaw != "" {
		for _, m := range strings.Split(fallbackRaw, ",") {
			m = strings.TrimSpace(m)
			if m != "" {
				fallbackModels = append(fallbackModels, m)
			}
		}
	}

	allowPaidFallback := strings.ToLower(strings.TrimSpace(os.Getenv("ASSISTANT_ALLOW_PAID_FALLBACK"))) == "true"
	if allowPaidFallback {
		return Config{}, errors.New("ASSISTANT_ALLOW_PAID_FALLBACK must be false")
	}

	maxInputChars := 4000
	if v := strings.TrimSpace(os.Getenv("ASSISTANT_MAX_INPUT_CHARS")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			maxInputChars = n
		}
	}

	maxContextMessages := 20
	if v := strings.TrimSpace(os.Getenv("ASSISTANT_MAX_CONTEXT_MESSAGES")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			maxContextMessages = n
		}
	}

	requestTimeout := 30 * time.Second
	if v := strings.TrimSpace(os.Getenv("ASSISTANT_REQUEST_TIMEOUT")); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			requestTimeout = d
		}
	}

	confirmationTTL := 5 * time.Minute
	if v := strings.TrimSpace(os.Getenv("ASSISTANT_CONFIRMATION_TTL")); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			confirmationTTL = d
		}
	}

	retentionDays := 30
	if v := strings.TrimSpace(os.Getenv("ASSISTANT_RETENTION_DAYS")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			retentionDays = n
		}
	}

	rateLimitPerMinute := 20
	if v := strings.TrimSpace(os.Getenv("ASSISTANT_RATE_LIMIT")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			rateLimitPerMinute = n
		}
	}

	rateLimitPerSession := 50
	if v := strings.TrimSpace(os.Getenv("ASSISTANT_RATE_LIMIT_SESSION")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			rateLimitPerSession = n
		}
	}

	return Config{
		Enabled:             true,
		Provider:            provider,
		APIKey:              apiKey,
		PrimaryModel:        primaryModel,
		FallbackModels:      fallbackModels,
		AllowPaidFallback:   allowPaidFallback,
		MaxInputChars:       maxInputChars,
		MaxContextMessages:  maxContextMessages,
		RequestTimeout:      requestTimeout,
		ConfirmationTTL:     confirmationTTL,
		RetentionDays:       retentionDays,
		RateLimitPerMinute:  rateLimitPerMinute,
		RateLimitPerSession: rateLimitPerSession,
	}, nil
}

func (c Config) Validate() error {
	if !c.Enabled {
		return nil
	}
	if c.Provider != "groq" {
		return errors.New("provider must be groq")
	}
	if c.APIKey == "" {
		return errors.New("GROQ_API_KEY required")
	}
	if c.PrimaryModel == "" {
		return errors.New("primary model required")
	}
	if c.RequestTimeout <= 0 {
		return errors.New("request timeout must be positive")
	}
	if c.ConfirmationTTL <= 0 {
		return errors.New("confirmation TTL must be positive")
	}
	return nil
}
