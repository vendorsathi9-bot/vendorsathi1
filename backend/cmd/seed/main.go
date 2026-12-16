package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/config"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/platform/postgres"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/seed"
)

func main() {
	var (
		command     = flag.String("command", "apply", "Command: apply, verify, reset, manifest, status")
		forceReset  = flag.Bool("force-reset", false, "Force reset before applying")
		skipAssets  = flag.Bool("skip-assets", false, "Skip asset uploads")
		demoEnvOnly = flag.Bool("demo-env-only", true, "Only allow in demo environment")
		datasetKey  = flag.String("dataset-key", "vendorsaathi_judge_demo", "Dataset key")
		datasetVer  = flag.Int("dataset-version", 2, "Dataset version")
		help        = flag.Bool("help", false, "Show help")
	)
	flag.Parse()

	if *help {
		fmt.Println("VendorSaathi Seed Runner")
		fmt.Println("Commands:")
		fmt.Println("  apply     - Apply the demo dataset (default)")
		fmt.Println("  verify    - Verify the demo dataset")
		fmt.Println("  reset     - Reset demo data (requires demo env)")
		fmt.Println("  manifest  - Show expected dataset manifest")
		fmt.Println("  status    - Show dataset status")
		fmt.Println()
		fmt.Println("Flags:")
		flag.PrintDefaults()
		return
	}

	cfg, err := config.Load()
	if err != nil {
		slog.Error("config_error", "error", err.Error())
		os.Exit(1)
	}

	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))

	db, err := postgres.OpenWithSettings(cfg.DatabaseURL, cfg.DBMaxConns, cfg.DBConnMaxLifetime)
	if err != nil {
		logger.Error("db_connect_error", "error", err.Error())
		os.Exit(1)
	}
	defer db.Close()

	seedCfg := seed.Config{
		DatasetKey:     *datasetKey,
		DatasetVersion: *datasetVer,
		ForceReset:     *forceReset,
		SkipAssets:     *skipAssets,
		DemoEnvOnly:    *demoEnvOnly,
	}

	runner, err := seed.NewRunner(cfg, seedCfg, db)
	if err != nil {
		logger.Error("runner_init_error", "error", err.Error())
		os.Exit(1)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-stop
		logger.Info("shutdown_signal_received")
		cancel()
	}()

	start := time.Now()
	var runErr error

	switch *command {
	case "apply":
		runErr = runner.Run(ctx)
	case "verify":
		runErr = runner.Verify(ctx)
	case "reset":
		runErr = runner.Reset(ctx)
	case "manifest":
		printManifest()
		return
	case "status":
		runErr = runner.Status(ctx)
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", *command)
		os.Exit(1)
	}

	if runErr != nil {
		logger.Error("seed_failed", "command", *command, "error", runErr.Error(), "duration", time.Since(start))
		os.Exit(1)
	}

	logger.Info("seed_completed", "command", *command, "duration", time.Since(start))
}

func printManifest() {
	fmt.Println("Dataset: vendorsaathi_judge_demo v2")
	fmt.Println()
	fmt.Println("Expected counts:")
	fmt.Println("  Super Admin: 1")
	fmt.Println("  Customers: 4")
	fmt.Println("  Vendors (approved): 2")
	fmt.Println("  Vendor applicants (pending): 1")
	fmt.Println("  Agents (approved): 2")
	fmt.Println("  Agent applicants (pending): 1")
	fmt.Println("  Categories: 8")
	fmt.Println("  Products: 26")
	fmt.Println("  Orders: 18")
	fmt.Println("  Delivery requests: 8")
	fmt.Println("  Udhaar accounts: 4")
	fmt.Println("  Reviews: 8")
	fmt.Println("  Audit events: 8")
	fmt.Println("  Assistant sessions: 3")
	fmt.Println()
	fmt.Println("Scenarios covered:")
	fmt.Println("  Customer: discovery, ordering, payment, pickup/delivery, reviews")
	fmt.Println("  Vendor: approval, catalogue, inventory, order lifecycle, reports")
	fmt.Println("  Agent: approval, availability, delivery assignment, GPS, earnings")
	fmt.Println("  Admin: overview, vendor/agent management, pricing, finance, audit")
	fmt.Println("  Finance: payments, cash handover, Udhaar, commission, payouts")
	fmt.Println("  Reviews: vendor/product reviews, moderation")
	fmt.Println("  Assistant: sessions, messages, tools, confirmations")
	fmt.Println()
	fmt.Println("External integrations:")
	fmt.Println("  Razorpay Test Mode (UPI payments)")
	fmt.Println("  OSRM (delivery distances)")
	fmt.Println("  OpenWeather (weather - if configured)")
	fmt.Println("  Groq (assistant - if configured)")
	fmt.Println("  Supabase Storage (images - if configured)")
}
