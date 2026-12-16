package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/audit"
	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/response"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/onboarding/domain"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/onboarding/repository"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/onboarding/storage"
)

const maxLicenceBytes = 5 << 20

type Service struct {
	Repo  repository.Repository
	Store storage.ObjectStore
	Audit audit.Logger
	Now   func() time.Time
}

func New(repo repository.Repository, store storage.ObjectStore, auditLogger audit.Logger) *Service {
	return &Service{Repo: repo, Store: store, Audit: auditLogger, Now: time.Now}
}

func (s *Service) StorageEnabled() bool {
	return s != nil && s.Store != nil && s.Store.Enabled()
}

func (s *Service) SubmitVendorApplication(ctx context.Context, userID string, in domain.VendorApplicationInput, requestID string) (domain.VendorApplication, error) {
	var fields []response.FieldError
	in.BusinessName = strings.TrimSpace(in.BusinessName)
	in.OwnerName = strings.TrimSpace(in.OwnerName)
	in.Phone = strings.TrimSpace(in.Phone)
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	in.BusinessAddress = strings.TrimSpace(in.BusinessAddress)

	if in.BusinessName == "" || len(in.BusinessName) > 180 {
		fields = append(fields, response.FieldError{Field: "business_name", Code: "INVALID_FORMAT", Message: "Business name must be 1 to 180 characters."})
	}
	if in.OwnerName == "" || len(in.OwnerName) > 160 {
		fields = append(fields, response.FieldError{Field: "owner_name", Code: "INVALID_FORMAT", Message: "Owner name must be 1 to 160 characters."})
	}
	if !validPhone(in.Phone) {
		fields = append(fields, response.FieldError{Field: "phone", Code: "INVALID_FORMAT", Message: "Enter a valid phone number."})
	}
	if !validEmail(in.Email) {
		fields = append(fields, response.FieldError{Field: "email", Code: "INVALID_FORMAT", Message: "Enter a valid email address."})
	}
	if in.BusinessAddress == "" {
		fields = append(fields, response.FieldError{Field: "business_address", Code: "REQUIRED", Message: "Business address is required."})
	}
	// PRD §3.5 requires the vendor to select the exact shop location on a map.
	if in.Latitude == nil || in.Longitude == nil {
		fields = append(fields, response.FieldError{Field: "latitude", Code: "REQUIRED", Message: "Select the exact shop location on the map."})
	} else if *in.Latitude < -90 || *in.Latitude > 90 || *in.Longitude < -180 || *in.Longitude > 180 {
		fields = append(fields, response.FieldError{Field: "latitude", Code: "INVALID_FORMAT", Message: "Coordinates are outside valid bounds."})
	}
	if len(fields) > 0 {
		return domain.VendorApplication{}, httpxerrors.Validation(fields)
	}

	v, err := s.Repo.CreateVendorApplication(ctx, userID, in)
	if err != nil {
		return domain.VendorApplication{}, mapRepoError(err, "application")
	}
	_ = s.Audit.Log(ctx, &userID, "vendor", "vendor.application.submit", "vendor", &v.ID, nil,
		map[string]any{"approval_status": v.ApprovalStatus, "business_name": v.BusinessName}, "", requestID)
	return v, nil
}

func (s *Service) GetVendorApplication(ctx context.Context, userID string) (domain.VendorApplication, error) {
	v, err := s.Repo.FindVendorApplicationByOwner(ctx, userID)
	if err != nil {
		return domain.VendorApplication{}, mapRepoError(err, "application")
	}
	return v, nil
}

func (s *Service) GetVendorProfile(ctx context.Context, userID string) (domain.VendorProfile, error) {
	p, err := s.Repo.FindVendorProfileByOwner(ctx, userID)
	if err != nil {
		return domain.VendorProfile{}, mapRepoError(err, "profile")
	}
	return p, nil
}

