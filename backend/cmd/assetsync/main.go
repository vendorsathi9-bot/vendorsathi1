// Command assetsync validates the checked-in supplied-asset manifest and
// publishes approved assets to the public product bucket with metadata in
// PostgreSQL. It never runs automatically and never starts without real
// Supabase Storage configuration.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/assets"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/config"
	onboardingstorage "github.com/vendorsaathi/vendorsaathi/backend/internal/onboarding/storage"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/platform/postgres"
)

func main() {
	repoRoot := flag.String("repo", "..", "repository root (relative to backend/)")
	manifestName := flag.String("manifest", "assets-manifest.json", "manifest filename under repository root")
	dryRun := flag.Bool("dry-run", false, "validate files only; no uploads and no database writes")
	flag.Parse()

	m, err := assets.LoadManifest(filepath.Join(*repoRoot, *manifestName))
	if err != nil {
		log.Fatalf("manifest: %v", err)
	}
	var totalBytes int
	for _, a := range m.Assets {
		content, err := assets.LoadAssetFile(*repoRoot, m, a)
		if err != nil {
			log.Fatalf("validate: %v", err)
		}
		totalBytes += len(content)
	}
	fmt.Printf("validated %d assets (%d bytes)\n", len(m.Assets), totalBytes)
	if *dryRun {
		fmt.Println("dry-run: no uploads and no database writes")
		return
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	if !cfg.ProductStorageEnabled() {
		fmt.Fprintln(os.Stderr, "product image storage is not configured; refusing to upload")
		os.Exit(1)
	}
	if cfg.SupabaseProductBucket == cfg.SupabaseAgentBucket {
		fmt.Fprintln(os.Stderr, "product bucket must be separate from the private agent bucket")
		os.Exit(1)
	}

	db, err := postgres.Open(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	store := onboardingstorage.NewSupabase(cfg.SupabaseURL, cfg.SupabaseServiceKey, cfg.SupabaseProductBucket)
	result, err := assets.Sync(ctx, *repoRoot, cfg.SupabaseProductBucket, m, store, assets.NewPostgres(db))
	if err != nil {
		log.Fatalf("asset sync stopped: %v", err)
	}
	fmt.Printf("uploaded and recorded %d/%d assets to bucket %q\n", result.Uploaded, len(m.Assets), cfg.SupabaseProductBucket)
}
