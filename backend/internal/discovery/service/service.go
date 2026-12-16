package service

import (
	"context"
	"net/http"
	"time"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/audit"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/discovery/domain"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/discovery/repository"
	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
)

type Service struct {
	Repo  repository.Repository
	Audit audit.Logger
}

func New(repo repository.Repository, auditLogger audit.Logger) *Service {
	return &Service{Repo: repo, Audit: auditLogger}
}

func (s *Service) DiscoverVendors(ctx context.Context, params domain.DiscoveryVendorParams) ([]domain.DiscoveryVendor, string, error) {
	if params.Limit <= 0 || params.Limit > 50 {
		params.Limit = 20
	}

	vendors, cursor, err := s.Repo.DiscoverVendors(ctx, params)
	if err != nil {
		return nil, "", err
	}

	return vendors, cursor, nil
}

func (s *Service) DiscoverProducts(ctx context.Context, params domain.DiscoveryProductParams) ([]domain.DiscoveryProduct, string, error) {
	if params.Limit <= 0 || params.Limit > 50 {
		params.Limit = 20
	}

	products, cursor, err := s.Repo.DiscoverProducts(ctx, params)
	if err != nil {
		return nil, "", err
	}

	return products, cursor, nil
}

func (s *Service) GetVendorProducts(ctx context.Context, vendorID string, categoryID string, limit int, cursor string) ([]domain.DiscoveryProduct, string, error) {
	if cursor != "" {
		if _, err := time.Parse(time.RFC3339Nano, cursor); err != nil {
			return nil, "", httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid cursor.")
		}
	}
	if limit <= 0 || limit > 50 {
		limit = 20
	}

	products, nextCursor, err := s.Repo.GetVendorProducts(ctx, vendorID, categoryID, limit, cursor)
	if err != nil {
		return nil, "", err
	}

	return products, nextCursor, nil
}