// GetVendorProfileByID returns a vendor profile by vendors.id. Callers that
// already hold a vendor id (cart/order flows) must not pass it as a user id.
func (s *Service) GetVendorProfileByID(ctx context.Context, vendorID string) (domain.VendorProfile, error) {
	p, err := s.Repo.FindVendorProfileByID(ctx, vendorID)
	if err != nil {
		return domain.VendorProfile{}, mapRepoError(err, "profile")
	}
	return p, nil
}

// requireApprovedVendor resolves status from the database, never from a
// client-supplied role or flag. Only an approved, non-suspended vendor may
// change operating controls (API_SPEC §5.4).
func (s *Service) requireApprovedVendor(ctx context.Context, userID string) (domain.VendorProfile, error) {
	p, err := s.Repo.FindVendorProfileByOwner(ctx, userID)
	if err != nil {
		return domain.VendorProfile{}, mapRepoError(err, "profile")
	}
	if p.ApprovalStatus != domain.StatusApproved {
		return domain.VendorProfile{}, httpxerrors.New(http.StatusForbidden, httpxerrors.CodeForbidden,
			"Only an approved, non-suspended vendor can change operating settings.")
	}
	return p, nil
}

func (s *Service) UpdateVendorProfile(ctx context.Context, userID string, in domain.ProfileUpdate, requestID string) (domain.VendorProfile, error) {
	before, err := s.requireApprovedVendor(ctx, userID)
	if err != nil {
		return domain.VendorProfile{}, err
	}
	var fields []response.FieldError
	if in.BusinessName != nil {
		v := strings.TrimSpace(*in.BusinessName)
		if v == "" || len(v) > 180 {
			fields = append(fields, response.FieldError{Field: "business_name", Code: "INVALID_FORMAT", Message: "Business name must be 1 to 180 characters."})
		} else {
			in.BusinessName = &v
		}
	}
	if in.OwnerName != nil {
		v := strings.TrimSpace(*in.OwnerName)
		if v == "" || len(v) > 160 {
			fields = append(fields, response.FieldError{Field: "owner_name", Code: "INVALID_FORMAT", Message: "Owner name must be 1 to 160 characters."})
		} else {
			in.OwnerName = &v
		}
	}
	if in.Phone != nil {
		v := strings.TrimSpace(*in.Phone)
		if !validPhone(v) {
			fields = append(fields, response.FieldError{Field: "phone", Code: "INVALID_FORMAT", Message: "Enter a valid phone number."})
		} else {
			in.Phone = &v
		}
	}
	if in.Email != nil {
		v := strings.ToLower(strings.TrimSpace(*in.Email))
		if !validEmail(v) {
			fields = append(fields, response.FieldError{Field: "email", Code: "INVALID_FORMAT", Message: "Enter a valid email address."})
		} else {
			in.Email = &v
		}
	}
	if in.BusinessAddress != nil {
		v := strings.TrimSpace(*in.BusinessAddress)
		if v == "" {
			fields = append(fields, response.FieldError{Field: "business_address", Code: "REQUIRED", Message: "Business address is required."})
		} else {
			in.BusinessAddress = &v
		}
	}
	// Coordinates are a pair: changing one without the other is rejected.
	if (in.Latitude == nil) != (in.Longitude == nil) {
		fields = append(fields, response.FieldError{Field: "latitude", Code: "INVALID_FORMAT", Message: "Latitude and longitude must be supplied together."})
	}
	if in.Latitude != nil && in.Longitude != nil &&
		(*in.Latitude < -90 || *in.Latitude > 90 || *in.Longitude < -180 || *in.Longitude > 180) {
		fields = append(fields, response.FieldError{Field: "latitude", Code: "INVALID_FORMAT", Message: "Coordinates are outside valid bounds."})
	}
	if len(fields) > 0 {
		return domain.VendorProfile{}, httpxerrors.Validation(fields)
	}
	after, err := s.Repo.UpdateVendorProfile(ctx, userID, in)
	if err != nil {
		return domain.VendorProfile{}, err
	}
	_ = s.Audit.Log(ctx, &userID, "vendor", "vendor.profile.update", "vendor", &after.ID,
		map[string]any{"business_name": before.BusinessName, "phone": before.Phone},
		map[string]any{"business_name": after.BusinessName, "phone": after.Phone}, "", requestID)
	return after, nil
}

