package config

import "testing"

func TestLoadRequiresSecrets(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("JWT_SIGNING_SECRET", "")
	if _, err := Load(); err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadValid(t *testing.T) {
	t.Setenv("APP_ENV", "test")
	t.Setenv("APP_PORT", "8081")
	t.Setenv("DATABASE_URL", "postgres://user:pass@db.example.supabase.co:5432/postgres")
	t.Setenv("JWT_SIGNING_SECRET", "12345678901234567890123456789012")
	t.Setenv("SUPABASE_URL", "https://example.supabase.co")
	t.Setenv("SUPABASE_SERVICE_ROLE_KEY", "service-role-test-key")
	t.Setenv("CORS_ALLOWED_ORIGINS", "http://localhost:3000,http://localhost:5173")
	t.Setenv("LOG_LEVEL", "info")
	t.Setenv("SESSION_TTL", "15m")
	t.Setenv("REFRESH_TTL", "168h")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Port != "8081" || cfg.AppEnv != "test" {
		t.Fatalf("unexpected cfg: %+v", cfg)
	}
	if len(cfg.CORSAllowedOrigins) != 2 {
		t.Fatalf("origins: %+v", cfg.CORSAllowedOrigins)
	}
	if cfg.SupabaseServiceKey != "service-role-test-key" {
		t.Fatalf("expected service role key")
	}
}

func TestLoadRejectsLocalDatabaseByDefault(t *testing.T) {
	t.Setenv("APP_ENV", "test")
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/db?sslmode=disable")
	t.Setenv("JWT_SIGNING_SECRET", "12345678901234567890123456789012")
	t.Setenv("SUPABASE_URL", "https://example.supabase.co")
	t.Setenv("SUPABASE_SERVICE_ROLE_KEY", "service-role-test-key")
	if _, err := Load(); err == nil {
		t.Fatal("expected local DB rejection")
	}
}

func TestLoadSupabaseRESTURLUsesProjectBase(t *testing.T) {
	t.Setenv("APP_ENV", "test")
	t.Setenv("DATABASE_URL", "postgres://user:pass@db.example.supabase.co:5432/postgres")
	t.Setenv("JWT_SIGNING_SECRET", "12345678901234567890123456789012")
	t.Setenv("SUPABASE_URL", "https://example.supabase.co/rest/v1/")
	t.Setenv("SUPABASE_SERVICE_ROLE_KEY", "service-role-test-key")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SupabaseURL != "https://example.supabase.co" {
		t.Fatalf("unexpected Supabase project URL: %q", cfg.SupabaseURL)
	}
}
