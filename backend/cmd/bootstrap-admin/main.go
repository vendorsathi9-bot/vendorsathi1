package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/audit"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/config"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/identity/repository"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/identity/service"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/platform/postgres"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "config error:", err.Error())
		os.Exit(1)
	}
	email := os.Getenv("SUPER_ADMIN_EMAIL")
	password := os.Getenv("SUPER_ADMIN_PASSWORD")
	name := os.Getenv("SUPER_ADMIN_NAME")
	if name == "" {
		name = "Super Admin"
	}
	if email == "" || password == "" {
		fmt.Fprintln(os.Stderr, "SUPER_ADMIN_EMAIL and SUPER_ADMIN_PASSWORD are required")
		os.Exit(2)
	}

	db, err := postgres.Open(cfg.DatabaseURL)
	if err != nil {
		fmt.Fprintln(os.Stderr, "db error:", err.Error())
		os.Exit(1)
	}
	defer db.Close()

	repo := repository.NewPostgres(db)
	svc := service.New(repo, service.NewTokenManager(cfg.JWTSigningSecret, cfg.SessionTTL), audit.Logger{DB: db}, cfg.RefreshTTL)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	user, created, err := svc.BootstrapSuperAdmin(ctx, name, email, password, "bootstrap-admin")
	if err != nil {
		fmt.Fprintln(os.Stderr, "bootstrap error:", err.Error())
		os.Exit(1)
	}
	if created {
		fmt.Println("super admin created:", user.ID)
	} else {
		fmt.Println("super admin ensured:", user.ID)
	}
}
