package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/udhaar/domain"
)

type PostgresRepository struct {
	DB *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{DB: db}
}

func (r *PostgresRepository) GetCreditAccount(ctx context.Context, vendorID, customerUserID string) (*domain.CreditAccount, error) {
	const q = `
		SELECT id, vendor_id, customer_user_id, (credit_limit*100)::bigint, (outstanding_balance*100)::bigint, approved, approved_by, approved_at, created_at, updated_at
		FROM vendor_customer_credit WHERE vendor_id = $1 AND customer_user_id = $2
	`
	var acc domain.CreditAccount
	var limit, outstanding int64
	err := r.DB.QueryRowContext(ctx, q, vendorID, customerUserID).Scan(
		&acc.ID, &acc.VendorID, &acc.CustomerUserID, &limit, &outstanding,
		&acc.Approved, &acc.ApprovedBy, &acc.ApprovedAt, &acc.CreatedAt, &acc.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrCreditAccountNotFound
		}
		return nil, err
	}
	acc.CreditLimit = domain.NewMoney(limit)
	acc.OutstandingBalance = domain.NewMoney(outstanding)
	return &acc, nil
}

func (r *PostgresRepository) CreateCreditAccount(ctx context.Context, vendorID, customerUserID string, limit domain.Money) (*domain.CreditAccount, error) {
	const q = `
		INSERT INTO vendor_customer_credit (vendor_id, customer_user_id, credit_limit, outstanding_balance, approved)
		VALUES ($1, $2, ($3::numeric/100), 0, false)
		RETURNING id, vendor_id, customer_user_id, (credit_limit*100)::bigint, (outstanding_balance*100)::bigint, approved, approved_by, approved_at, created_at, updated_at
	`
	var acc domain.CreditAccount
	var lim, out int64
	err := r.DB.QueryRowContext(ctx, q, vendorID, customerUserID, limit.Paise).Scan(
		&acc.ID, &acc.VendorID, &acc.CustomerUserID, &lim, &out,
		&acc.Approved, &acc.ApprovedBy, &acc.ApprovedAt, &acc.CreatedAt, &acc.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	acc.CreditLimit = domain.NewMoney(lim)
	acc.OutstandingBalance = domain.NewMoney(out)
	return &acc, nil
}

func (r *PostgresRepository) UpdateCreditAccount(ctx context.Context, vendorID, customerUserID string, limit *domain.Money, approved *bool, approvedBy *string) (*domain.CreditAccount, error) {
	setClauses := []string{"updated_at = NOW()"}
	args := []any{vendorID, customerUserID}
	argIdx := 3

	if limit != nil {
		setClauses = append(setClauses, fmt.Sprintf("credit_limit = ($%d::numeric/100)", argIdx))
		args = append(args, limit.Paise)
		argIdx++
	}
	if approved != nil {
		setClauses = append(setClauses, fmt.Sprintf("approved = $%d", argIdx))
		args = append(args, *approved)
		argIdx++
		if *approved {
			setClauses = append(setClauses, fmt.Sprintf("approved_by = $%d, approved_at = NOW()", argIdx))
			args = append(args, *approvedBy)
			argIdx++
		}
	}

	query := fmt.Sprintf(`
		UPDATE vendor_customer_credit SET %s
		WHERE vendor_id = $1 AND customer_user_id = $2
		RETURNING id, vendor_id, customer_user_id, (credit_limit*100)::bigint, (outstanding_balance*100)::bigint, approved, approved_by, approved_at, created_at, updated_at
	`, strings.Join(setClauses, ", "))

	var acc domain.CreditAccount
	var lim, out int64
	err := r.DB.QueryRowContext(ctx, query, args...).Scan(
		&acc.ID, &acc.VendorID, &acc.CustomerUserID, &lim, &out,
		&acc.Approved, &acc.ApprovedBy, &acc.ApprovedAt, &acc.CreatedAt, &acc.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrCreditAccountNotFound
		}
		return nil, err
	}
	acc.CreditLimit = domain.NewMoney(lim)
	acc.OutstandingBalance = domain.NewMoney(out)
	return &acc, nil
}

