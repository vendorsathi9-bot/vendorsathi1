package storage

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// ObjectStore is the only way onboarding code writes private documents.
// Implementations must fail closed when credentials are absent.
type ObjectStore interface {
	Enabled() bool
	Put(ctx context.Context, objectKey string, content []byte, contentType string) error
}

// Disabled is used when no server-side storage credentials are configured.
// It never writes an object and never returns a key that could be mistaken
// for a successful upload.
type Disabled struct{}

func (Disabled) Enabled() bool { return false }
func (Disabled) Put(context.Context, string, []byte, string) error {
	return fmt.Errorf("private object storage is not configured")
}

type Supabase struct {
	BaseURL    string
	ServiceKey string
	Bucket     string
	HTTPClient *http.Client
}

func normalizeProjectBase(baseURL string) string {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	for _, suffix := range []string{"/rest/v1", "/storage/v1", "/auth/v1"} {
		if strings.HasSuffix(base, suffix) {
			base = strings.TrimRight(strings.TrimSuffix(base, suffix), "/")
		}
	}
	return base
}

func NewSupabase(baseURL, serviceKey, bucket string) *Supabase {
	base := normalizeProjectBase(baseURL)
	// Supabase Storage API is served from <ref>.storage.supabase.co for hosted projects.
	if strings.Contains(base, ".supabase.co") && !strings.Contains(base, ".storage.supabase.co") {
		base = strings.Replace(base, ".supabase.co", ".storage.supabase.co", 1)
	}
	return &Supabase{
		BaseURL:    base,
		ServiceKey: serviceKey,
		Bucket:     bucket,
		HTTPClient: &http.Client{Timeout: 15 * time.Second},
	}
}

func (s *Supabase) Enabled() bool {
	return s != nil && s.BaseURL != "" && s.ServiceKey != "" && s.Bucket != ""
}

func (s *Supabase) Put(ctx context.Context, objectKey string, content []byte, contentType string) error {
	return s.put(ctx, objectKey, content, contentType, false)
}

// PutOverwrite is for the controlled supplied-asset pipeline only. It makes
// re-running the manifest idempotent and is never used for vendor uploads,
// which must not silently replace an existing object.
func (s *Supabase) PutOverwrite(ctx context.Context, objectKey string, content []byte, contentType string) error {
	return s.put(ctx, objectKey, content, contentType, true)
}

func (s *Supabase) put(ctx context.Context, objectKey string, content []byte, contentType string, upsert bool) error {
	if !s.Enabled() {
		return fmt.Errorf("object storage is not configured")
	}
	url := fmt.Sprintf("%s/storage/v1/object/%s/%s", s.BaseURL, urlPathSegment(s.Bucket), urlObjectPath(objectKey))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(content))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+s.ServiceKey)
	req.Header.Set("apikey", s.ServiceKey)
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("x-upsert", map[bool]string{true: "true", false: "false"}[upsert])
	client := s.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("storage request: %w", err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	// Upsert fallback for storage APIs that reject POST+upsert on existing objects.
	if upsert && (resp.StatusCode == 400 || resp.StatusCode == 409) {
		req2, err := http.NewRequestWithContext(ctx, http.MethodPut, url, bytes.NewReader(content))
		if err != nil {
			return err
		}
		req2.Header.Set("Authorization", "Bearer "+s.ServiceKey)
		req2.Header.Set("apikey", s.ServiceKey)
		req2.Header.Set("Content-Type", contentType)
		req2.Header.Set("x-upsert", "true")
		resp2, err := client.Do(req2)
		if err != nil {
			return fmt.Errorf("storage request: %w", err)
		}
		defer resp2.Body.Close()
		_, _ = io.Copy(io.Discard, io.LimitReader(resp2.Body, 4096))
		if resp2.StatusCode >= 200 && resp2.StatusCode < 300 {
			return nil
		}
		return fmt.Errorf("storage rejected upload (status %d)", resp2.StatusCode)
	}
	return fmt.Errorf("storage rejected upload (status %d)", resp.StatusCode)
}

// GenerateAgentLicenceKey never uses a client filename. The extension comes
// only from a validated MIME type decided by the service layer.
func GenerateAgentLicenceKey(userID, extension string) (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return fmt.Sprintf("agent-licences/%s/%s.%s", urlPathSegment(userID), hex.EncodeToString(buf), extension), nil
}

// GenerateProductImageKey never uses a client filename. The extension comes
// only from a validated MIME/magic-byte check in the catalogue service.
func GenerateProductImageKey(vendorID, extension string) (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return fmt.Sprintf("products/%s/%s.%s", urlPathSegment(vendorID), hex.EncodeToString(buf), extension), nil
}

func urlPathSegment(v string) string {
	replacer := strings.NewReplacer("/", "%2F", " ", "%20", "?", "%3F", "#", "%23")
	return replacer.Replace(v)
}

// urlObjectPath keeps generated directory separators intact while escaping
// each individual segment. Supabase Storage addresses objects by path, so
// encoding the whole key would hide the prefix from the bucket.
func urlObjectPath(objectKey string) string {
	parts := strings.Split(objectKey, "/")
	for i, part := range parts {
		parts[i] = urlPathSegment(part)
	}
	return strings.Join(parts, "/")
}
