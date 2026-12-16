package config

import (
	"strings"
	"testing"
	"time"
)

func TestLoadDisabledByDefault(t *testing.T) {
	t.Setenv("ASSISTANT_ENABLED", "")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Enabled {
		t.Fatal("assistant must be disabled unless explicitly enabled")
	}
}

func TestLoadRejectsUnsafeProviderAndFallbackConfiguration(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		want string
	}{
		{
			name: "non-groq provider",
			env: map[string]string{
				"ASSISTANT_ENABLED":       "true",
				"ASSISTANT_PROVIDER":      "openai",
				"GROQ_API_KEY":            "key",
				"ASSISTANT_PRIMARY_MODEL": "model",
			},
			want: "must be 'groq'",
		},
		{
			name: "missing api key",
			env: map[string]string{
				"ASSISTANT_ENABLED":       "true",
				"ASSISTANT_PROVIDER":      "groq",
				"GROQ_API_KEY":            "",
				"ASSISTANT_PRIMARY_MODEL": "model",
			},
			want: "GROQ_API_KEY",
		},
		{
			name: "missing primary model",
			env: map[string]string{
				"ASSISTANT_ENABLED":       "true",
				"ASSISTANT_PROVIDER":      "groq",
				"GROQ_API_KEY":            "key",
				"ASSISTANT_PRIMARY_MODEL": "",
			},
			want: "ASSISTANT_PRIMARY_MODEL",
		},
		{
			name: "paid fallback requested",
			env: map[string]string{
				"ASSISTANT_ENABLED":             "true",
				"ASSISTANT_PROVIDER":            "groq",
				"GROQ_API_KEY":                  "key",
				"ASSISTANT_PRIMARY_MODEL":       "model",
				"ASSISTANT_ALLOW_PAID_FALLBACK": "true",
			},
			want: "ASSISTANT_ALLOW_PAID_FALLBACK",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			for key, value := range test.env {
				t.Setenv(key, value)
			}
			_, err := Load()
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("expected error containing %q, got %v", test.want, err)
			}
		})
	}
}

func TestLoadParsesGroqConfigurationAndDefaults(t *testing.T) {
	t.Setenv("ASSISTANT_ENABLED", "true")
	t.Setenv("ASSISTANT_PROVIDER", "groq")
	t.Setenv("GROQ_API_KEY", " secret-key ")
	t.Setenv("ASSISTANT_PRIMARY_MODEL", "primary-model")
	t.Setenv("ASSISTANT_FALLBACK_MODELS", " fallback-a, ,fallback-b ")
	t.Setenv("ASSISTANT_ALLOW_PAID_FALLBACK", "false")
	t.Setenv("ASSISTANT_MAX_INPUT_CHARS", "1200")
	t.Setenv("ASSISTANT_MAX_CONTEXT_MESSAGES", "8")
	t.Setenv("ASSISTANT_REQUEST_TIMEOUT", "12s")
	t.Setenv("ASSISTANT_CONFIRMATION_TTL", "2m")
	t.Setenv("ASSISTANT_RETENTION_DAYS", "7")
	t.Setenv("ASSISTANT_RATE_LIMIT", "11")
	t.Setenv("ASSISTANT_RATE_LIMIT_SESSION", "22")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !cfg.Enabled || cfg.Provider != "groq" || cfg.APIKey != "secret-key" {
		t.Fatalf("unexpected base config: %+v", cfg)
	}
	if cfg.PrimaryModel != "primary-model" {
		t.Fatalf("primary = %q", cfg.PrimaryModel)
	}
	if len(cfg.FallbackModels) != 2 || cfg.FallbackModels[0] != "fallback-a" || cfg.FallbackModels[1] != "fallback-b" {
		t.Fatalf("fallbacks = %#v", cfg.FallbackModels)
	}
	if cfg.AllowPaidFallback {
		t.Fatal("paid fallback must be false")
	}
	if cfg.MaxInputChars != 1200 || cfg.MaxContextMessages != 8 {
		t.Fatalf("limits = %d/%d", cfg.MaxInputChars, cfg.MaxContextMessages)
	}
	if cfg.RequestTimeout != 12*time.Second || cfg.ConfirmationTTL != 2*time.Minute {
		t.Fatalf("durations = %v/%v", cfg.RequestTimeout, cfg.ConfirmationTTL)
	}
	if cfg.RetentionDays != 7 || cfg.RateLimitPerMinute != 11 || cfg.RateLimitPerSession != 22 {
		t.Fatalf("retention/rate = %d/%d/%d", cfg.RetentionDays, cfg.RateLimitPerMinute, cfg.RateLimitPerSession)
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
}

func TestValidateRejectsIncompleteEnabledConfiguration(t *testing.T) {
	tests := []struct {
		name string
		cfg  Config
		want string
	}{
		{"disabled", Config{}, ""},
		{"provider", Config{Enabled: true, Provider: "other"}, "provider"},
		{"api key", Config{Enabled: true, Provider: "groq"}, "GROQ_API_KEY"},
		{"primary", Config{Enabled: true, Provider: "groq", APIKey: "key"}, "primary"},
		{
			"timeout",
			Config{Enabled: true, Provider: "groq", APIKey: "key", PrimaryModel: "m"},
			"timeout",
		},
		{
			"ttl",
			Config{Enabled: true, Provider: "groq", APIKey: "key", PrimaryModel: "m", RequestTimeout: time.Second},
			"TTL",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.cfg.Validate()
			if test.want == "" {
				if err != nil {
					t.Fatalf("expected valid, got %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("expected error containing %q, got %v", test.want, err)
			}
		})
	}
}