func (r *PostgresRepository) ListVendorCreditAccounts(ctx context.Context, vendorID string, limit int, cursor string) ([]domain.CreditAccount, string, error) {
	where := []string{"vendor_id = $1"}
	args := []any{vendorID}
	argIdx := 2

	if cursor != "" {
		where = append(where, fmt.Sprintf("created_at < $%d", argIdx))
		args = append(args, cursor)
		argIdx++
	}

	whereClause := strings.Join(where, " AND ")
	query := fmt.Sprintf(`
		SELECT id, vendor_id, customer_user_id, (credit_limit*100)::bigint, (outstanding_balance*100)::bigint, approved, approved_by, approved_at, created_at, updated_at
		FROM vendor_customer_credit
		WHERE %s
		ORDER BY created_at DESC
		LIMIT $%d
	`, whereClause, argIdx)

	if limit <= 0 || limit > 50 {
		limit = 20
	}
	args = append(args, limit)

	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()

	accounts, err := r.scanAccounts(rows)
	if err != nil {
		return nil, "", err
	}

	nextCursor := ""
	if len(accounts) == limit && len(accounts) > 0 {
		nextCursor = accounts[len(accounts)-1].CreatedAt.Format(time.RFC3339)
	}

	return accounts, nextCursor, nil
}

func (r *PostgresRepository) ListCustomerCreditAccounts(ctx context.Context, customerUserID string, limit int, cursor string) ([]domain.CreditAccount, string, error) {
	where := []string{"customer_user_id = $1"}
	args := []any{customerUserID}
	argIdx := 2

	if cursor != "" {
		where = append(where, fmt.Sprintf("created_at < $%d", argIdx))
		args = append(args, cursor)
		argIdx++
	}

	whereClause := strings.Join(where, " AND ")
	query := fmt.Sprintf(`
		SELECT id, vendor_id, customer_user_id, (credit_limit*100)::bigint, (outstanding_balance*100)::bigint, approved, approved_by, approved_at, created_at, updated_at
		FROM vendor_customer_credit
		WHERE %s
		ORDER BY created_at DESC
		LIMIT $%d
	`, whereClause, argIdx)

	if limit <= 0 || limit > 50 {
		limit = 20
	}
	args = append(args, limit)

	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()

	accounts, err := r.scanAccounts(rows)
	if err != nil {
		return nil, "", err
	}

	nextCursor := ""
	if len(accounts) == limit && len(accounts) > 0 {
		nextCursor = accounts[len(accounts)-1].CreatedAt.Format(time.RFC3339)
	}

	return accounts, nextCursor, nil
}

func (r *PostgresRepository) scanAccounts(rows *sql.Rows) ([]domain.CreditAccount, error) {
	var accounts []domain.CreditAccount
	for rows.Next() {
		var acc domain.CreditAccount
		var lim, out int64
		if err := rows.Scan(&acc.ID, &acc.VendorID, &acc.CustomerUserID, &lim, &out, &acc.Approved, &acc.ApprovedBy, &acc.ApprovedAt, &acc.CreatedAt, &acc.UpdatedAt); err != nil {
			return nil, err
		}
		acc.CreditLimit = domain.NewMoney(lim)
		acc.OutstandingBalance = domain.NewMoney(out)
		accounts = append(accounts, acc)
	}
	return accounts, rows.Err()
}

func (r *PostgresRepository) CreateTransaction(ctx context.Context, tx *domain.CreditTransaction) error {
	const q = `
		INSERT INTO credit_transactions (id, credit_account_id, order_id, transaction_type, amount, balance_after, actor_user_id, reference_type, reference_id, idempotency_key, note, created_at)
		VALUES ($1, $2, $3, $4, ($5::numeric/100), ($6::numeric/100), $7, $8, $9, $10, $11, $12)
		ON CONFLICT (credit_account_id, idempotency_key) DO NOTHING
	`
	_, err := r.DB.ExecContext(ctx, q,
		tx.ID, tx.CreditAccountID, tx.OrderID, tx.TransactionType,
		tx.Amount.Paise, tx.BalanceAfter.Paise, tx.ActorUserID,
		tx.ReferenceType, tx.ReferenceID, tx.IdempotencyKey, tx.Note, tx.CreatedAt,
	)
	return err
}