func (s *Service) SetVendorAvailability(ctx context.Context, userID, status, requestID string) (domain.VendorProfile, error) {
	before, err := s.requireApprovedVendor(ctx, userID)
	if err != nil {
		return domain.VendorProfile{}, err
	}
	if status != domain.Online && status != domain.Offline {
		return domain.VendorProfile{}, httpxerrors.Validation([]response.FieldError{{
			Field: "status", Code: "INVALID_FORMAT", Message: "Status must be online or offline.",
		}})
	}
	after, err := s.Repo.SetVendorAvailability(ctx, userID, status)
	if err != nil {
		return domain.VendorProfile{}, err
	}
	_ = s.Audit.Log(ctx, &userID, "vendor", "vendor.availability.update", "vendor", &after.ID,
		map[string]any{"online_status": before.OnlineStatus}, map[string]any{"online_status": after.OnlineStatus}, "", requestID)
	return after, nil
}

func (s *Service) SetVendorFulfilment(ctx context.Context, userID string, delivery, pickup bool, requestID string) (domain.VendorProfile, error) {
	before, err := s.requireApprovedVendor(ctx, userID)
	if err != nil {
		return domain.VendorProfile{}, err
	}
	after, err := s.Repo.SetVendorFulfilment(ctx, userID, delivery, pickup)
	if err != nil {
		return domain.VendorProfile{}, err
	}
	_ = s.Audit.Log(ctx, &userID, "vendor", "vendor.fulfilment.update", "vendor", &after.ID,
		map[string]any{"delivery_enabled": before.DeliveryEnabled, "pickup_enabled": before.PickupEnabled},
		map[string]any{"delivery_enabled": delivery, "pickup_enabled": pickup}, "", requestID)
	return after, nil
}

func (s *Service) GetVendorDetail(ctx context.Context, id string) (domain.VendorApplicationDetail, error) {
	v, err := s.Repo.FindVendorByID(ctx, id)
	if err != nil {
		return domain.VendorApplicationDetail{}, mapRepoError(err, "application")
	}
	return v, nil
}

func (s *Service) ListVendors(ctx context.Context, status string, limit int, cursorRaw string, search ...string) ([]domain.VendorApplication, domain.Pagination, error) {
	filter, err := buildFilter(status, limit, cursorRaw)
	if err != nil {
		return nil, domain.Pagination{}, err
	}
	if len(search) > 0 {
		filter.Query = strings.TrimSpace(search[0])
		if len(filter.Query) > 100 {
			return nil, domain.Pagination{}, httpxerrors.New(http.StatusBadRequest, "VALIDATION_ERROR", "Search is too long")
		}
	}
	items, hasMore, err := s.Repo.ListVendors(ctx, filter)
	if err != nil {
		return nil, domain.Pagination{}, err
	}
	return items, pagination(filter, items, hasMore), nil
}

func (s *Service) DecideVendor(ctx context.Context, id, actorID, decision, reason, requestID string) (domain.VendorApplicationDetail, error) {
	if err := validateDecision(decision, reason); err != nil {
		return domain.VendorApplicationDetail{}, err
	}
	before, err := s.Repo.FindVendorByID(ctx, id)
	if err != nil {
		return domain.VendorApplicationDetail{}, mapRepoError(err, "application")
	}
	after, err := s.Repo.DecideVendor(ctx, id, actorID, decision, reason)
	if err != nil {
		return domain.VendorApplicationDetail{}, mapRepoError(err, "application")
	}
	_ = s.Audit.Log(ctx, &actorID, "admin", "vendor.application.decision", "vendor", &id,
		map[string]any{"approval_status": before.ApprovalStatus},
		map[string]any{"approval_status": after.ApprovalStatus, "decision": decision}, reason, requestID)
	return after, nil
}

