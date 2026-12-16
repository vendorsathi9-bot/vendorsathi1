package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/payments/domain"
)

type PostgresRepository struct {
	DB *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{DB: db}
}

func (r *PostgresRepository) CreatePayment(ctx context.Context, payment *domain.Payment) error {
	const q = `
		INSERT INTO payments (id, order_id, method, provider, provider_order_reference, provider_payment_reference,
			provider_signature_verified, amount, currency, status, expires_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, ($8::numeric/100), $9, $10, $11, NOW(), NOW())
	`
	_, err := r.DB.ExecContext(ctx, q,
		payment.ID, payment.OrderID, payment.Method, payment.Provider,
		payment.ProviderOrderReference, payment.ProviderPaymentReference,
		payment.ProviderSignatureVerified, payment.Amount.Paise, payment.Currency,
		payment.Status, payment.ExpiresAt,
	)
	return err
}

func (r *PostgresRepository) GetPayment(ctx context.Context, id string) (*domain.Payment, error) {
	const q = `
		SELECT id, order_id, method, provider, provider_order_reference, provider_payment_reference,
			provider_signature_verified, (amount*100)::bigint, currency, status, verified_at, expires_at, created_at, updated_at
		FROM payments WHERE id = $1
	`
	var p domain.Payment
	var amt int64
	err := r.DB.QueryRowContext(ctx, q, id).Scan(
		&p.ID, &p.OrderID, &p.Method, &p.Provider, &p.ProviderOrderReference, &p.ProviderPaymentReference,
		&p.ProviderSignatureVerified, &amt, &p.Currency, &p.Status, &p.VerifiedAt, &p.ExpiresAt, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrPaymentNotFound
		}
		return nil, err
	}
	p.Amount = domain.NewMoney(amt)
	return &p, nil
}

func (r *PostgresRepository) GetPaymentByOrderID(ctx context.Context, orderID string) (*domain.Payment, error) {
	const q = `
		SELECT id, order_id, method, provider, provider_order_reference, provider_payment_reference,
			provider_signature_verified, (amount*100)::bigint, currency, status, verified_at, expires_at, created_at, updated_at
		FROM payments WHERE order_id = $1 ORDER BY created_at DESC LIMIT 1
	`
	var p domain.Payment
	var amt int64
	err := r.DB.QueryRowContext(ctx, q, orderID).Scan(
		&p.ID, &p.OrderID, &p.Method, &p.Provider, &p.ProviderOrderReference, &p.ProviderPaymentReference,
		&p.ProviderSignatureVerified, &amt, &p.Currency, &p.Status, &p.VerifiedAt, &p.ExpiresAt, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrPaymentNotFound
		}
		return nil, err
	}
	p.Amount = domain.NewMoney(amt)
	return &p, nil
}

func (r *PostgresRepository) GetPaymentByProviderOrderID(ctx context.Context, providerOrderID string) (*domain.Payment, error) {
	const q = `
		SELECT id, order_id, method, provider, provider_order_reference, provider_payment_reference,
			provider_signature_verified, (amount*100)::bigint, currency, status, verified_at, expires_at, created_at, updated_at
		FROM payments WHERE provider_order_reference = $1 ORDER BY created_at DESC LIMIT 1
	`
	var p domain.Payment
	var amt int64
	err := r.DB.QueryRowContext(ctx, q, providerOrderID).Scan(
		&p.ID, &p.OrderID, &p.Method, &p.Provider, &p.ProviderOrderReference, &p.ProviderPaymentReference,
		&p.ProviderSignatureVerified, &amt, &p.Currency, &p.Status, &p.VerifiedAt, &p.ExpiresAt, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrPaymentNotFound
		}
		return nil, err
	}
	p.Amount = domain.NewMoney(amt)
	return &p, nil
}

func (r *PostgresRepository) UpdatePaymentStatus(ctx context.Context, id, status string, verifiedAt *time.Time) error {
	const q = `UPDATE payments SET status = $2, verified_at = $3, updated_at = NOW() WHERE id = $1`
	_, err := r.DB.ExecContext(ctx, q, id, status, verifiedAt)
	return err
}

func (r *PostgresRepository) UpdatePaymentProviderRefs(ctx context.Context, id string, providerOrderRef, providerPaymentRef *string) error {
	const q = `UPDATE payments SET provider_order_reference = COALESCE($2, provider_order_reference), provider_payment_reference = COALESCE($3, provider_payment_reference), updated_at = NOW() WHERE id = $1`
	_, err := r.DB.ExecContext(ctx, q, id, providerOrderRef, providerPaymentRef)
	return err
}

func (r *PostgresRepository) UpdatePaymentVerified(ctx context.Context, id string) error {
	const q = `UPDATE payments SET provider_signature_verified = true, updated_at = NOW() WHERE id = $1`
	_, err := r.DB.ExecContext(ctx, q, id)
	return err
}

func (r *PostgresRepository) CreateWebhookEvent(ctx context.Context, event *domain.WebhookEvent) error {
	const q = `
		INSERT INTO payment_webhook_events (id, provider, provider_event_id, event_type, signature_valid,
			processing_status, payment_id, received_at, processed_at, failure_code, payload_redacted)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		ON CONFLICT (provider_event_id) DO NOTHING
	`
	_, err := r.DB.ExecContext(ctx, q,
		event.ID, event.Provider, event.ProviderEventID, event.EventType,
		event.SignatureValid, event.ProcessingStatus, event.PaymentID,
		event.ReceivedAt, event.ProcessedAt, event.FailureCode, event.PayloadRedacted,
	)
	return err
}

func (r *PostgresRepository) GetWebhookEvent(ctx context.Context, providerEventID string) (*domain.WebhookEvent, error) {
	const q = `
		SELECT id, provider, provider_event_id, event_type, signature_valid, processing_status, payment_id,
			received_at, processed_at, failure_code, payload_redacted
		FROM payment_webhook_events WHERE provider_event_id = $1
	`
	var e domain.WebhookEvent
	err := r.DB.QueryRowContext(ctx, q, providerEventID).Scan(
		&e.ID, &e.Provider, &e.ProviderEventID, &e.EventType, &e.SignatureValid,
		&e.ProcessingStatus, &e.PaymentID, &e.ReceivedAt, &e.ProcessedAt,
		&e.FailureCode, &e.PayloadRedacted,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("webhook event not found")
		}
		return nil, err
	}
	return &e, nil
}

func (r *PostgresRepository) UpdateWebhookEventStatus(ctx context.Context, id, status string) error {
	const q = `UPDATE payment_webhook_events SET processing_status = $2, processed_at = NOW() WHERE id = $1`
	_, err := r.DB.ExecContext(ctx, q, id, status)
	return err
}
