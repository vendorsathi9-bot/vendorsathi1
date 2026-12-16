package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	identitydomain "github.com/vendorsaathi/vendorsaathi/backend/internal/identity/domain"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/onboarding/domain"
)

type Postgres struct{ DB *sql.DB }

func NewPostgres(db *sql.DB) *Postgres { return &Postgres{DB: db} }

type scanner interface {
	Scan(dest ...any) error
}

const vendorColumns = `id, owner_user_id, business_name, owner_name, phone, email, business_address, latitude, longitude, approval_status, created_at, updated_at`

const agentColumns = `da.id, da.user_id, u.name, da.phone, da.address, da.licence_number, da.licence_document_key, da.approval_status, da.created_at, da.updated_at`

func scanVendor(s scanner) (domain.VendorApplication, error) {
	var v domain.VendorApplication
	var lat, lon sql.NullFloat64
	err := s.Scan(&v.ID, &v.OwnerUserID, &v.BusinessName, &v.OwnerName, &v.Phone, &v.Email,
		&v.BusinessAddress, &lat, &lon, &v.ApprovalStatus, &v.CreatedAt, &v.UpdatedAt)
	if err != nil {
		return domain.VendorApplication{}, err
	}
	if lat.Valid {
		x := lat.Float64
		v.Latitude = &x
	}
	if lon.Valid {
		x := lon.Float64
		v.Longitude = &x
	}
	return v, nil
}

func scanVendorDetail(s scanner) (domain.VendorApplicationDetail, error) {
	var v domain.VendorApplicationDetail
	var lat, lon sql.NullFloat64
	err := s.Scan(&v.ID, &v.OwnerUserID, &v.BusinessName, &v.OwnerName, &v.Phone, &v.Email,
		&v.BusinessAddress, &lat, &lon, &v.ApprovalStatus, &v.CreatedAt, &v.UpdatedAt,
		&v.ApprovedBy, &v.ApprovedAt, &v.RejectedAt, &v.RejectionReason, &v.SuspendedAt,
		&v.OnlineStatus, &v.DeliveryEnabled, &v.PickupEnabled)
	if err != nil {
		return domain.VendorApplicationDetail{}, err
	}
	if lat.Valid {
		x := lat.Float64
		v.Latitude = &x
	}
	if lon.Valid {
		x := lon.Float64
		v.Longitude = &x
	}
	return v, nil
}

func scanAgent(s scanner) (domain.AgentApplication, error) {
	var a domain.AgentApplication
	err := s.Scan(&a.ID, &a.UserID, &a.Name, &a.Phone, &a.Address, &a.LicenceNumber,
		&a.LicenceDocumentKey, &a.ApprovalStatus, &a.CreatedAt, &a.UpdatedAt)
	return a, err
}

func scanAgentDetail(s scanner) (domain.AgentApplicationDetail, error) {
	var a domain.AgentApplicationDetail
	err := s.Scan(&a.ID, &a.UserID, &a.Name, &a.Phone, &a.Address, &a.LicenceNumber,
		&a.LicenceDocumentKey, &a.ApprovalStatus, &a.CreatedAt, &a.UpdatedAt,
		&a.ApprovedBy, &a.ApprovedAt, &a.RejectedAt, &a.RejectionReason, &a.SuspendedAt,
		&a.AvailabilityStatus, &a.ActiveDeliveryCount)
	if err != nil {
		return domain.AgentApplicationDetail{}, err
	}
	return a, nil
}

func (p *Postgres) CreateVendorApplication(ctx context.Context, ownerUserID string, in domain.VendorApplicationInput) (domain.VendorApplication, error) {
	var v domain.VendorApplication
	var lat, lon sql.NullFloat64
	err := p.DB.QueryRowContext(ctx, `
		INSERT INTO vendors(owner_user_id, business_name, owner_name, phone, email, business_address, latitude, longitude, approval_status)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		RETURNING `+vendorColumns,
		ownerUserID, in.BusinessName, in.OwnerName, in.Phone, in.Email, in.BusinessAddress, in.Latitude, in.Longitude, domain.StatusPendingReview,
	).Scan(&v.ID, &v.OwnerUserID, &v.BusinessName, &v.OwnerName, &v.Phone, &v.Email,
		&v.BusinessAddress, &lat, &lon, &v.ApprovalStatus, &v.CreatedAt, &v.UpdatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return domain.VendorApplication{}, ErrConflict
		}
		return domain.VendorApplication{}, err
	}
	if lat.Valid {
		x := lat.Float64
		v.Latitude = &x
	}
	if lon.Valid {
		x := lon.Float64
		v.Longitude = &x
	}
	return v, nil
}

