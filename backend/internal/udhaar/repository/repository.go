package repository

import (
	"context"
	"errors"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/udhaar/domain"
)

type Repository interface {
	// Credit account
	GetCreditAccount(ctx context.Context, vendorID, customerUserID string) (*domain.CreditAccount, error)
	CreateCreditAccount(ctx context.Context, vendorID, customerUserID string, limit domain.Money) (*domain.CreditAccount, error)
	UpdateCreditAccount(ctx context.Context, vendorID, customerUserID string, limit *domain.Money, approved *bool, approvedBy *string) (*domain.CreditAccount, error)
	ListVendorCreditAccounts(ctx context.Context, vendorID string, limit int, cursor string) ([]domain.CreditAccount, string, error)
	ListCustomerCreditAccounts(ctx context.Context, customerUserID string, limit int, cursor string) ([]domain.CreditAccount, string, error)

	// Transactions
	CreateTransaction(ctx context.Context, tx *domain.CreditTransaction) error
	// ChargeCredit atomically applies a credit (charge) transaction while
	// holding the account row lock and enforcing the credit limit. It returns
	// applied=false when the idempotency key was already used.
	ChargeCredit(ctx context.Context, accountID string, tx *domain.CreditTransaction) (bool, error)
	// ApplyRepayment atomically applies a repayment transaction while holding
	// the account row lock. It returns applied=false for duplicate idempotency
	// keys.
	ApplyRepayment(ctx context.Context, accountID string, tx *domain.CreditTransaction) (bool, error)
	VendorSummary(ctx context.Context, vendorID string) (*domain.CreditSummary, error)
	ListTransactions(ctx context.Context, accountID string, limit int, cursor string) ([]domain.CreditTransaction, string, error)
	GetTransaction(ctx context.Context, id string) (*domain.CreditTransaction, error)
	GetTransactionByIdempotencyKey(ctx context.Context, accountID, key string) (*domain.CreditTransaction, error)
}

var (
	ErrCreditAccountNotFound = errors.New("credit account not found")
	ErrInsufficientCredit    = errors.New("insufficient credit limit")
	ErrRepaymentExceeds      = errors.New("repayment exceeds outstanding balance")
)

func IsCreditAccountNotFound(err error) bool {
	return errors.Is(err, ErrCreditAccountNotFound)
}
