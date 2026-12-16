package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/identity/domain"
)

type Postgres struct{ DB *sql.DB }

func NewPostgres(db *sql.DB) *Postgres { return &Postgres{DB: db} }

func normalizeEmail(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

func (p *Postgres) CreateUserWithPassword(ctx context.Context, user domain.User, passwordHash, refreshTokenHash string, refreshExpiresAt time.Time) (domain.User, domain.Session, error) {
	tx, err := p.DB.BeginTx(ctx, nil)
	if err != nil {
		return domain.User{}, domain.Session{}, err
	}
	defer tx.Rollback()

	email := normalizeEmail(user.Email)
	var userID string
	err = tx.QueryRowContext(ctx, `
		INSERT INTO users (name, email, phone, password_hash, email_verified_at, status, preferred_language)
		VALUES ($1,$2,$3,$4,NULL,'active','en')
		RETURNING id, created_at, updated_at
	`, strings.TrimSpace(user.Name), email, nullIfEmpty(user.Phone), passwordHash).Scan(&userID, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return domain.User{}, domain.Session{}, ErrConflict
		}
		return domain.User{}, domain.Session{}, err
	}
	user.ID = userID
	user.Email = email
	user.Status = domain.StatusActive
	user.PreferredLanguage = "en"
	user.EmailVerified = false

	if err := assignRoleTx(ctx, tx, userID, domain.RoleCustomer, nil); err != nil {
		return domain.User{}, domain.Session{}, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO auth_identities(user_id, provider, provider_subject, provider_email) VALUES ($1,'password',NULL,$2)`, userID, email); err != nil {
		if isUniqueViolation(err) {
			return domain.User{}, domain.Session{}, ErrConflict
		}
		return domain.User{}, domain.Session{}, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO customer_profiles(user_id) VALUES ($1) ON CONFLICT (user_id) DO NOTHING`, userID); err != nil {
		return domain.User{}, domain.Session{}, err
	}

	var sess domain.Session
	err = tx.QueryRowContext(ctx, `INSERT INTO user_sessions(user_id, refresh_token_hash, expires_at) VALUES ($1,$2,$3) RETURNING id, user_id, refresh_token_hash, expires_at, revoked_at, created_at`,
		userID, refreshTokenHash, refreshExpiresAt).Scan(&sess.ID, &sess.UserID, &sess.RefreshTokenHash, &sess.ExpiresAt, &sess.RevokedAt, &sess.CreatedAt)
	if err != nil {
		return domain.User{}, domain.Session{}, err
	}

	roles, err := rolesForUserTx(ctx, tx, userID)
	if err != nil {
		return domain.User{}, domain.Session{}, err
	}
	user.Roles = roles

	if err := tx.Commit(); err != nil {
		return domain.User{}, domain.Session{}, err
	}
	return user, sess, nil
}

func (p *Postgres) FindUserByEmail(ctx context.Context, email string) (domain.User, error) {
	return p.findUser(ctx, "LOWER(u.email)=LOWER($1)", normalizeEmail(email))
}

func (p *Postgres) FindUserByID(ctx context.Context, id string) (domain.User, error) {
	return p.findUser(ctx, "u.id::text=$1", id)
}

func (p *Postgres) findUser(ctx context.Context, where string, arg any) (domain.User, error) {
	var u domain.User
	var phone sql.NullString
	var emailVerifiedAt sql.NullTime
	err := p.DB.QueryRowContext(ctx, `
		SELECT u.id, u.name, u.email, u.phone, u.password_hash, u.email_verified_at, u.status, u.preferred_language, u.created_at, u.updated_at
		FROM users u WHERE `+where, arg).Scan(&u.ID, &u.Name, &u.Email, &phone, &u.PasswordHash, &emailVerifiedAt, &u.Status, &u.PreferredLanguage, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, ErrNotFound
	}
	if err != nil {
		return domain.User{}, err
	}
	if phone.Valid {
		v := phone.String
		u.Phone = &v
	}
	u.EmailVerified = emailVerifiedAt.Valid
	roles, err := RolesForUser(ctx, p.DB, u.ID)
	if err != nil {
		return domain.User{}, err
	}
	u.Roles = roles
	return u, nil
}

func (p *Postgres) FindPasswordHashByEmail(ctx context.Context, email string) (domain.User, string, error) {
	u, err := p.FindUserByEmail(ctx, email)
	if err != nil {
		return domain.User{}, "", err
	}
	if u.PasswordHash == "" {
		return domain.User{}, "", ErrNotFound
	}
	return u, u.PasswordHash, nil
}