func (p *Postgres) FindVendorApplicationByOwner(ctx context.Context, ownerUserID string) (domain.VendorApplication, error) {
	v, err := scanVendor(p.DB.QueryRowContext(ctx, `SELECT `+vendorColumns+` FROM vendors WHERE owner_user_id=$1`, ownerUserID))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.VendorApplication{}, ErrNotFound
	}
	return v, err
}

const vendorProfileColumns = `id, owner_user_id, business_name, owner_name, phone, email, business_address, latitude, longitude, approval_status, online_status, delivery_enabled, pickup_enabled, created_at, updated_at`

func scanVendorProfile(s scanner) (domain.VendorProfile, error) {
	var p domain.VendorProfile
	var lat, lon sql.NullFloat64
	err := s.Scan(&p.ID, &p.OwnerUserID, &p.BusinessName, &p.OwnerName, &p.Phone, &p.Email,
		&p.BusinessAddress, &lat, &lon, &p.ApprovalStatus, &p.OnlineStatus,
		&p.DeliveryEnabled, &p.PickupEnabled, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return domain.VendorProfile{}, err
	}
	if lat.Valid {
		x := lat.Float64
		p.Latitude = &x
	}
	if lon.Valid {
		x := lon.Float64
		p.Longitude = &x
	}
	// Derived server-side; never trusted from a client.
	p.CanAcceptNewOrder = domain.CanAcceptNewOrders(p.ApprovalStatus, p.OnlineStatus, p.DeliveryEnabled, p.PickupEnabled)
	return p, nil
}

func (p *Postgres) FindVendorProfileByOwner(ctx context.Context, ownerUserID string) (domain.VendorProfile, error) {
	profile, err := scanVendorProfile(p.DB.QueryRowContext(ctx,
		`SELECT `+vendorProfileColumns+` FROM vendors WHERE owner_user_id=$1`, ownerUserID))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.VendorProfile{}, ErrNotFound
	}
	return profile, err
}

func (p *Postgres) FindVendorProfileByID(ctx context.Context, vendorID string) (domain.VendorProfile, error) {
	profile, err := scanVendorProfile(p.DB.QueryRowContext(ctx,
		`SELECT `+vendorProfileColumns+` FROM vendors WHERE id=$1`, vendorID))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.VendorProfile{}, ErrNotFound
	}
	return profile, err
}

func (p *Postgres) UpdateVendorProfile(ctx context.Context, ownerUserID string, in domain.ProfileUpdate) (domain.VendorProfile, error) {
	_, err := p.DB.ExecContext(ctx, `
		UPDATE vendors
		SET business_name=COALESCE($2,business_name),
		    owner_name=COALESCE($3,owner_name),
		    phone=COALESCE($4,phone),
		    email=COALESCE($5,email),
		    business_address=COALESCE($6,business_address),
		    latitude=COALESCE($7,latitude),
		    longitude=COALESCE($8,longitude),
		    updated_at=NOW()
		WHERE owner_user_id=$1`,
		ownerUserID, in.BusinessName, in.OwnerName, in.Phone, in.Email, in.BusinessAddress, in.Latitude, in.Longitude)
	if err != nil {
		return domain.VendorProfile{}, err
	}
	return p.FindVendorProfileByOwner(ctx, ownerUserID)
}

func (p *Postgres) SetVendorAvailability(ctx context.Context, ownerUserID, status string) (domain.VendorProfile, error) {
	res, err := p.DB.ExecContext(ctx, `
		UPDATE vendors SET online_status=$2, updated_at=NOW()
		WHERE owner_user_id=$1 AND approval_status=$3`,
		ownerUserID, status, domain.StatusApproved)
	if err != nil {
		return domain.VendorProfile{}, err
	}
	affected, _ := res.RowsAffected()
	if affected != 1 {
		return domain.VendorProfile{}, ErrNotFound
	}
	return p.FindVendorProfileByOwner(ctx, ownerUserID)
}

