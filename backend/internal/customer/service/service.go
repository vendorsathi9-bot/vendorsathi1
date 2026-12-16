package service

import (
	"context"
	"database/sql"
	"net/http"
	"regexp"
	"strings"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/audit"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/customer/domain"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/customer/repository"
	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/response"
)

const (
	indianPincodePattern = `^\d{6}$`
)

var pincodeRegex = regexp.MustCompile(indianPincodePattern)

type Service struct {
	Repo  repository.Repository
	Audit audit.Logger
}

func New(repo repository.Repository, auditLogger audit.Logger) *Service {
	return &Service{Repo: repo, Audit: auditLogger}
}

func (s *Service) UpdateCustomerName(ctx context.Context, customerUserID, name string) error {
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > 160 {
		return httpxerrors.Validation([]response.FieldError{{Field: "name", Code: "INVALID_FORMAT", Message: "Name is required (max 160 characters)."}})
	}
	return s.Repo.UpdateCustomerName(ctx, customerUserID, name)
}

func validateAddressInput(in domain.AddressInput) []response.FieldError {
	var fields []response.FieldError
	in.HouseBuilding = strings.TrimSpace(in.HouseBuilding)
	if in.HouseBuilding == "" || len(in.HouseBuilding) > 200 {
		fields = append(fields, response.FieldError{Field: "house_building", Code: "INVALID_FORMAT", Message: "House/building is required (max 200 chars)."})
	}
	in.Street = strings.TrimSpace(in.Street)
	if in.Street == "" || len(in.Street) > 200 {
		fields = append(fields, response.FieldError{Field: "street", Code: "INVALID_FORMAT", Message: "Street is required (max 200 chars)."})
	}
	in.Locality = strings.TrimSpace(in.Locality)
	if in.Locality == "" || len(in.Locality) > 160 {
		fields = append(fields, response.FieldError{Field: "locality", Code: "INVALID_FORMAT", Message: "Locality is required (max 160 chars)."})
	}
	in.City = strings.TrimSpace(in.City)
	if in.City == "" || len(in.City) > 120 {
		fields = append(fields, response.FieldError{Field: "city", Code: "INVALID_FORMAT", Message: "City is required (max 120 chars)."})
	}
	in.State = strings.TrimSpace(in.State)
	if in.State == "" || len(in.State) > 120 {
		fields = append(fields, response.FieldError{Field: "state", Code: "INVALID_FORMAT", Message: "State is required (max 120 chars)."})
	}
	in.Pincode = strings.TrimSpace(in.Pincode)
	if in.Pincode == "" || !pincodeRegex.MatchString(in.Pincode) {
		fields = append(fields, response.FieldError{Field: "pincode", Code: "INVALID_FORMAT", Message: "Pincode must be a valid 6-digit Indian pincode."})
	}
	return fields
}

func (s *Service) UpsertAddress(ctx context.Context, customerUserID string, in domain.AddressInput, requestID string) (domain.CustomerAddress, error) {
	if fields := validateAddressInput(in); len(fields) > 0 {
		return domain.CustomerAddress{}, httpxerrors.Validation(fields)
	}

	// Check pincode is serviceable
	pincode, err := s.Repo.FindServicePincode(ctx, in.Pincode)
	if err != nil {
		if repository.IsPincodeNotFound(err) {
			return domain.CustomerAddress{}, httpxerrors.New(http.StatusUnprocessableEntity, httpxerrors.Code("UNSERVICEABLE_PINCODE"), "This pincode is not serviceable.")
		}
		return domain.CustomerAddress{}, err
	}
	if !pincode.Active {
		return domain.CustomerAddress{}, httpxerrors.New(http.StatusUnprocessableEntity, httpxerrors.Code("UNSERVICEABLE_PINCODE"), "This pincode is not serviceable.")
	}

	addr, err := s.Repo.UpsertCustomerAddress(ctx, customerUserID, in)
	if err != nil {
		return domain.CustomerAddress{}, err
	}

	_ = s.Audit.Log(ctx, &customerUserID, "customer", "address.upsert", "customer_address", &addr.ID, nil,
		map[string]any{"pincode": addr.Pincode, "city": addr.City}, "", requestID)
	return addr, nil
}

func (s *Service) GetAddress(ctx context.Context, customerUserID string) (domain.CustomerAddress, error) {
	addr, err := s.Repo.FindCustomerAddress(ctx, customerUserID)
	if err != nil {
		if repository.IsAddressNotFound(err) {
			return domain.CustomerAddress{}, httpxerrors.New(http.StatusNotFound, httpxerrors.CodeNotFound, "No address saved.")
		}
		return domain.CustomerAddress{}, err
	}
	return addr, nil
}

// WeatherCoordinates uses the saved address, falling back to its configured
// service-pincode centre when an exact customer coordinate is unavailable.
func (s *Service) WeatherCoordinates(ctx context.Context, userID string) (float64, float64, string, error) {
	addr, err := s.GetAddress(ctx, userID)
	if err != nil {
		return 0, 0, "", err
	}
	if addr.Latitude != nil && addr.Longitude != nil {
		return *addr.Latitude, *addr.Longitude, addr.Pincode, nil
	}
	pin, err := s.Repo.FindServicePincode(ctx, addr.Pincode)
	if err != nil {
		return 0, 0, "", err
	}
	if pin.Latitude == nil || pin.Longitude == nil {
		return 0, 0, "", httpxerrors.New(http.StatusUnprocessableEntity, httpxerrors.Code("WEATHER_LOCATION_UNAVAILABLE"), "Weather location is unavailable for this pincode")
	}
	return *pin.Latitude, *pin.Longitude, addr.Pincode, nil
}

