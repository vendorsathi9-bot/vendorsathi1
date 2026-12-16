// Package assets implements the supplied-asset pipeline: it validates the
// checked-in manifest against real files, publishes them to the public product
// bucket and persists their object metadata in PostgreSQL.
package assets

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/images"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/storageurls"
)

const (
	SchemaVersion   = 1
	SourceDir       = "product_images"
	PublicClass     = "public"
	BucketConfigKey = "SUPABASE_STORAGE_PRODUCT_BUCKET"
	KeyPrefix       = "supplied/"
	MaxByteSize     = 5 << 20
)

var allowedClasses = map[string]bool{
	"hero": true, "category": true, "product": true, "vendor": true, "illustration": true,
}

// IMAGE.md §4 fixes the exact canvas for each asset class.
var expectedDimensions = map[string][2]int{
	"hero":         {1920, 1080},
	"vendor":       {1500, 1000},
	"category":     {1024, 1024},
	"product":      {1024, 1024},
	"illustration": {1024, 1024},
}

var (
	filenamePattern = regexp.MustCompile(`^(hero|category|product|vendor|illustration)-[a-z0-9]+(?:-[a-z0-9]+)*\.webp$`)
	checksumPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

type Asset struct {
	Filename    string `json:"filename"`
	AssetClass  string `json:"asset_class"`
	Label       string `json:"label"`
	Purpose     string `json:"purpose"`
	Mapping     string `json:"mapping"`
	ContentType string `json:"content_type"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	ByteSize    int    `json:"byte_size"`
	SHA256      string `json:"sha256"`
	ObjectKey   string `json:"object_key"`
}

type Manifest struct {
	SchemaVersion   int     `json:"schema_version"`
	SourceDirectory string  `json:"source_directory"`
	StorageClass    string  `json:"storage_class"`
	BucketConfigKey string  `json:"bucket_config_key"`
	KeyPrefix       string  `json:"key_prefix"`
	MaxByteSize     int     `json:"max_byte_size"`
	Assets          []Asset `json:"assets"`
}

// LoadManifest reads and structurally validates a manifest. No filesystem
// asset bytes and no provider configuration are needed at this stage.
func LoadManifest(path string) (Manifest, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Manifest{}, fmt.Errorf("read manifest: %w", err)
	}
	var m Manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return Manifest{}, fmt.Errorf("parse manifest: %w", err)
	}
	if err := m.Validate(); err != nil {
		return Manifest{}, err
	}
	return m, nil
}

func (m Manifest) Validate() error {
	if m.SchemaVersion != SchemaVersion {
		return fmt.Errorf("unsupported manifest schema_version %d", m.SchemaVersion)
	}
	if m.SourceDirectory != SourceDir || m.StorageClass != PublicClass {
		return errors.New("manifest must describe public product_images assets")
	}
	if m.BucketConfigKey != BucketConfigKey || m.KeyPrefix != KeyPrefix {
		return errors.New("manifest bucket or key prefix is not approved")
	}
	if m.MaxByteSize <= 0 || m.MaxByteSize > MaxByteSize {
		return errors.New("manifest max_byte_size is invalid")
	}
	if len(m.Assets) == 0 {
		return errors.New("manifest has no assets")
	}
	filenames := map[string]bool{}
	keys := map[string]bool{}
	for _, a := range m.Assets {
		if !allowedClasses[a.AssetClass] {
			return fmt.Errorf("asset %q has unknown class %q", a.Filename, a.AssetClass)
		}
		if !filenamePattern.MatchString(a.Filename) || !strings.HasPrefix(a.Filename, a.AssetClass+"-") {
			return fmt.Errorf("asset filename %q is not an approved %s name", a.Filename, a.AssetClass)
		}
		if filenames[a.Filename] {
			return fmt.Errorf("duplicate asset filename %q", a.Filename)
		}
		filenames[a.Filename] = true
		if a.ObjectKey != KeyPrefix+a.AssetClass+"/"+a.Filename || !storageurls.IsPublicProductKey(a.ObjectKey) {
			return fmt.Errorf("asset %q has unsafe or incorrect object key %q", a.Filename, a.ObjectKey)
		}
		if storageurls.IsPrivateKey(a.ObjectKey) || keys[a.ObjectKey] {
			return fmt.Errorf("asset %q has private or duplicate key %q", a.Filename, a.ObjectKey)
		}
		keys[a.ObjectKey] = true
		if a.ContentType != "image/webp" {
			return fmt.Errorf("asset %q has unexpected content type %q", a.Filename, a.ContentType)
		}
		want := expectedDimensions[a.AssetClass]
		if a.Width != want[0] || a.Height != want[1] {
			return fmt.Errorf("asset %q dimensions %dx%d do not match contract %dx%d", a.Filename, a.Width, a.Height, want[0], want[1])
		}
		if a.ByteSize <= 0 || a.ByteSize > m.MaxByteSize {
			return fmt.Errorf("asset %q byte size %d is outside the allowed range", a.Filename, a.ByteSize)
		}
		if !checksumPattern.MatchString(a.SHA256) {
			return fmt.Errorf("asset %q has an invalid sha256", a.Filename)
		}
	}
	return nil
}

// LoadAssetFile reads exactly one manifest asset from the owned source tree
// and verifies signature, dimensions, size and checksum against the manifest.
// Client-supplied filenames or paths can never reach this function.
func LoadAssetFile(repoRoot string, m Manifest, a Asset) ([]byte, error) {
	base := filepath.Join(repoRoot, m.SourceDirectory)
	path := filepath.Join(base, a.Filename)
	cleanBase, err := filepath.Abs(base)
	if err != nil {
		return nil, err
	}
	cleanPath, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if cleanPath != filepath.Join(cleanBase, a.Filename) || !strings.HasPrefix(cleanPath, cleanBase+string(os.PathSeparator)) {
		return nil, fmt.Errorf("asset %q resolves outside %s", a.Filename, m.SourceDirectory)
	}
	f, err := os.Open(cleanPath)
	if err != nil {
		return nil, fmt.Errorf("open asset %q: %w", a.Filename, err)
	}
	defer f.Close()
	content, err := io.ReadAll(io.LimitReader(f, int64(m.MaxByteSize)+1))
	if err != nil {
		return nil, fmt.Errorf("read asset %q: %w", a.Filename, err)
	}
	if len(content) == 0 || len(content) > m.MaxByteSize || len(content) != a.ByteSize {
		return nil, fmt.Errorf("asset %q size mismatch", a.Filename)
	}
	if len(content) < 16 || string(content[:4]) != "RIFF" || string(content[8:12]) != "WEBP" {
		return nil, fmt.Errorf("asset %q is not a WebP file", a.Filename)
	}
	switch string(content[12:16]) {
	case "VP8 ", "VP8L", "VP8X":
	default:
		return nil, fmt.Errorf("asset %q has an unsupported WebP chunk", a.Filename)
	}
	w, h, ok := images.DecodeDimensions(content)
	if !ok || w != a.Width || h != a.Height {
		return nil, fmt.Errorf("asset %q dimensions %dx%d do not match manifest %dx%d", a.Filename, w, h, a.Width, a.Height)
	}
	sum := sha256.Sum256(content)
	if hex.EncodeToString(sum[:]) != a.SHA256 {
		return nil, fmt.Errorf("asset %q checksum mismatch", a.Filename)
	}
	return content, nil
}
