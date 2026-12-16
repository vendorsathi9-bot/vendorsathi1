package service

import (
	"context"
	"strings"
	"testing"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/audit"
	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/onboarding/domain"
)

func zeroAudit() audit.Logger { return audit.Logger{} }

func fieldNames(err error) map[string]bool {
	out := map[string]bool{}
	var apiErr *httpxerrors.APIError
	if !asAPIError(err, &apiErr) {
		return out
	}
	for _, f := range apiErr.FieldErrors {
		out[f.Field] = true
	}
	return out
}

func asAPIError(err error, target **httpxerrors.APIError) bool {
	if e, ok := err.(*httpxerrors.APIError); ok {
		*target = e
		return true
	}
	return false
}

func TestSubmitVendorApplicationValidation(t *testing.T) {
	s := New(nil, nil, zeroAudit())
	_, err := s.SubmitVendorApplication(context.Background(), "user-1", domain.VendorApplicationInput{}, "req")
	fields := fieldNames(err)
	for _, want := range []string{"business_name", "owner_name", "phone", "email", "business_address", "latitude"} {
		if !fields[want] {
			t.Errorf("expected field error for %s; got %v", want, fields)
		}
	}
	lat, lon := 120.0, 76.0
	_, err = s.SubmitVendorApplication(context.Background(), "user-1", domain.VendorApplicationInput{
		BusinessName: "Shop", OwnerName: "Owner", Phone: "+919999999999", Email: "shop@example.test",
		BusinessAddress: "Address", Latitude: &lat, Longitude: &lon,
	}, "req")
	if !fieldNames(err)["latitude"] {
		t.Fatalf("out-of-range latitude should be rejected: %v", err)
	}
}

func TestSubmitAgentApplicationRejectsClientSuppliedURL(t *testing.T) {
	s := New(nil, nil, zeroAudit())
	_, err := s.SubmitAgentApplication(context.Background(), "user-1", domain.AgentApplicationInput{
		Name: "Agent", Phone: "+919999999999", Address: "Address", LicenceNumber: "DL-1",
		LicenceDocumentKey: "https://example.test/licence.png",
	}, "req")
	if !fieldNames(err)["licence_document_key"] {
		t.Fatalf("arbitrary URL should be rejected: %v", err)
	}
}

func TestValidatedExtensionChecksMagicBytes(t *testing.T) {
	cases := []struct {
		name        string
		contentType string
		content     []byte
		want        string
		ok          bool
	}{
		{"jpeg", "image/jpeg", []byte{0xFF, 0xD8, 0xFF, 0xE0}, "jpg", true},
		{"png", "image/png", []byte("\x89PNG\r\n\x1a\nmore"), "png", true},
		{"pdf", "application/pdf", []byte("%PDF-1.4"), "pdf", true},
		{"lie", "image/png", []byte("%PDF-1.4"), "", false},
		{"empty", "application/pdf", nil, "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := validatedExtension(tc.contentType, tc.content)
			if got != tc.want || ok != tc.ok {
				t.Fatalf("got (%q,%v), want (%q,%v)", got, ok, tc.want, tc.ok)
			}
		})
	}
}

func TestUploadRejectedWhenStorageDisabled(t *testing.T) {
	s := New(nil, nil, zeroAudit())
	_, err := s.UploadAgentLicence(context.Background(), "user-1", "image/png", []byte("x"), "req")
	apiErr, ok := err.(*httpxerrors.APIError)
	if !ok || apiErr.Status != 503 || !strings.Contains(apiErr.Message, "not configured") {
		t.Fatalf("expected fail-closed 503, got %v", err)
	}
}

func TestBuildFilterValidation(t *testing.T) {
	if _, err := buildFilter("unknown", 20, ""); err == nil {
		t.Fatal("unknown status accepted")
	}
	if _, err := buildFilter("", 101, ""); err == nil {
		t.Fatal("limit over maximum accepted")
	}
	if _, err := buildFilter("", 20, "not-base64"); err == nil {
		t.Fatal("malformed cursor accepted")
	}
	f, err := buildFilter("", 0, "")
	if err != nil || f.Limit != 20 {
		t.Fatalf("default limit: %+v %v", f, err)
	}
}