func (s *Service) UploadAgentLicence(ctx context.Context, userID, declaredContentType string, content []byte, requestID string) (domain.DocumentUpload, error) {
	if s.Store == nil || !s.Store.Enabled() {
		return domain.DocumentUpload{}, httpxerrors.New(httpStatusServiceUnavailable, httpxerrors.CodeServiceUnavailable,
			"Private document storage is not configured. Licence upload is unavailable.")
	}
	if len(content) == 0 || len(content) > maxLicenceBytes {
		return domain.DocumentUpload{}, httpxerrors.Validation([]response.FieldError{{
			Field: "licence", Code: "INVALID_SIZE", Message: "Licence file must be between 1 byte and 5 MiB.",
		}})
	}
	extension, ok := validatedExtension(declaredContentType, content)
	if !ok {
		return domain.DocumentUpload{}, httpxerrors.Validation([]response.FieldError{{
			Field: "licence", Code: "INVALID_TYPE", Message: "Only JPEG, PNG or PDF licence files are accepted.",
		}})
	}
	key, err := storage.GenerateAgentLicenceKey(userID, extension)
	if err != nil {
		return domain.DocumentUpload{}, err
	}
	if err := s.Store.Put(ctx, key, content, declaredContentType); err != nil {
		// Provider details are logged as a sanitised event, never returned.
		_ = s.Audit.Log(ctx, &userID, "system", "agent.licence.upload_failed", "document", nil, nil, nil, "storage_put_failed", requestID)
		return domain.DocumentUpload{}, httpxerrors.New(httpStatusServiceUnavailable, httpxerrors.CodeServiceUnavailable,
			"Licence upload is temporarily unavailable. Please retry.")
	}
	d, err := s.Repo.CreateDocumentUpload(ctx, userID, domain.PurposeAgentLicence, key, declaredContentType, len(content))
	if err != nil {
		return domain.DocumentUpload{}, mapRepoError(err, "document")
	}
	_ = s.Audit.Log(ctx, &userID, "agent", "agent.licence.upload", "document", &d.ID, nil,
		map[string]any{"purpose": d.Purpose, "content_type": d.ContentType, "byte_size": d.ByteSize}, "", requestID)
	return d, nil
}

func (s *Service) SubmitAgentApplication(ctx context.Context, userID string, in domain.AgentApplicationInput, requestID string) (domain.AgentApplication, error) {
	var fields []response.FieldError
	in.Name = strings.TrimSpace(in.Name)
	in.Phone = strings.TrimSpace(in.Phone)
	in.Address = strings.TrimSpace(in.Address)
	in.LicenceNumber = strings.TrimSpace(in.LicenceNumber)
	in.LicenceDocumentKey = strings.TrimSpace(in.LicenceDocumentKey)

	if in.Name == "" || len(in.Name) > 160 {
		fields = append(fields, response.FieldError{Field: "name", Code: "INVALID_FORMAT", Message: "Name must be 1 to 160 characters."})
	}
	if !validPhone(in.Phone) {
		fields = append(fields, response.FieldError{Field: "phone", Code: "INVALID_FORMAT", Message: "Enter a valid phone number."})
	}
	if in.Address == "" {
		fields = append(fields, response.FieldError{Field: "address", Code: "REQUIRED", Message: "Address is required."})
	}
	if in.LicenceNumber == "" || len(in.LicenceNumber) > 100 {
		fields = append(fields, response.FieldError{Field: "licence_number", Code: "INVALID_FORMAT", Message: "Licence number must be 1 to 100 characters."})
	}
	if in.LicenceDocumentKey == "" || !strings.HasPrefix(in.LicenceDocumentKey, "agent-licences/") {
		fields = append(fields, response.FieldError{Field: "licence_document_key", Code: "INVALID_FORMAT", Message: "Upload the licence through the server-issued upload flow."})
	}
	if len(fields) > 0 {
		return domain.AgentApplication{}, httpxerrors.Validation(fields)
	}

	a, err := s.Repo.CreateAgentApplication(ctx, userID, in)
	if err != nil {
		if errors.Is(err, repository.ErrDocumentNotFound) {
			return domain.AgentApplication{}, httpxerrors.Validation([]response.FieldError{{
				Field: "licence_document_key", Code: "NOT_FOUND", Message: "The licence document was not uploaded for this account.",
			}})
		}
		return domain.AgentApplication{}, mapRepoError(err, "application")
	}
	_ = s.Audit.Log(ctx, &userID, "agent", "agent.application.submit", "agent", &a.ID, nil,
		map[string]any{"approval_status": a.ApprovalStatus}, "", requestID)
	return a, nil
}