func (p *Postgres) CreateSession(ctx context.Context, userID, refreshTokenHash string, expiresAt time.Time) (domain.Session, error) {
	var s domain.Session
	err := p.DB.QueryRowContext(ctx, `INSERT INTO user_sessions(user_id, refresh_token_hash, expires_at) VALUES ($1,$2,$3) RETURNING id, user_id, refresh_token_hash, expires_at, revoked_at, created_at`, userID, refreshTokenHash, expiresAt).
		Scan(&s.ID, &s.UserID, &s.RefreshTokenHash, &s.ExpiresAt, &s.RevokedAt, &s.CreatedAt)
	return s, err
}

func (p *Postgres) FindActiveSessionByHash(ctx context.Context, refreshTokenHash string) (domain.Session, error) {
	var s domain.Session
	err := p.DB.QueryRowContext(ctx, `SELECT id, user_id, refresh_token_hash, expires_at, revoked_at, created_at FROM user_sessions WHERE refresh_token_hash=$1`, refreshTokenHash).
		Scan(&s.ID, &s.UserID, &s.RefreshTokenHash, &s.ExpiresAt, &s.RevokedAt, &s.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Session{}, ErrNotFound
	}
	if err != nil {
		return domain.Session{}, err
	}
	if s.RevokedAt != nil {
		return s, ErrSessionRevoked
	}
	if time.Now().After(s.ExpiresAt) {
		return s, ErrNotFound
	}
	return s, nil
}

