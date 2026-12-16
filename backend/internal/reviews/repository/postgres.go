package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/reviews/domain"
)

var (
	ErrOrderNotFound     = errors.New("order not found")
	ErrForbidden         = errors.New("review does not belong to this customer")
	ErrOrderNotEligible  = errors.New("order is not eligible for review")
	ErrProductNotInOrder = errors.New("product is not part of this order")
	ErrDuplicateReview   = errors.New("review already submitted")
	ErrReviewNotFound    = errors.New("review not found")
	ErrInvalidCursor     = errors.New("invalid review cursor")
)

type PostgresRepository struct{ DB *sql.DB }

func NewPostgres(db *sql.DB) *PostgresRepository { return &PostgresRepository{DB: db} }

const reviewSelect = `
	SELECT r.id, r.customer_user_id, u.name, r.vendor_id, v.business_name,
		r.product_id, COALESCE(p.name, ''), r.order_id, o.order_number,
		r.rating, COALESCE(r.review_text, ''), r.status, r.created_at, r.moderated_at
	FROM reviews r
	JOIN users u ON u.id = r.customer_user_id
	JOIN vendors v ON v.id = r.vendor_id
	JOIN orders o ON o.id = r.order_id
	LEFT JOIN products p ON p.id = r.product_id
`

func scanReview(scanner interface {
	Scan(dest ...any) error
}) (domain.Review, error) {
	var r domain.Review
	err := scanner.Scan(
		&r.ID, &r.CustomerUserID, &r.CustomerName, &r.VendorID, &r.VendorName,
		&r.ProductID, &r.ProductName, &r.OrderID, &r.OrderNumber,
		&r.Rating, &r.ReviewText, &r.Status, &r.CreatedAt, &r.ModeratedAt,
	)
	return r, err
}

// Create validates eligibility and inserts a review in one transaction. The
// partial unique indexes guarantee at most one vendor review and one review
// per product for an order, even under concurrent submissions.
func (r *PostgresRepository) Create(ctx context.Context, customerUserID, orderID string, req domain.CreateReviewRequest) (*domain.Review, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var orderCustomer, orderStatus, vendorID string
	err = tx.QueryRowContext(ctx, `
		SELECT customer_user_id, order_status, vendor_id
		FROM orders WHERE id = $1 FOR SHARE`, orderID).
		Scan(&orderCustomer, &orderStatus, &vendorID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrOrderNotFound
	}
	if err != nil {
		return nil, err
	}
	if orderCustomer != customerUserID {
		return nil, ErrForbidden
	}
	if orderStatus != "delivered" {
		return nil, ErrOrderNotEligible
	}

	var productID any
	if req.ProductID != "" {
		var exists bool
		if err := tx.QueryRowContext(ctx, `
			SELECT EXISTS(SELECT 1 FROM order_items WHERE order_id = $1 AND product_id = $2)`,
			orderID, req.ProductID).Scan(&exists); err != nil {
			return nil, err
		}
		if !exists {
			return nil, ErrProductNotInOrder
		}
		productID = req.ProductID
	}

	var id string
	err = tx.QueryRowContext(ctx, `
		INSERT INTO reviews (customer_user_id, vendor_id, product_id, order_id, rating, review_text, status)
		VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''), 'published')
		RETURNING id`,
		customerUserID, vendorID, productID, orderID, req.Rating, strings.TrimSpace(req.ReviewText)).Scan(&id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrDuplicateReview
		}
		return nil, err
	}

	review, err := scanReview(tx.QueryRowContext(ctx, reviewSelect+` WHERE r.id = $1`, id))
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &review, nil
}

func (r *PostgresRepository) ListForOrder(ctx context.Context, customerUserID, orderID string) ([]domain.Review, error) {
	var owner string
	if err := r.DB.QueryRowContext(ctx, `SELECT customer_user_id FROM orders WHERE id = $1`, orderID).Scan(&owner); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrOrderNotFound
		}
		return nil, err
	}
	if owner != customerUserID {
		return nil, ErrForbidden
	}
	rows, err := r.DB.QueryContext(ctx,
		reviewSelect+` WHERE r.order_id = $1 ORDER BY r.product_id NULLS FIRST, r.created_at`, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Review
	for rows.Next() {
		review, err := scanReview(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, review)
	}
	return out, rows.Err()
}

func (r *PostgresRepository) ListVendor(ctx context.Context, vendorID string, limit int, cursor string) ([]domain.Review, string, error) {
	return r.list(ctx, "r.vendor_id = $1 AND r.status = 'published'", []any{vendorID}, limit, cursor)
}

func (r *PostgresRepository) ListAll(ctx context.Context, includeRemoved bool, limit int, cursor string) ([]domain.Review, string, error) {
	where := "1=1"
	if !includeRemoved {
		where = "r.status = 'published'"
	}
	return r.list(ctx, where, nil, limit, cursor)
}

func (r *PostgresRepository) list(ctx context.Context, where string, args []any, limit int, cursor string) ([]domain.Review, string, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	argIdx := len(args) + 1
	if cursor != "" {
		ts, err := time.Parse(time.RFC3339, cursor)
		if err != nil {
			return nil, "", ErrInvalidCursor
		}
		where += fmt.Sprintf(" AND r.created_at < $%d", argIdx)
		args = append(args, ts)
		argIdx++
	}
	query := fmt.Sprintf(`%s WHERE %s ORDER BY r.created_at DESC LIMIT $%d`, reviewSelect, where, argIdx)
	args = append(args, limit+1)
	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()

	var out []domain.Review
	for rows.Next() {
		review, err := scanReview(rows)
		if err != nil {
			return nil, "", err
		}
		out = append(out, review)
	}
	if err := rows.Err(); err != nil {
		return nil, "", err
	}
	next := ""
	if len(out) > limit {
		out = out[:limit]
		next = out[len(out)-1].CreatedAt.Format(time.RFC3339)
	}
	return out, next, nil
}

func (r *PostgresRepository) VendorSummary(ctx context.Context, vendorID string) (domain.VendorReviewSummary, error) {
	var summary domain.VendorReviewSummary
	err := r.DB.QueryRowContext(ctx, `
		SELECT COUNT(*), COALESCE(AVG(rating), 0)
		FROM reviews WHERE vendor_id = $1 AND status = 'published'`, vendorID).
		Scan(&summary.ReviewCount, &summary.AverageRating)
	return summary, err
}

// Remove is a Super Admin moderation action. It is idempotent: removing an
// already-removed review reports not found rather than double-moderating.
func (r *PostgresRepository) Remove(ctx context.Context, reviewID, adminUserID, reason string) error {
	res, err := r.DB.ExecContext(ctx, `
		UPDATE reviews
		SET status = 'removed', moderated_by = $2, moderated_at = NOW(), moderation_reason = NULLIF($3, '')
		WHERE id = $1 AND status = 'published'`, reviewID, adminUserID, strings.TrimSpace(reason))
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrReviewNotFound
	}
	return nil
}

// GetByID supports returning the moderated row to an admin caller.
func (r *PostgresRepository) GetByID(ctx context.Context, reviewID string) (*domain.Review, error) {
	review, err := scanReview(r.DB.QueryRowContext(ctx, reviewSelect+` WHERE r.id = $1`, reviewID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrReviewNotFound
	}
	if err != nil {
		return nil, err
	}
	return &review, nil
}
