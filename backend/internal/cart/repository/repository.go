package repository

import (
	"context"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/cart/domain"
)

type Repository interface {
	ValidateCart(ctx context.Context, items []domain.CartItem) (domain.CartValidateResponse, error)
	GetQuote(ctx context.Context, items []domain.CartItem, fulfilmentType, customerPincode string) (domain.CartQuoteResponse, error)
}
