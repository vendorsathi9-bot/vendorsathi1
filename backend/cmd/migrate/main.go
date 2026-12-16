package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/config"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/migrations"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/platform/postgres"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: migrate [up|status]")
		os.Exit(2)
	}
	cmd := os.Args[1]
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "config error:", err.Error())
		os.Exit(1)
	}
	db, err := postgres.OpenWithSettings(cfg.DatabaseURL, cfg.DBMaxConns, cfg.DBConnMaxLifetime)
	if err != nil {
		fmt.Fprintln(os.Stderr, "db error:", err.Error())
		os.Exit(1)
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	switch cmd {
	case "up":
		applied, err := migrations.Up(ctx, db)
		if err != nil {
			fmt.Fprintln(os.Stderr, "migration error:", err.Error())
			os.Exit(1)
		}
		if len(applied) == 0 {
			fmt.Println("no migrations to apply")
			return
		}
		for _, v := range applied {
			fmt.Println("applied", v)
		}
	case "status":
		statuses, err := migrations.Statuses(ctx, db)
		if err != nil {
			fmt.Fprintln(os.Stderr, "status error:", err.Error())
			os.Exit(1)
		}
		for _, s := range statuses {
			state := "pending"
			if s.Applied {
				state = "applied"
			}
			if s.Drift {
				state = "drift"
			}
			if s.AppliedAt != nil {
				fmt.Printf("%s\t%s\t%s\t%s\n", s.Version, state, s.Checksum, s.AppliedAt.UTC().Format(time.RFC3339))
			} else {
				fmt.Printf("%s\t%s\t%s\n", s.Version, state, s.Checksum)
			}
		}
	default:
		fmt.Fprintln(os.Stderr, "unknown command:", cmd)
		os.Exit(2)
	}
}
