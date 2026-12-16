package repository

import (
	"context"
	"os"
	"testing"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/discovery/domain"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/platform/postgres"
)

func TestDiscoveryQueriesAgainstSchema(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not configured")
	}
	db, err := postgres.Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	repo := NewPostgresRepository(db)
	ctx := context.Background()
	if _, _, err := repo.DiscoverVendors(ctx, domain.DiscoveryVendorParams{Limit: 20}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := repo.DiscoverProducts(ctx, domain.DiscoveryProductParams{Limit: 20}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := repo.GetVendorProducts(ctx, "00000000-0000-0000-0000-000000000000", "", 20, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.fetchVariants(ctx, "00000000-0000-0000-0000-000000000000"); err != nil {
		t.Fatal(err)
	}
}