func (s *Service) GetAgentApplication(ctx context.Context, userID string) (domain.AgentApplication, error) {
	a, err := s.Repo.FindAgentApplicationByUser(ctx, userID)
	if err != nil {
		return domain.AgentApplication{}, mapRepoError(err, "application")
	}
	return a, nil
}

func (s *Service) GetAgentDetail(ctx context.Context, id string, downloadAvailable bool) (domain.AgentApplicationDetail, error) {
	a, err := s.Repo.FindAgentByID(ctx, id)
	if err != nil {
		return domain.AgentApplicationDetail{}, mapRepoError(err, "application")
	}
	a.LicenceDownloadAvailable = downloadAvailable && s.StorageEnabled()
	return a, nil
}

func (s *Service) ListAgents(ctx context.Context, status string, limit int, cursorRaw string, search ...string) ([]domain.AgentApplication, domain.Pagination, error) {
	filter, err := buildFilter(status, limit, cursorRaw)
	if err != nil {
		return nil, domain.Pagination{}, err
	}
	if len(search) > 0 {
		filter.Query = strings.TrimSpace(search[0])
		if len(filter.Query) > 100 {
			return nil, domain.Pagination{}, httpxerrors.New(http.StatusBadRequest, "VALIDATION_ERROR", "Search is too long")
		}
	}
	items, hasMore, err := s.Repo.ListAgents(ctx, filter)
	if err != nil {
		return nil, domain.Pagination{}, err
	}
	return items, AgentPagination(filter, items, hasMore), nil
}

func (s *Service) DecideAgent(ctx context.Context, id, actorID, decision, reason, requestID string) (domain.AgentApplicationDetail, error) {
	if err := validateDecision(decision, reason); err != nil {
		return domain.AgentApplicationDetail{}, err
	}
	before, err := s.Repo.FindAgentByID(ctx, id)
	if err != nil {
		return domain.AgentApplicationDetail{}, mapRepoError(err, "application")
	}
	after, err := s.Repo.DecideAgent(ctx, id, actorID, decision, reason)
	if err != nil {
		return domain.AgentApplicationDetail{}, mapRepoError(err, "application")
	}
	_ = s.Audit.Log(ctx, &actorID, "admin", "agent.application.decision", "agent", &id,
		map[string]any{"approval_status": before.ApprovalStatus},
		map[string]any{"approval_status": after.ApprovalStatus, "decision": decision}, reason, requestID)
	return after, nil
}

const httpStatusServiceUnavailable = 503

func validateDecision(decision, reason string) error {
	switch decision {
	case domain.DecisionApprove, domain.DecisionSuspend, domain.DecisionReactivate, domain.DecisionReject:
	default:
		return httpxerrors.Validation([]response.FieldError{{Field: "decision", Code: "INVALID_FORMAT", Message: "Unknown decision."}})
	}
	if decision == domain.DecisionReject && strings.TrimSpace(reason) == "" {
		return httpxerrors.Validation([]response.FieldError{{Field: "reason", Code: "REQUIRED", Message: "A rejection reason is required."}})
	}
	return nil
}

