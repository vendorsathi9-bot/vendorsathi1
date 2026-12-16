package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/audit"
	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/udhaar/domain"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/udhaar/repository"
)

type Service struct {
	Repo  repository.Repository
	Audit audit.Logger
}

func New(repo repository.Repository, auditLogger audit.Logger) *Service {
	return &Service{Repo: repo, Audit: auditLogger}
}

func (s *Service) GetCreditAccount(ctx context.Context, vendorID, customerUserID string) (*domain.CreditAccount, error) {
	acc, err := s.Repo.GetCreditAccount(ctx, vendorID, customerUserID)
	if err != nil {
		if repository.IsCreditAccountNotFound(err) {
			return nil, httpxerrors.New(http.StatusNotFound, httpxerrors.CodeNotFound, "Credit account not found")
		}
		return nil, err
	}
	return acc, nil
}

func (s *Service) CreateCreditAccount(ctx context.Context, vendorID, customerUserID string, limit domain.Money) (*domain.CreditAccount, error) {
	if limit.Paise <= 0 {
		return nil, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Credit limit must be positive")
	}

	// Check if already exists
	_, err := s.Repo.GetCreditAccount(ctx, vendorID, customerUserID)
	if err == nil {
		return nil, httpxerrors.New(http.StatusConflict, httpxerrors.Code("RESOURCE_CONFLICT"), "Credit account already exists")
	}
	if !repository.IsCreditAccountNotFound(err) {
		return nil, err
	}

	acc, err := s.Repo.CreateCreditAccount(ctx, vendorID, customerUserID, limit)
	if err != nil {
		return nil, err
	}

	_ = s.Audit.Log(ctx, &vendorID, "vendor", "udhaar.account.create", "vendor_customer_credit", &acc.ID, nil,
		map[string]any{"credit_limit": limit.String()}, "", "")

	return acc, nil
}

func (s *Service) ApproveCreditAccount(ctx context.Context, vendorID, customerUserID string, limit domain.Money, approvedBy, requestID string) (*domain.CreditAccount, error) {
	if limit.Paise <= 0 {
		return nil, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Credit limit must be positive")
	}

	acc, err := s.Repo.UpdateCreditAccount(ctx, vendorID, customerUserID, &limit, ptr(true), &approvedBy)
	if err != nil {
		if !repository.IsCreditAccountNotFound(err) {
			return nil, err
		}
		// An unapproved customer has no ledger row yet; create then approve so
		// vendors can onboard a customer directly from the Udhaar screen.
		if _, err := s.Repo.CreateCreditAccount(ctx, vendorID, customerUserID, limit); err != nil {
			return nil, err
		}
		acc, err = s.Repo.UpdateCreditAccount(ctx, vendorID, customerUserID, &limit, ptr(true), &approvedBy)
		if err != nil {
			return nil, err
		}
	}

	_ = s.Audit.Log(ctx, &approvedBy, "vendor", "udhaar.account.approve", "vendor_customer_credit", &acc.ID,
		map[string]any{"approved": false}, map[string]any{"approved": true, "credit_limit": limit.String()}, "", requestID)

	return acc, nil
}

func (s *Service) UpdateCreditLimit(ctx context.Context, vendorID, customerUserID, actorUserID string, limit domain.Money, requestID string) (*domain.CreditAccount, error) {
	if limit.Paise <= 0 {
		return nil, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Credit limit must be positive")
	}

	// Verify current outstanding doesn't exceed new limit
	acc, err := s.Repo.GetCreditAccount(ctx, vendorID, customerUserID)
	if err != nil {
		if repository.IsCreditAccountNotFound(err) {
			return nil, httpxerrors.New(http.StatusNotFound, httpxerrors.CodeNotFound, "Credit account not found")
		}
		return nil, err
	}
	if acc.OutstandingBalance.Paise > limit.Paise {
		return nil, httpxerrors.New(http.StatusBadRequest, httpxerrors.Code("UDHAAR_LIMIT_EXCEEDED"), "Outstanding balance exceeds new credit limit")
	}

	acc, err = s.Repo.UpdateCreditAccount(ctx, vendorID, customerUserID, &limit, nil, nil)
	if err != nil {
		return nil, err
	}

	_ = s.Audit.Log(ctx, &actorUserID, "vendor", "udhaar.limit.update", "vendor_customer_credit", &acc.ID,
		map[string]any{"credit_limit": acc.CreditLimit.String()}, map[string]any{"credit_limit": limit.String()}, "", requestID)

	return acc, nil
}

func (s *Service) ListVendorCreditAccounts(ctx context.Context, vendorID string, limit int, cursor string) ([]domain.CreditAccount, string, error) {
	return s.Repo.ListVendorCreditAccounts(ctx, vendorID, limit, cursor)
}

func (s *Service) ListCustomerCreditAccounts(ctx context.Context, customerUserID string, limit int, cursor string) ([]domain.CreditAccount, string, error) {
	return s.Repo.ListCustomerCreditAccounts(ctx, customerUserID, limit, cursor)
}

