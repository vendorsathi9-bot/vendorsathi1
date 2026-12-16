package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/customer/domain"
)

type PostgresRepository struct {
	DB *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{DB: db}
}

func (r *PostgresRepository) UpdateCustomerName(ctx context.Context, customerUserID, name string) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `UPDATE users SET name = $1, updated_at = NOW() WHERE id = $2`, name, customerUserID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO audit_logs (actor_user_id, actor_type, action, entity_type, entity_id, after_data) VALUES ($1, 'customer', 'profile.name.update', 'user', $1, jsonb_build_object('name', $2::text))`, customerUserID, name); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *PostgresRepository) UpsertCustomerAddress(ctx context.Context, customerUserID string, in domain.AddressInput) (domain.CustomerAddress, error) {
	const q = `
		INSERT INTO customer_addresses (customer_user_id, house_building, street, locality, city, state, pincode, latitude, longitude)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NULL, NULL)
		ON CONFLICT (customer_user_id) DO UPDATE SET
			house_building = EXCLUDED.house_building,
			street = EXCLUDED.street,
			locality = EXCLUDED.locality,
			city = EXCLUDED.city,
			state = EXCLUDED.state,
			pincode = EXCLUDED.pincode,
			updated_at = NOW()
		RETURNING id, customer_user_id, house_building, street, locality, city, state, pincode, latitude, longitude, created_at, updated_at
	`
	var a domain.CustomerAddress
	err := r.DB.QueryRowContext(ctx, q, customerUserID, in.HouseBuilding, in.Street, in.Locality, in.City, in.State, in.Pincode).Scan(
		&a.ID, &a.CustomerUserID, &a.HouseBuilding, &a.Street, &a.Locality, &a.City, &a.State, &a.Pincode, &a.Latitude, &a.Longitude, &a.CreatedAt, &a.UpdatedAt,
	)
	return a, err
}

func (r *PostgresRepository) FindCustomerAddress(ctx context.Context, customerUserID string) (domain.CustomerAddress, error) {
	const q = `SELECT id, customer_user_id, house_building, street, locality, city, state, pincode, latitude, longitude, created_at, updated_at FROM customer_addresses WHERE customer_user_id = $1`
	var a domain.CustomerAddress
	err := r.DB.QueryRowContext(ctx, q, customerUserID).Scan(
		&a.ID, &a.CustomerUserID, &a.HouseBuilding, &a.Street, &a.Locality, &a.City, &a.State, &a.Pincode, &a.Latitude, &a.Longitude, &a.CreatedAt, &a.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.CustomerAddress{}, ErrAddressNotFound
	}
	return a, err
}

func (r *PostgresRepository) DeleteCustomerAddress(ctx context.Context, customerUserID string) error {
	const q = `DELETE FROM customer_addresses WHERE customer_user_id = $1`
	res, err := r.DB.ExecContext(ctx, q, customerUserID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrAddressNotFound
	}
	return nil
}

func (r *PostgresRepository) CreateServicePincode(ctx context.Context, in domain.ServicePincodeInput, createdBy string) (domain.ServicePincode, error) {
	const q = `
		INSERT INTO service_pincodes (pincode, active, created_by, latitude, longitude)
		VALUES ($1, true, $2, $3, $4)
		ON CONFLICT (pincode) DO UPDATE SET active = EXCLUDED.active, latitude = EXCLUDED.latitude, longitude = EXCLUDED.longitude, updated_by = $2
		RETURNING id, pincode, active, latitude, longitude, created_by, updated_by, created_at, updated_at
	`
	var p domain.ServicePincode
	err := r.DB.QueryRowContext(ctx, q, in.Pincode, createdBy, in.Latitude, in.Longitude).Scan(
		&p.ID, &p.Pincode, &p.Active, &p.Latitude, &p.Longitude, &p.CreatedBy, &p.UpdatedBy, &p.CreatedAt, &p.UpdatedAt,
	)
	return p, err
}

func (r *PostgresRepository) FindServicePincode(ctx context.Context, pincode string) (domain.ServicePincode, error) {
	const q = `SELECT id, pincode, active, latitude, longitude, created_by, updated_by, created_at, updated_at FROM service_pincodes WHERE pincode = $1`
	var p domain.ServicePincode
	err := r.DB.QueryRowContext(ctx, q, pincode).Scan(
		&p.ID, &p.Pincode, &p.Active, &p.Latitude, &p.Longitude, &p.CreatedBy, &p.UpdatedBy, &p.CreatedAt, &p.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ServicePincode{}, ErrPincodeNotFound
	}
	return p, err
}

func (r *PostgresRepository) ListServicePincodes(ctx context.Context) ([]domain.ServicePincode, error) {
	const q = `SELECT id, pincode, active, latitude, longitude, created_by, updated_by, created_at, updated_at FROM service_pincodes ORDER BY pincode`
	rows, err := r.DB.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pincodes []domain.ServicePincode
	for rows.Next() {
		var p domain.ServicePincode
		if err := rows.Scan(&p.ID, &p.Pincode, &p.Active, &p.Latitude, &p.Longitude, &p.CreatedBy, &p.UpdatedBy, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		pincodes = append(pincodes, p)
	}
	return pincodes, rows.Err()
}

func (r *PostgresRepository) UpdateServicePincode(ctx context.Context, pincode string, in domain.ServicePincodeUpdate, updatedBy string) (domain.ServicePincode, error) {
	const q = `
		UPDATE service_pincodes SET active = COALESCE($1, active), latitude = COALESCE($4, latitude), longitude = COALESCE($5, longitude), updated_by = $2, updated_at = NOW()
		WHERE pincode = $3
		RETURNING id, pincode, active, latitude, longitude, created_by, updated_by, created_at, updated_at
	`
	var p domain.ServicePincode
	err := r.DB.QueryRowContext(ctx, q, in.Active, updatedBy, pincode, in.Latitude, in.Longitude).Scan(
		&p.ID, &p.Pincode, &p.Active, &p.Latitude, &p.Longitude, &p.CreatedBy, &p.UpdatedBy, &p.CreatedAt, &p.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ServicePincode{}, ErrPincodeNotFound
	}
	return p, err
}

func (r *PostgresRepository) DeleteServicePincode(ctx context.Context, pincode string) error {
	const q = `UPDATE service_pincodes SET active = false, updated_by = $1, updated_at = NOW() WHERE pincode = $2`
	res, err := r.DB.ExecContext(ctx, q, "", pincode)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrPincodeNotFound
	}
	return nil
}

var (
	ErrAddressNotFound = errors.New("customer address not found")
	ErrPincodeNotFound = errors.New("service pincode not found")
)

func IsAddressNotFound(err error) bool {
	return errors.Is(err, ErrAddressNotFound)
}

func IsPincodeNotFound(err error) bool {
	return errors.Is(err, ErrPincodeNotFound)
}

func (r *PostgresRepository) SetDeliveryRate(ctx context.Context, ratePaisePerKm int64, actorID string) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var configID string
	if err := tx.QueryRowContext(ctx, `INSERT INTO delivery_pricing_configs (customer_delivery_rate_paise_per_km, created_by) VALUES ($1, $2) RETURNING id`, ratePaisePerKm, actorID).Scan(&configID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO audit_logs (actor_user_id, actor_type, action, entity_type, entity_id, after_data) VALUES ($1, 'admin', 'delivery_rate.update', 'delivery_pricing_config', $2, jsonb_build_object('rate_paise_per_km', $3::bigint))`, actorID, configID, ratePaisePerKm); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *PostgresRepository) GetDeliveryRate(ctx context.Context) (int64, error) {
	var rate int64
	err := r.DB.QueryRowContext(ctx, `SELECT customer_delivery_rate_paise_per_km FROM delivery_pricing_configs ORDER BY created_at DESC, id DESC LIMIT 1`).Scan(&rate)
	return rate, err
}
