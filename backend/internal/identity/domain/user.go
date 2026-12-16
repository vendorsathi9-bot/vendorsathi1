package domain

import "time"

type User struct {
	ID                string    `json:"id"`
	Name              string    `json:"name"`
	Email             string    `json:"email"`
	Phone             *string   `json:"phone,omitempty"`
	PasswordHash      string    `json:"-"`
	EmailVerified     bool      `json:"email_verified"`
	Status            string    `json:"-"`
	PreferredLanguage string    `json:"preferred_language,omitempty"`
	Roles             []string  `json:"roles"`
	CreatedAt         time.Time `json:"-"`
	UpdatedAt         time.Time `json:"-"`
}

type Session struct {
	ID               string
	UserID           string
	RefreshTokenHash string
	ExpiresAt        time.Time
	RevokedAt        *time.Time
	CreatedAt        time.Time
}

type EmailActionToken struct {
	ID         string
	UserID     string
	Purpose    string
	TokenHash  string
	ExpiresAt  time.Time
	ConsumedAt *time.Time
	CreatedAt  time.Time
}

const (
	StatusActive    = "active"
	StatusSuspended = "suspended"

	RoleCustomer      = "customer"
	RoleVendor        = "vendor"
	RoleDeliveryAgent = "delivery_agent"
	RoleSuperAdmin    = "super_admin"

	TokenPurposeVerifyEmail   = "verify_email"
	TokenPurposeResetPassword = "reset_password"
)
