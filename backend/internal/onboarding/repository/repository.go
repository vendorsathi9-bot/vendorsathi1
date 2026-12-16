package repository

import (
	"context"
	"errors"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/onboarding/domain"
)

var (
	ErrNotFound          = errors.New("onboarding: not found")
	ErrConflict          = errors.New("onboarding: conflict")
	ErrInvalidTransition = errors.New("onboarding: invalid transition")
	ErrDocumentNotFound  = errors.New("onboarding: document key not available")
)

type Repository interface {
	CreateVendorApplication(ctx context.Context, ownerUserID string, in domain.VendorApplicationInput) (domain.VendorApplication, error)
	FindVendorApplicationByOwner(ctx context.Context, ownerUserID string) (domain.VendorApplication, error)
	FindVendorProfileByOwner(ctx context.Context, ownerUserID string) (domain.VendorProfile, error)
	FindVendorProfileByID(ctx context.Context, vendorID string) (domain.VendorProfile, error)
	UpdateVendorProfile(ctx context.Context, ownerUserID string, in domain.ProfileUpdate) (domain.VendorProfile, error)
	SetVendorAvailability(ctx context.Context, ownerUserID, status string) (domain.VendorProfile, error)
	SetVendorFulfilment(ctx context.Context, ownerUserID string, delivery, pickup bool) (domain.VendorProfile, error)
	FindVendorByID(ctx context.Context, id string) (domain.VendorApplicationDetail, error)
	ListVendors(ctx context.Context, filter domain.ListFilter) ([]domain.VendorApplication, bool, error)
	DecideVendor(ctx context.Context, id, actorUserID, decision, reason string) (domain.VendorApplicationDetail, error)

	CreateDocumentUpload(ctx context.Context, ownerUserID, purpose, objectKey, contentType string, byteSize int) (domain.DocumentUpload, error)
	CreateAgentApplication(ctx context.Context, userID string, in domain.AgentApplicationInput) (domain.AgentApplication, error)
	FindAgentApplicationByUser(ctx context.Context, userID string) (domain.AgentApplication, error)
	FindAgentByID(ctx context.Context, id string) (domain.AgentApplicationDetail, error)
	ListAgents(ctx context.Context, filter domain.ListFilter) ([]domain.AgentApplication, bool, error)
	DecideAgent(ctx context.Context, id, actorUserID, decision, reason string) (domain.AgentApplicationDetail, error)
}