func (s *Service) PostOrderCredit(ctx context.Context, vendorID, customerUserID, orderID string, amount domain.Money, idempotencyKey string) error {
	if amount.Paise <= 0 {
		return httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Credit amount must be positive")
	}
	acc, err := s.Repo.GetCreditAccount(ctx, vendorID, customerUserID)
	if err != nil {
		if repository.IsCreditAccountNotFound(err) {
			return httpxerrors.New(http.StatusUnprocessableEntity, httpxerrors.Code("UDHAAR_NOT_APPROVED"), "Udhaar not approved for this vendor")
		}
		return err
	}
	if !acc.Approved {
		return httpxerrors.New(http.StatusUnprocessableEntity, httpxerrors.Code("UDHAAR_NOT_APPROVED"), "Udhaar not approved for this vendor")
	}

	tx := &domain.CreditTransaction{
		ID:              newUUID(),
		CreditAccountID: acc.ID,
		OrderID:         ptr(orderID),
		TransactionType: "credit",
		Amount:          amount,
		ActorUserID:     customerUserID,
		ReferenceType:   ptr("order"),
		ReferenceID:     ptr(orderID),
		IdempotencyKey:  idempotencyKey,
		CreatedAt:       time.Now(),
	}
	applied, err := s.Repo.ChargeCredit(ctx, acc.ID, tx)
	if err != nil {
		if errors.Is(err, repository.ErrInsufficientCredit) {
			return httpxerrors.New(http.StatusUnprocessableEntity, httpxerrors.Code("UDHAAR_LIMIT_EXCEEDED"), "Insufficient Udhaar credit limit")
		}
		return err
	}
	if !applied {
		return nil
	}

	_ = s.Audit.Log(ctx, &customerUserID, "customer", "udhaar.credit.post", "credit_transactions", &tx.ID, nil,
		map[string]any{"amount": amount.String(), "order_id": orderID}, "", "")
	return nil
}

func (s *Service) RecordRepayment(ctx context.Context, vendorID, customerUserID, actorUserID string, req domain.RepaymentRequest, idempotencyKey, requestID string) (*domain.CreditTransaction, error) {
	// Online repayments need a verified Razorpay payment before any ledger
	// credit. This manual endpoint records cash received by the vendor only.
	if req.Method == "upi" {
		return nil, httpxerrors.New(http.StatusConflict, httpxerrors.Code("UPI_REPAYMENT_UNAVAILABLE"), "Online Udhaar repayment requires verified Razorpay payment")
	}
	if req.Method != "cash" {
		return nil, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Repayment method must be cash")
	}
	if req.Amount.Paise <= 0 {
		return nil, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Repayment amount must be positive")
	}
	if strings.TrimSpace(idempotencyKey) == "" {
		return nil, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Idempotency key is required")
	}

	acc, err := s.Repo.GetCreditAccount(ctx, vendorID, customerUserID)
	if err != nil {
		if repository.IsCreditAccountNotFound(err) {
			return nil, httpxerrors.New(http.StatusNotFound, httpxerrors.CodeNotFound, "Credit account not found")
		}
		return nil, err
	}
	if !acc.Approved {
		return nil, httpxerrors.New(http.StatusBadRequest, httpxerrors.Code("UDHAAR_NOT_APPROVED"), "Udhaar not approved")
	}

	tx := &domain.CreditTransaction{
		ID:              newUUID(),
		CreditAccountID: acc.ID,
		TransactionType: "repayment",
		Amount:          req.Amount,
		ActorUserID:     actorUserID,
		ReferenceType:   ptr("repayment"),
		IdempotencyKey:  idempotencyKey,
		CreatedAt:       time.Now(),
	}
	applied, err := s.Repo.ApplyRepayment(ctx, acc.ID, tx)
	if err != nil {
		if errors.Is(err, repository.ErrRepaymentExceeds) {
			return nil, httpxerrors.New(http.StatusBadRequest, httpxerrors.Code("UDHAAR_LIMIT_EXCEEDED"), "Repayment exceeds outstanding balance")
		}
		return nil, err
	}
	if !applied {
		// Duplicate submission: return the previously recorded transaction.
		existing, err := s.Repo.GetTransactionByIdempotencyKey(ctx, acc.ID, idempotencyKey)
		if err != nil {
			return nil, err
		}
		return existing, nil
	}

	_ = s.Audit.Log(ctx, &actorUserID, "vendor", "udhaar.repayment.record", "credit_transactions", &tx.ID, nil,
		map[string]any{"amount": req.Amount.String(), "method": req.Method}, "", requestID)
	return tx, nil
}

func (s *Service) GetVendorSummary(ctx context.Context, vendorID string) (*domain.CreditSummary, error) {
	return s.Repo.VendorSummary(ctx, vendorID)
}

func newUUID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("00000000-0000-4000-8000-%012x", time.Now().UnixNano()&0xffffffffffff)
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func ptr[T any](v T) *T { return &v }
