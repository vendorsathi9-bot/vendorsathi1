// Package storageurls resolves runtime delivery URLs for stored objects.
//
// Only explicitly public product-object prefixes are resolvable. Private
// document prefixes (agent licences) can never be turned into a public URL,
// even if a caller supplies a syntactically valid key.
package storageurls

import (
	"regexp"
	"strings"
)

const publicObjectPath = "/storage/v1/object/public/"

var (
	bucketPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*$`)
	// Generated vendor uploads: products/<vendor-uuid>/<random>.<ext>.
	// Supplied, owner-approved assets: supplied/<class>/<filename>.webp.
	publicKeyPattern = regexp.MustCompile(`^(?:products/[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}|supplied/(?:hero|category|product|vendor|illustration))/[a-z0-9][a-z0-9._-]*\.(?:jpg|jpeg|png|webp)$`)
)

// Resolver builds public delivery URLs from server-side configuration. A
// zero-value or nil Resolver is fail-closed and returns an empty string.
type Resolver struct {
	BaseURL       string
	ProductBucket string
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

func New(baseURL, productBucket string) *Resolver {
	base := normalizeProjectBase(baseURL)
	if strings.Contains(base, ".supabase.co") && !strings.Contains(base, ".storage.supabase.co") {
		base = strings.Replace(base, ".supabase.co", ".storage.supabase.co", 1)
	}
	return &Resolver{BaseURL: base, ProductBucket: productBucket}
}

// IsPublicProductKey accepts only the safe, server-owned key shapes. It
// rejects absolute paths, parent segments, backslashes, percent escapes,
// client filenames and private document prefixes.
func IsPublicProductKey(objectKey string) bool {
	return publicKeyPattern.MatchString(objectKey)
}

// IsPrivateKey identifies prefixes that must never be exposed publicly.
func IsPrivateKey(objectKey string) bool {
	return len(objectKey) >= len("agent-licences/") && objectKey[:len("agent-licences/")] == "agent-licences/"
}

// PublicProductImageURL returns "" when storage is not configured or the key
// is not a recognised public product object. Callers must treat "" as "no
// image URL available" and use the approved no-image UI state.
func (r *Resolver) PublicProductImageURL(objectKey string) string {
	if r == nil || r.BaseURL == "" || r.ProductBucket == "" || !bucketPattern.MatchString(r.ProductBucket) {
		return ""
	}
	if !IsPublicProductKey(objectKey) {
		return ""
	}
	return r.BaseURL + publicObjectPath + r.ProductBucket + "/" + objectKey
}