func (p *Postgres) SetVendorFulfilment(ctx context.Context, ownerUserID string, delivery, pickup bool) (domain.VendorProfile, error) {
	res, err := p.DB.ExecContext(ctx, `
		UPDATE vendors SET delivery_enabled=$2, pickup_enabled=$3, updated_at=NOW()
		WHERE owner_user_id=$1 AND approval_status=$4`,
		ownerUserID, delivery, pickup, domain.StatusApproved)
	if err != nil {
		return domain.VendorProfile{}, err
	}
	affected, _ := res.RowsAffected()
	if affected != 1 {
		return domain.VendorProfile{}, ErrNotFound
	}
	return p.FindVendorProfileByOwner(ctx, ownerUserID)
}

func (p *Postgres) FindVendorByID(ctx context.Context, id string) (domain.VendorApplicationDetail, error) {
	v, err := scanVendorDetail(p.DB.QueryRowContext(ctx, `
		SELECT `+vendorColumns+`, approved_by, approved_at, rejected_at, rejection_reason, suspended_at, online_status, delivery_enabled, pickup_enabled
		FROM vendors WHERE id=$1`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.VendorApplicationDetail{}, ErrNotFound
	}
	return v, err
}

func (p *Postgres) ListVendors(ctx context.Context, filter domain.ListFilter) ([]domain.VendorApplication, bool, error) {
	query := `SELECT ` + vendorColumns + ` FROM vendors WHERE ($1::text IS NULL OR approval_status=$1) AND ($2::text IS NULL OR business_name ILIKE '%' || $2 || '%' OR owner_name ILIKE '%' || $2 || '%' OR phone ILIKE '%' || $2 || '%')`
	args := []any{nullableString(filter.Status), nullableString(filter.Query)}
	if filter.Cursor != nil {
		query += ` AND (created_at, id) < ($3::timestamptz, $4::uuid)`
		args = append(args, filter.Cursor.CreatedAt, filter.Cursor.ID)
	}
	query += ` ORDER BY created_at DESC, id DESC LIMIT $` + itoa(len(args)+1)
	args = append(args, filter.Limit+1)

	rows, err := p.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	items := make([]domain.VendorApplication, 0, filter.Limit)
	for rows.Next() {
		v, err := scanVendor(rows)
		if err != nil {
			return nil, false, err
		}
		items = append(items, v)
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}
	hasMore := len(items) > filter.Limit
	if hasMore {
		items = items[:filter.Limit]
	}
	return items, hasMore, nil
}

func (p *Postgres) DecideVendor(ctx context.Context, id, actorUserID, decision, reason string) (domain.VendorApplicationDetail, error) {
	tx, err := p.DB.BeginTx(ctx, nil)
	if err != nil {
		return domain.VendorApplicationDetail{}, err
	}
	defer tx.Rollback()

	var current, ownerUserID string
	if err := tx.QueryRowContext(ctx, `SELECT approval_status, owner_user_id FROM vendors WHERE id=$1 FOR UPDATE`, id).Scan(&current, &ownerUserID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.VendorApplicationDetail{}, ErrNotFound
		}
		return domain.VendorApplicationDetail{}, err
	}
	target, ok := transition(current, decision)
	if !ok {
		return domain.VendorApplicationDetail{}, ErrInvalidTransition
	}

	res, err := tx.ExecContext(ctx, `
		UPDATE vendors
		SET approval_status=$2,
		    approved_by=CASE WHEN $2='approved' THEN $3 ELSE approved_by END,
		    approved_at=CASE WHEN $2='approved' THEN NOW() ELSE approved_at END,
		    rejected_at=CASE WHEN $2='rejected' THEN NOW() ELSE rejected_at END,
		    rejection_reason=CASE WHEN $2='rejected' THEN NULLIF($4,'') ELSE rejection_reason END,
		    suspended_at=CASE WHEN $2='suspended' THEN NOW() ELSE NULL END,
		    updated_at=NOW()
		WHERE id=$1 AND approval_status=$5`, id, target, actorUserID, reason, current)
	if err != nil {
		return domain.VendorApplicationDetail{}, err
	}
	affected, _ := res.RowsAffected()
	if affected != 1 {
		return domain.VendorApplicationDetail{}, ErrInvalidTransition
	}
	if target == domain.StatusApproved {
		if err := assignRoleTx(ctx, tx, ownerUserID, identitydomain.RoleVendor, &actorUserID); err != nil {
			return domain.VendorApplicationDetail{}, err
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO vendor_application_events(vendor_id, from_status, to_status, actor_user_id, reason) VALUES ($1,$2,$3,$4,NULLIF($5,''))`,
		id, current, target, actorUserID, reason); err != nil {
		return domain.VendorApplicationDetail{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.VendorApplicationDetail{}, err
	}
	return p.FindVendorByID(ctx, id)
}

func (p *Postgres) CreateDocumentUpload(ctx context.Context, ownerUserID, purpose, objectKey, contentType string, byteSize int) (domain.DocumentUpload, error) {
	var d domain.DocumentUpload
	err := p.DB.QueryRowContext(ctx, `
		INSERT INTO document_uploads(owner_user_id, purpose, object_key, content_type, byte_size)
		VALUES ($1,$2,$3,$4,$5)
		RETURNING id, owner_user_id, purpose, object_key, content_type, byte_size, created_at`,
		ownerUserID, purpose, objectKey, contentType, byteSize).
		Scan(&d.ID, &d.OwnerUserID, &d.Purpose, &d.ObjectKey, &d.ContentType, &d.ByteSize, &d.CreatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return domain.DocumentUpload{}, ErrConflict
		}
		return domain.DocumentUpload{}, err
	}
	return d, nil
}

func (p *Postgres) CreateAgentApplication(ctx context.Context, userID string, in domain.AgentApplicationInput) (domain.AgentApplication, error) {
	tx, err := p.DB.BeginTx(ctx, nil)
	if err != nil {
		return domain.AgentApplication{}, err
	}
	defer tx.Rollback()

	var documentID string
	if err := tx.QueryRowContext(ctx, `
		SELECT id FROM document_uploads
		WHERE object_key=$1 AND owner_user_id=$2 AND purpose=$3 AND consumed_at IS NULL
		FOR UPDATE`, in.LicenceDocumentKey, userID, domain.PurposeAgentLicence).Scan(&documentID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.AgentApplication{}, ErrDocumentNotFound
		}
		return domain.AgentApplication{}, err
	}

	var id string
	err = tx.QueryRowContext(ctx, `
		INSERT INTO delivery_agents(user_id, phone, address, licence_number, licence_document_key, approval_status)
		VALUES ($1,$2,$3,$4,$5,$6)
		RETURNING id`, userID, in.Phone, in.Address, in.LicenceNumber, in.LicenceDocumentKey, domain.StatusPendingReview).Scan(&id)
	if err != nil {
		if isUniqueViolation(err) {
			return domain.AgentApplication{}, ErrConflict
		}
		return domain.AgentApplication{}, err
	}
	res, err := tx.ExecContext(ctx, `UPDATE document_uploads SET consumed_at=NOW(), delivery_agent_id=$2 WHERE id=$1 AND consumed_at IS NULL`, documentID, id)
	if err != nil {
		return domain.AgentApplication{}, err
	}
	affected, _ := res.RowsAffected()
	if affected != 1 {
		return domain.AgentApplication{}, ErrDocumentNotFound
	}
	if err := tx.Commit(); err != nil {
		return domain.AgentApplication{}, err
	}
	return p.FindAgentApplicationByUser(ctx, userID)
}

func (p *Postgres) FindAgentApplicationByUser(ctx context.Context, userID string) (domain.AgentApplication, error) {
	a, err := scanAgent(p.DB.QueryRowContext(ctx, `
		SELECT `+agentColumns+` FROM delivery_agents da JOIN users u ON u.id=da.user_id WHERE da.user_id=$1`, userID))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.AgentApplication{}, ErrNotFound
	}
	return a, err
}

func (p *Postgres) FindAgentByID(ctx context.Context, id string) (domain.AgentApplicationDetail, error) {
	a, err := scanAgentDetail(p.DB.QueryRowContext(ctx, `
		SELECT `+agentColumns+`, da.approved_by, da.approved_at, da.rejected_at, da.rejection_reason, da.suspended_at, da.availability_status, da.active_delivery_count
		FROM delivery_agents da JOIN users u ON u.id=da.user_id WHERE da.id=$1`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.AgentApplicationDetail{}, ErrNotFound
	}
	return a, err
}

func (p *Postgres) ListAgents(ctx context.Context, filter domain.ListFilter) ([]domain.AgentApplication, bool, error) {
	query := `SELECT ` + agentColumns + ` FROM delivery_agents da JOIN users u ON u.id=da.user_id WHERE ($1::text IS NULL OR da.approval_status=$1) AND ($2::text IS NULL OR u.name ILIKE '%' || $2 || '%' OR da.phone ILIKE '%' || $2 || '%')`
	args := []any{nullableString(filter.Status), nullableString(filter.Query)}
	if filter.Cursor != nil {
		query += ` AND (da.created_at, da.id) < ($3::timestamptz, $4::uuid)`
		args = append(args, filter.Cursor.CreatedAt, filter.Cursor.ID)
	}
	query += ` ORDER BY da.created_at DESC, da.id DESC LIMIT $` + itoa(len(args)+1)
	args = append(args, filter.Limit+1)

	rows, err := p.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	items := make([]domain.AgentApplication, 0, filter.Limit)
	for rows.Next() {
		a, err := scanAgent(rows)
		if err != nil {
			return nil, false, err
		}
		items = append(items, a)
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}
	hasMore := len(items) > filter.Limit
	if hasMore {
		items = items[:filter.Limit]
	}
	return items, hasMore, nil
}

func (p *Postgres) DecideAgent(ctx context.Context, id, actorUserID, decision, reason string) (domain.AgentApplicationDetail, error) {
	tx, err := p.DB.BeginTx(ctx, nil)
	if err != nil {
		return domain.AgentApplicationDetail{}, err
	}
	defer tx.Rollback()

	var current, userID string
	if err := tx.QueryRowContext(ctx, `SELECT approval_status, user_id FROM delivery_agents WHERE id=$1 FOR UPDATE`, id).Scan(&current, &userID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.AgentApplicationDetail{}, ErrNotFound
		}
		return domain.AgentApplicationDetail{}, err
	}
	target, ok := transition(current, decision)
	if !ok {
		return domain.AgentApplicationDetail{}, ErrInvalidTransition
	}

	res, err := tx.ExecContext(ctx, `
		UPDATE delivery_agents
		SET approval_status=$2,
		    approved_by=CASE WHEN $2='approved' THEN $3 ELSE approved_by END,
		    approved_at=CASE WHEN $2='approved' THEN NOW() ELSE approved_at END,
		    rejected_at=CASE WHEN $2='rejected' THEN NOW() ELSE rejected_at END,
		    rejection_reason=CASE WHEN $2='rejected' THEN NULLIF($4,'') ELSE rejection_reason END,
		    suspended_at=CASE WHEN $2='suspended' THEN NOW() ELSE NULL END,
		    updated_at=NOW()
		WHERE id=$1 AND approval_status=$5`, id, target, actorUserID, reason, current)
	if err != nil {
		return domain.AgentApplicationDetail{}, err
	}
	affected, _ := res.RowsAffected()
	if affected != 1 {
		return domain.AgentApplicationDetail{}, ErrInvalidTransition
	}
	if target == domain.StatusApproved {
		if err := assignRoleTx(ctx, tx, userID, identitydomain.RoleDeliveryAgent, &actorUserID); err != nil {
			return domain.AgentApplicationDetail{}, err
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO agent_application_events(agent_id, from_status, to_status, actor_user_id, reason) VALUES ($1,$2,$3,$4,NULLIF($5,''))`,
		id, current, target, actorUserID, reason); err != nil {
		return domain.AgentApplicationDetail{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.AgentApplicationDetail{}, err
	}
	return p.FindAgentByID(ctx, id)
}

func transition(current, decision string) (string, bool) {
	var target string
	var allowed bool
	switch decision {
	case domain.DecisionApprove:
		target, allowed = domain.StatusApproved, current == domain.StatusPendingReview
	case domain.DecisionReject:
		target, allowed = domain.StatusRejected, current == domain.StatusPendingReview
	case domain.DecisionSuspend:
		target, allowed = domain.StatusSuspended, current == domain.StatusApproved
	case domain.DecisionReactivate:
		target, allowed = domain.StatusApproved, current == domain.StatusSuspended
	}
	if !allowed {
		return "", false
	}
	return target, true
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
		)`, userID, roleID, assignedBy)
	return err
}

func nullableString(v string) any {
	if v == "" {
		return nil
	}
	return v
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