func buildFilter(status string, limit int, cursorRaw string) (domain.ListFilter, error) {
	f := domain.ListFilter{Status: strings.TrimSpace(status), Limit: limit}
	if f.Limit <= 0 {
		f.Limit = 20
	}
	if f.Limit > 100 {
		return f, httpxerrors.Validation([]response.FieldError{{Field: "limit", Code: "INVALID_FORMAT", Message: "Limit must be between 1 and 100."}})
	}
	switch f.Status {
	case "", domain.StatusPendingReview, domain.StatusApproved, domain.StatusRejected, domain.StatusSuspended:
	default:
		return f, httpxerrors.Validation([]response.FieldError{{Field: "status", Code: "INVALID_FORMAT", Message: "Unknown status filter."}})
	}
	if cursorRaw != "" {
		decoded, err := base64.RawURLEncoding.DecodeString(cursorRaw)
		if err != nil {
			return f, httpxerrors.Validation([]response.FieldError{{Field: "cursor", Code: "INVALID_FORMAT", Message: "Invalid cursor."}})
		}
		var c domain.Cursor
		if err := json.Unmarshal(decoded, &c); err != nil || c.ID == "" || c.CreatedAt.IsZero() {
			return f, httpxerrors.Validation([]response.FieldError{{Field: "cursor", Code: "INVALID_FORMAT", Message: "Invalid cursor."}})
		}
		f.Cursor = &c
	}
	return f, nil
}

func pagination(f domain.ListFilter, items []domain.VendorApplication, hasMore bool) domain.Pagination {
	p := domain.Pagination{Limit: f.Limit, HasMore: hasMore}
	if hasMore && len(items) > 0 {
		last := items[len(items)-1]
		encoded, err := json.Marshal(domain.Cursor{CreatedAt: last.CreatedAt, ID: last.ID})
		if err == nil {
			next := base64.RawURLEncoding.EncodeToString(encoded)
			p.NextCursor = &next
		}
	}
	return p
}

// Agent lists share the same pagination shape; convert without duplicating logic.
func AgentPagination(f domain.ListFilter, items []domain.AgentApplication, hasMore bool) domain.Pagination {
	p := domain.Pagination{Limit: f.Limit, HasMore: hasMore}
	if hasMore && len(items) > 0 {
		last := items[len(items)-1]
		encoded, err := json.Marshal(domain.Cursor{CreatedAt: last.CreatedAt, ID: last.ID})
		if err == nil {
			next := base64.RawURLEncoding.EncodeToString(encoded)
			p.NextCursor = &next
		}
	}
	return p
}

func mapRepoError(err error, entity string) error {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return httpxerrors.New(404, httpxerrors.CodeNotFound, entity+" not found.")
	case errors.Is(err, repository.ErrConflict):
		return httpxerrors.New(409, httpxerrors.CodeConflict, "An application already exists for this account.")
	case errors.Is(err, repository.ErrInvalidTransition):
		return httpxerrors.New(409, httpxerrors.CodeConflict, "This application is not in a state that allows the requested action.")
	default:
		return err
	}
}

func validPhone(v string) bool {
	if len(v) < 7 || len(v) > 20 {
		return false
	}
	for _, r := range v {
		if (r >= '0' && r <= '9') || r == '+' || r == ' ' || r == '-' || r == '(' || r == ')' {
			continue
		}
		return false
	}
	digits := 0
	for _, r := range v {
		if r >= '0' && r <= '9' {
			digits++
		}
	}
	return digits >= 7
}

func validEmail(v string) bool {
	if v == "" || len(v) > 320 {
		return false
	}
	_, err := mail.ParseAddress(v)
	return err == nil && strings.Contains(v, "@")
}

func validatedExtension(contentType string, content []byte) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(strings.Split(contentType, ";")[0])) {
	case "image/jpeg":
		if len(content) >= 3 && content[0] == 0xFF && content[1] == 0xD8 && content[2] == 0xFF {
			return "jpg", true
		}
	case "image/png":
		if len(content) >= 8 && string(content[:8]) == "\x89PNG\r\n\x1a\n" {
			return "png", true
		}
	case "application/pdf":
		if len(content) >= 5 && string(content[:5]) == "%PDF-" {
			return "pdf", true
		}
	}
	return "", false
}
