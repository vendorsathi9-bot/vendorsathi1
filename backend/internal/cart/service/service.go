package service

import (
	"context"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/audit"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/cart/domain"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/cart/repository"
)

type Service struct {
	Repo  repository.Repository
	Audit audit.Logger
}

func New(repo repository.Repository, auditLogger audit.Logger) *Service {
	return &Service{Repo: repo, Audit: auditLogger}
}

func (s *Service) ValidateCart(ctx context.Context, items []domain.CartItem) (domain.CartValidateResponse, error) {
	if len(items) == 0 {
		return domain.CartValidateResponse{Valid: false, Error: "Cart cannot be empty."}, nil
	}
	quantitiesByProduct := make(map[string]int)
	for _, item := range items {
		if item.Quantity <= 0 {
			return domain.CartValidateResponse{Valid: false, Error: "Quantity must be positive."}, nil
		}
		if item.ProductID == "" || item.Quantity > 10000 {
			return domain.CartValidateResponse{Valid: false, Error: "Invalid product or quantity."}, nil
		}
		quantitiesByProduct[item.ProductID] += item.Quantity
		if quantitiesByProduct[item.ProductID] > 10000 {
			return domain.CartValidateResponse{Valid: false, Error: "Combined product quantity is too large."}, nil
		}
	}
	response, err := s.Repo.ValidateCart(ctx, items)
	if err != nil || !response.Valid {
		return response, err
	}
	availableByProduct := make(map[string]int)
	for _, snapshot := range response.Items {
		availableByProduct[snapshot.ProductID] += snapshot.Quantity
	}
	for productID, quantity := range quantitiesByProduct {
		if availableByProduct[productID] != quantity {
			return domain.CartValidateResponse{Valid: false, Error: "Cart quantities changed during validation."}, nil
		}
	}
	return response, nil
}

func (s *Service) GetQuote(ctx context.Context, items []domain.CartItem, fulfilmentType, customerPincode string) (domain.CartQuoteResponse, error) {
	if len(items) == 0 {
		return domain.CartQuoteResponse{Valid: false, Error: "Cart cannot be empty."}, nil
	}
	if fulfilmentType != "delivery" && fulfilmentType != "pickup" {
		return domain.CartQuoteResponse{Valid: false, Error: "Fulfilment type must be 'delivery' or 'pickup'."}, nil
	}
	if fulfilmentType == "delivery" && customerPincode == "" {
		return domain.CartQuoteResponse{Valid: false, Error: "Customer pincode required for delivery."}, nil
	}
	return s.Repo.GetQuote(ctx, items, fulfilmentType, customerPincode)
}