func (p *Postgres) RotateSession(ctx context.Context, sessionID, oldHash, newHash string, newExpiresAt time.Time) (domain.Session, error) {
	tx, err := p.DB.BeginTx(ctx, nil)
	if err != nil {
		return domain.Session{}, err
	}
	defer tx.Rollback()

	query := `SELECT id, user_id, revoked_at IS NOT NULL, expires_at FROM user_sessions WHERE refresh_token_hash=$1`
	args := []any{oldHash}
	if strings.TrimSpace(sessionID) != "" {
		query += ` AND id=$2`
		args = append(args, sessionID)
	}
	query += ` FOR UPDATE`

	var foundID, userID string
	var revoked bool
	var expiresAt time.Time
	err = tx.QueryRowContext(ctx, query, args...).Scan(&foundID, &userID, &revoked, &expiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Session{}, ErrNotFound
	}
	if err != nil {
		return domain.Session{}, err
	}
	if revoked || time.Now().After(expiresAt) {
		if revoked {
			_, _ = tx.ExecContext(ctx, `UPDATE user_sessions SET revoked_at=NOW() WHERE user_id=$1 AND revoked_at IS NULL`, userID)
			if err := tx.Commit(); err != nil {
				return domain.Session{}, err
			}
			return domain.Session{}, ErrSessionRevoked
		}
		return domain.Session{}, ErrNotFound
	}

	res, err := tx.ExecContext(ctx, `UPDATE user_sessions SET revoked_at=NOW() WHERE id=$1 AND revoked_at IS NULL`, foundID)
	if err != nil {
		return domain.Session{}, err
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		_, _ = tx.ExecContext(ctx, `UPDATE user_sessions SET revoked_at=NOW() WHERE user_id=$1 AND revoked_at IS NULL`, userID)
		_ = tx.Commit()
		return domain.Session{}, ErrSessionRevoked
	}

	var s domain.Session
	err = tx.QueryRowContext(ctx, `INSERT INTO user_sessions(user_id, refresh_token_hash, expires_at) VALUES ($1,$2,$3) RETURNING id, user_id, refresh_token_hash, expires_at, revoked_at, created_at`, userID, newHash, newExpiresAt).
		Scan(&s.ID, &s.UserID, &s.RefreshTokenHash, &s.ExpiresAt, &s.RevokedAt, &s.CreatedAt)
	if err != nil {
		return domain.Session{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.Session{}, err
	}
	return s, nil
}

func (p *Postgres) RevokeSessionByHash(ctx context.Context, refreshTokenHash string) error {
	_, err := p.DB.ExecContext(ctx, `UPDATE user_sessions SET revoked_at=NOW() WHERE refresh_token_hash=$1 AND revoked_at IS NULL`, refreshTokenHash)
	return err
}

func (p *Postgres) RevokeSessionFamilyByHash(ctx context.Context, refreshTokenHash string) error {
	_, err := p.DB.ExecContext(ctx, `UPDATE user_sessions SET revoked_at=NOW() WHERE user_id=(SELECT user_id FROM user_sessions WHERE refresh_token_hash=$1) AND revoked_at IS NULL`, refreshTokenHash)
	return err
}

func (p *Postgres) CreateEmailActionToken(ctx context.Context, userID, purpose, tokenHash string, expiresAt time.Time) (domain.EmailActionToken, error) {
	var t domain.EmailActionToken
	err := p.DB.QueryRowContext(ctx, `INSERT INTO email_action_tokens(user_id, purpose, token_hash, expires_at) VALUES ($1,$2,$3,$4) RETURNING id, user_id, purpose, token_hash, expires_at, consumed_at, created_at`, userID, purpose, tokenHash, expiresAt).
		Scan(&t.ID, &t.UserID, &t.Purpose, &t.TokenHash, &t.ExpiresAt, &t.ConsumedAt, &t.CreatedAt)
	return t, err
}

func (p *Postgres) ConsumeEmailActionToken(ctx context.Context, purpose, tokenHash string, now time.Time) (domain.EmailActionToken, error) {
	var t domain.EmailActionToken
	err := p.DB.QueryRowContext(ctx, `
		UPDATE email_action_tokens
		SET consumed_at=$3
		WHERE purpose=$1 AND token_hash=$2 AND consumed_at IS NULL AND expires_at > $3
		RETURNING id, user_id, purpose, token_hash, expires_at, consumed_at, created_at
	`, purpose, tokenHash, now).Scan(&t.ID, &t.UserID, &t.Purpose, &t.TokenHash, &t.ExpiresAt, &t.ConsumedAt, &t.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.EmailActionToken{}, ErrNotFound
	}
	return t, err
}

func (p *Postgres) MarkEmailVerified(ctx context.Context, userID string, at time.Time) error {
	_, err := p.DB.ExecContext(ctx, `UPDATE users SET email_verified_at=COALESCE(email_verified_at,$2), updated_at=NOW() WHERE id=$1`, userID, at)
	return err
}

func (p *Postgres) UpdatePasswordHash(ctx context.Context, userID, passwordHash string) error {
	_, err := p.DB.ExecContext(ctx, `UPDATE users SET password_hash=$2, updated_at=NOW() WHERE id=$1`, userID, passwordHash)
	return err
}

func (p *Postgres) EnsureSuperAdmin(ctx context.Context, name, email, passwordHash string, now time.Time) (domain.User, bool, error) {
	tx, err := p.DB.BeginTx(ctx, nil)
	if err != nil {
		return domain.User{}, false, err
	}
	defer tx.Rollback()
	email = normalizeEmail(email)
	var u domain.User
	var phone sql.NullString
	var emailVerifiedAt sql.NullTime
	err = tx.QueryRowContext(ctx, `SELECT id, name, email, phone, password_hash, email_verified_at, status, preferred_language, created_at, updated_at FROM users WHERE LOWER(email)=LOWER($1) FOR UPDATE`, email).
		Scan(&u.ID, &u.Name, &u.Email, &phone, &u.PasswordHash, &emailVerifiedAt, &u.Status, &u.PreferredLanguage, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		err = tx.QueryRowContext(ctx, `INSERT INTO users(name,email,phone,password_hash,email_verified_at,status,preferred_language) VALUES ($1,$2,NULL,$3,$4,'active','en') RETURNING id, name, email, phone, password_hash, email_verified_at, status, preferred_language, created_at, updated_at`,
			strings.TrimSpace(name), email, passwordHash, now).Scan(&u.ID, &u.Name, &u.Email, &phone, &u.PasswordHash, &emailVerifiedAt, &u.Status, &u.PreferredLanguage, &u.CreatedAt, &u.UpdatedAt)
		if err != nil {
			return domain.User{}, false, err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO auth_identities(user_id, provider, provider_subject, provider_email) VALUES ($1,'password',NULL,$2) ON CONFLICT DO NOTHING`, u.ID, email); err != nil {
			return domain.User{}, false, err
		}
		if err := assignRoleTx(ctx, tx, u.ID, domain.RoleSuperAdmin, nil); err != nil {
			return domain.User{}, false, err
		}
		if phone.Valid {
			v := phone.String
			u.Phone = &v
		}
		u.EmailVerified = emailVerifiedAt.Valid
		u.Roles, _ = rolesForUserTx(ctx, tx, u.ID)
		if err := tx.Commit(); err != nil {
			return domain.User{}, false, err
		}
		return u, true, nil
	}
	if err != nil {
		return domain.User{}, false, err
	}
	if phone.Valid {
		v := phone.String
		u.Phone = &v
	}
	// Never weaken existing password silently. Only ensure super_admin role and verified email.
	if err := assignRoleTx(ctx, tx, u.ID, domain.RoleSuperAdmin, nil); err != nil {
		return domain.User{}, false, err
	}
	if !emailVerifiedAt.Valid {
		if _, err := tx.ExecContext(ctx, `UPDATE users SET email_verified_at=$2, updated_at=NOW() WHERE id=$1`, u.ID, now); err != nil {
			return domain.User{}, false, err
		}
		u.EmailVerified = true
	} else {
		u.EmailVerified = true
	}
	u.Roles, err = rolesForUserTx(ctx, tx, u.ID)
	if err != nil {
		return domain.User{}, false, err
	}
	if err := tx.Commit(); err != nil {
		return domain.User{}, false, err
	}
	return u, false, nil
}

func (p *Postgres) GetAdminOverview(ctx context.Context) (map[string]int, int, int, error) {
	counts := map[string]int{domain.RoleCustomer: 0, domain.RoleVendor: 0, domain.RoleDeliveryAgent: 0, domain.RoleSuperAdmin: 0}
	rows, err := p.DB.QueryContext(ctx, `
		SELECT r.code, COUNT(DISTINCT ur.user_id)
		FROM roles r
		LEFT JOIN user_roles ur ON ur.role_id=r.id AND ur.revoked_at IS NULL
		GROUP BY r.code`)
	if err != nil {
		return nil, 0, 0, err
	}
	defer rows.Close()
	for rows.Next() {
		var code string
		var c int
		if err := rows.Scan(&code, &c); err != nil {
			return nil, 0, 0, err
		}
		counts[code] = c
	}
	if err := rows.Err(); err != nil {
		return nil, 0, 0, err
	}
	var totalUsers, activeSessions int
	if err := p.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM users`).Scan(&totalUsers); err != nil {
		return nil, 0, 0, err
	}
	if err := p.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM user_sessions WHERE revoked_at IS NULL AND expires_at > NOW()`).Scan(&activeSessions); err != nil {
		return nil, 0, 0, err
	}
	return counts, totalUsers, activeSessions, nil
}

func RolesForUser(ctx context.Context, db *sql.DB, userID string) ([]string, error) {
	rows, err := db.QueryContext(ctx, `SELECT r.code FROM user_roles ur JOIN roles r ON r.id=ur.role_id WHERE ur.user_id=$1 AND ur.revoked_at IS NULL ORDER BY r.code`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var roles []string
	for rows.Next() {
		var r string
		if err := rows.Scan(&r); err != nil {
			return nil, err
		}
		roles = append(roles, r)
	}
	return roles, rows.Err()
}

func rolesForUserTx(ctx context.Context, tx *sql.Tx, userID string) ([]string, error) {
	rows, err := tx.QueryContext(ctx, `SELECT r.code FROM user_roles ur JOIN roles r ON r.id=ur.role_id WHERE ur.user_id=$1 AND ur.revoked_at IS NULL ORDER BY r.code`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var roles []string
	for rows.Next() {
		var r string
		if err := rows.Scan(&r); err != nil {
			return nil, err
		}
		roles = append(roles, r)
	}
	return roles, rows.Err()
}

func assignRoleTx(ctx context.Context, tx *sql.Tx, userID, roleCode string, assignedBy *string) error {
	var roleID string
	if err := tx.QueryRowContext(ctx, `SELECT id FROM roles WHERE code=$1`, roleCode).Scan(&roleID); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `
		INSERT INTO user_roles(user_id, role_id, assigned_by)
		SELECT $1,$2,$3
		WHERE NOT EXISTS (
			SELECT 1 FROM user_roles ur WHERE ur.user_id=$1 AND ur.role_id=$2 AND ur.revoked_at IS NULL
		)
	`, userID, roleID, assignedBy)
	return err
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func nullIfEmpty(v *string) any {
	if v == nil || strings.TrimSpace(*v) == "" {
		return nil
	}
	s := strings.TrimSpace(*v)
	return s
}