func (s *Service) DeleteAddress(ctx context.Context, customerUserID string, requestID string) error {
	// TODO: check for active orders that would block deletion
	err := s.Repo.DeleteCustomerAddress(ctx, customerUserID)
	if err != nil {
		if repository.IsAddressNotFound(err) {
			return httpxerrors.New(http.StatusNotFound, httpxerrors.CodeNotFound, "No address to delete.")
		}
		return err
	}
	_ = s.Audit.Log(ctx, &customerUserID, "customer", "address.delete", "customer_address", nil, nil, nil, "", requestID)
	return nil
}

func validateServicePincodeInput(in domain.ServicePincodeInput) []response.FieldError {
	var fields []response.FieldError
	in.Pincode = strings.TrimSpace(in.Pincode)
	if in.Pincode == "" || !pincodeRegex.MatchString(in.Pincode) {
		fields = append(fields, response.FieldError{Field: "pincode", Code: "INVALID_FORMAT", Message: "Pincode must be a valid 6-digit Indian pincode."})
	}
	if (in.Latitude == nil) != (in.Longitude == nil) || in.Latitude != nil && (*in.Latitude < -90 || *in.Latitude > 90 || *in.Longitude < -180 || *in.Longitude > 180) {
		fields = append(fields, response.FieldError{Field: "location", Code: "INVALID_FORMAT", Message: "Valid latitude and longitude must be supplied together."})
	}
	return fields
}

func (s *Service) CreateServicePincode(ctx context.Context, in domain.ServicePincodeInput, actorID, requestID string) (domain.ServicePincode, error) {
	if fields := validateServicePincodeInput(in); len(fields) > 0 {
		return domain.ServicePincode{}, httpxerrors.Validation(fields)
	}
	p, err := s.Repo.CreateServicePincode(ctx, in, actorID)
	if err != nil {
		return domain.ServicePincode{}, err
	}
	_ = s.Audit.Log(ctx, &actorID, "admin", "service_pincode.create", "service_pincode", &p.ID, nil,
		map[string]any{"pincode": p.Pincode, "active": p.Active}, "", requestID)
	return p, nil
}

func (s *Service) ListServicePincodes(ctx context.Context) ([]domain.ServicePincode, error) {
	return s.Repo.ListServicePincodes(ctx)
}

func (s *Service) GetServicePincode(ctx context.Context, pincode string) (domain.ServicePincode, error) {
	p, err := s.Repo.FindServicePincode(ctx, pincode)
	if err != nil {
		if repository.IsPincodeNotFound(err) {
			return domain.ServicePincode{}, httpxerrors.New(http.StatusNotFound, httpxerrors.CodeNotFound, "Pincode not found.")
		}
		return domain.ServicePincode{}, err
	}
	return p, nil
}

func (s *Service) UpdateServicePincode(ctx context.Context, pincode string, in domain.ServicePincodeUpdate, actorID, requestID string) (domain.ServicePincode, error) {
	if fields := validateServicePincodeInput(domain.ServicePincodeInput{Pincode: pincode, Latitude: in.Latitude, Longitude: in.Longitude}); len(fields) > 0 {
		return domain.ServicePincode{}, httpxerrors.Validation(fields)
	}
	p, err := s.Repo.UpdateServicePincode(ctx, pincode, in, actorID)
	if err != nil {
		if repository.IsPincodeNotFound(err) {
			return domain.ServicePincode{}, httpxerrors.New(http.StatusNotFound, httpxerrors.CodeNotFound, "Pincode not found.")
		}
		return domain.ServicePincode{}, err
	}
	_ = s.Audit.Log(ctx, &actorID, "admin", "service_pincode.update", "service_pincode", &p.ID,
		map[string]any{"active": !p.Active}, map[string]any{"active": p.Active}, "", requestID)
	return p, nil
}

func (s *Service) DeleteServicePincode(ctx context.Context, pincode, actorID, requestID string) error {
	err := s.Repo.DeleteServicePincode(ctx, pincode)
	if err != nil {
		if repository.IsPincodeNotFound(err) {
			return httpxerrors.New(http.StatusNotFound, httpxerrors.CodeNotFound, "Pincode not found.")
		}
		return err
	}
	_ = s.Audit.Log(ctx, &actorID, "admin", "service_pincode.delete", "service_pincode", nil, nil, nil, "", requestID)
	return nil
}

func (s *Service) CheckServiceability(ctx context.Context, pincode string) (domain.ServiceabilityResponse, error) {
	p, err := s.Repo.FindServicePincode(ctx, pincode)
	if err != nil {
		if repository.IsPincodeNotFound(err) {
			return domain.ServiceabilityResponse{Pincode: pincode, Serviceable: false}, nil
		}
		return domain.ServiceabilityResponse{}, err
	}
	resp := domain.ServiceabilityResponse{Pincode: pincode, Serviceable: p.Active}
	if p.Active {
		// Delivery rate per km in paise would come from admin settings; for now omit
		// resp.DeliveryRate = ...
	}
	return resp, nil
}

func (s *Service) SetDeliveryRate(ctx context.Context, ratePaisePerKm int64, actorID string) error {
	if ratePaisePerKm < 0 || ratePaisePerKm > 10000000 {
		return httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid delivery rate.")
	}
	return s.Repo.SetDeliveryRate(ctx, ratePaisePerKm, actorID)
}

func (s *Service) GetDeliveryRate(ctx context.Context) (*int64, error) {
	rate, err := s.Repo.GetDeliveryRate(ctx)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &rate, nil
}