func (r *PostgresRepository) ListTransactions(ctx context.Context, accountID string, limit int, cursor string) ([]domain.CreditTransaction, string, error) {
	where := []string{"credit_account_id = $1"}
	args := []any{accountID}
	argIdx := 2

	if cursor != "" {
		where = append(where, fmt.Sprintf("created_at < $%d", argIdx))
		args = append(args, cursor)
		argIdx++
	}

	whereClause := strings.Join(where, " AND ")
	query := fmt.Sprintf(`
		SELECT id, credit_account_id, order_id, transaction_type, (amount*100)::bigint, (balance_after*100)::bigint, actor_user_id, reference_type, reference_id, idempotency_key, note, created_at
		FROM credit_transactions
		WHERE %s
		ORDER BY created_at DESC
		LIMIT $%d
	`, whereClause, argIdx)

	if limit <= 0 || limit > 50 {
		limit = 20
	}
	args = append(args, limit)

	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()

	var txs []domain.CreditTransaction
	for rows.Next() {
		var t domain.CreditTransaction
		var amt, bal int64
		if err := rows.Scan(&t.ID, &t.CreditAccountID, &t.OrderID, &t.TransactionType, &amt, &bal, &t.ActorUserID, &t.ReferenceType, &t.ReferenceID, &t.IdempotencyKey, &t.Note, &t.CreatedAt); err != nil {
			return nil, "", err
		}
		t.Amount = domain.NewMoney(amt)
		t.BalanceAfter = domain.NewMoney(bal)
		txs = append(txs, t)
	}
	return txs, "", rows.Err()
}

func (r *PostgresRepository) GetTransaction(ctx context.Context, id string) (*domain.CreditTransaction, error) {
	const q = `SELECT id, credit_account_id, order_id, transaction_type, (amount*100)::bigint, (balance_after*100)::bigint, actor_user_id, reference_type, reference_id, idempotency_key, note, created_at FROM credit_transactions WHERE id = $1`
	var t domain.CreditTransaction
	var amt, bal int64
	err := r.DB.QueryRowContext(ctx, q, id).Scan(&t.ID, &t.CreditAccountID, &t.OrderID, &t.TransactionType, &amt, &bal, &t.ActorUserID, &t.ReferenceType, &t.ReferenceID, &t.IdempotencyKey, &t.Note, &t.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("transaction not found")
		}
		return nil, err
	}
	t.Amount = domain.NewMoney(amt)
	t.BalanceAfter = domain.NewMoney(bal)
	return &t, nil
}

// ChargeCredit applies a credit transaction and updates the balance atomically.
// The account row is locked so concurrent charges cannot overspend the limit.
func (r *PostgresRepository) ChargeCredit(ctx context.Context, accountID string, tx *domain.CreditTransaction) (bool, error) {
	dbtx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer dbtx.Rollback()

	var limit, outstanding int64
	if err := dbtx.QueryRowContext(ctx, `SELECT (credit_limit*100)::bigint, (outstanding_balance*100)::bigint FROM vendor_customer_credit WHERE id = $1 FOR UPDATE`, accountID).Scan(&limit, &outstanding); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, ErrCreditAccountNotFound
		}
		return false, err
	}
	// Idempotency: a previously applied key is a successful no-op.
	var existing string
	err = dbtx.QueryRowContext(ctx, `SELECT id FROM credit_transactions WHERE credit_account_id = $1 AND idempotency_key = $2`, accountID, tx.IdempotencyKey).Scan(&existing)
	if err == nil {
		return false, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return false, err
	}
	if outstanding+tx.Amount.Paise > limit {
		return false, ErrInsufficientCredit
	}
	newBalance := outstanding + tx.Amount.Paise
	if _, err := dbtx.ExecContext(ctx, `
		INSERT INTO credit_transactions (id, credit_account_id, order_id, transaction_type, amount, balance_after, actor_user_id, reference_type, reference_id, idempotency_key, note, created_at)
		VALUES ($1, $2, $3, $4, ($5::numeric/100), ($6::numeric/100), $7, $8, $9, $10, $11, $12)
	`, tx.ID, accountID, tx.OrderID, tx.TransactionType, tx.Amount.Paise, newBalance, tx.ActorUserID, tx.ReferenceType, tx.ReferenceID, tx.IdempotencyKey, tx.Note, tx.CreatedAt); err != nil {
		return false, err
	}
	if _, err := dbtx.ExecContext(ctx, `UPDATE vendor_customer_credit SET outstanding_balance = ($1::numeric/100), updated_at = NOW() WHERE id = $2`, newBalance, accountID); err != nil {
		return false, err
	}
	if err := dbtx.Commit(); err != nil {
		return false, err
	}
	tx.BalanceAfter = domain.NewMoney(newBalance)
	return true, nil
}

// ApplyRepayment applies a repayment and updates the balance atomically.
func (r *PostgresRepository) ApplyRepayment(ctx context.Context, accountID string, tx *domain.CreditTransaction) (bool, error) {
	dbtx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer dbtx.Rollback()

	var outstanding int64
	if err := dbtx.QueryRowContext(ctx, `SELECT (outstanding_balance*100)::bigint FROM vendor_customer_credit WHERE id = $1 FOR UPDATE`, accountID).Scan(&outstanding); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, ErrCreditAccountNotFound
		}
		return false, err
	}
	var existing string
	err = dbtx.QueryRowContext(ctx, `SELECT id FROM credit_transactions WHERE credit_account_id = $1 AND idempotency_key = $2`, accountID, tx.IdempotencyKey).Scan(&existing)
	if err == nil {
		return false, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return false, err
	}
	if tx.Amount.Paise > outstanding {
		return false, ErrRepaymentExceeds
	}
	newBalance := outstanding - tx.Amount.Paise
	if _, err := dbtx.ExecContext(ctx, `
		INSERT INTO credit_transactions (id, credit_account_id, order_id, transaction_type, amount, balance_after, actor_user_id, reference_type, reference_id, idempotency_key, note, created_at)
		VALUES ($1, $2, $3, $4, ($5::numeric/100), ($6::numeric/100), $7, $8, $9, $10, $11, $12)
	`, tx.ID, accountID, tx.OrderID, tx.TransactionType, tx.Amount.Paise, newBalance, tx.ActorUserID, tx.ReferenceType, tx.ReferenceID, tx.IdempotencyKey, tx.Note, tx.CreatedAt); err != nil {
		return false, err
	}
	if _, err := dbtx.ExecContext(ctx, `UPDATE vendor_customer_credit SET outstanding_balance = ($1::numeric/100), updated_at = NOW() WHERE id = $2`, newBalance, accountID); err != nil {
		return false, err
	}
	if err := dbtx.Commit(); err != nil {
		return false, err
	}
	tx.BalanceAfter = domain.NewMoney(newBalance)
	return true, nil
}

func (r *PostgresRepository) VendorSummary(ctx context.Context, vendorID string) (*domain.CreditSummary, error) {
	const q = `
		SELECT
			(COALESCE(SUM(credit_limit) FILTER (WHERE approved), 0)*100)::bigint,
			(COALESCE(SUM(outstanding_balance) FILTER (WHERE approved), 0)*100)::bigint,
			COUNT(*) FILTER (WHERE approved),
			COUNT(*) FILTER (WHERE NOT approved)
		FROM vendor_customer_credit WHERE vendor_id = $1
	`
	var totalLimit, totalOutstanding int64
	var approved, pending int
	if err := r.DB.QueryRowContext(ctx, q, vendorID).Scan(&totalLimit, &totalOutstanding, &approved, &pending); err != nil {
		return nil, err
	}
	return &domain.CreditSummary{
		TotalCreditLimit:  domain.NewMoney(totalLimit),
		TotalOutstanding:  domain.NewMoney(totalOutstanding),
		ApprovedCustomers: approved,
		PendingApprovals:  pending,
	}, nil
}

func (r *PostgresRepository) GetTransactionByIdempotencyKey(ctx context.Context, accountID, key string) (*domain.CreditTransaction, error) {
	const q = `SELECT id, credit_account_id, order_id, transaction_type, (amount*100)::bigint, (balance_after*100)::bigint, actor_user_id, reference_type, reference_id, idempotency_key, note, created_at FROM credit_transactions WHERE credit_account_id = $1 AND idempotency_key = $2`
	var t domain.CreditTransaction
	var amt, bal int64
	err := r.DB.QueryRowContext(ctx, q, accountID, key).Scan(&t.ID, &t.CreditAccountID, &t.OrderID, &t.TransactionType, &amt, &bal, &t.ActorUserID, &t.ReferenceType, &t.ReferenceID, &t.IdempotencyKey, &t.Note, &t.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("transaction not found")
		}
		return nil, err
	}
	t.Amount = domain.NewMoney(amt)
	t.BalanceAfter = domain.NewMoney(bal)
	return &t, nil
}
