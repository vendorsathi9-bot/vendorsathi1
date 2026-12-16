package assets

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

const testWebPBase64 = "UklGRlAAAABXRUJQVlA4TEMAAAAv/8P/AAdQ0OJVq/8BgUCyv/kERfQ/4z//+c9//vOf//znP//5z3/+85///Oc///nPf/7zn//85z//+c9//vOf//zfAA=="
const testWebPSHA256 = "96b111dddfa16e124fcd17fc8f307cbe34675aaee1aa8e76727db6022911ba68"

func testContent(t *testing.T) []byte {
	t.Helper()
	raw, err := base64.StdEncoding.DecodeString(testWebPBase64)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func testManifest() Manifest {
	return Manifest{
		SchemaVersion:   SchemaVersion,
		SourceDirectory: SourceDir,
		StorageClass:    PublicClass,
		BucketConfigKey: BucketConfigKey,
		KeyPrefix:       KeyPrefix,
		MaxByteSize:     MaxByteSize,
		Assets: []Asset{{
			Filename:    "product-test.webp",
			AssetClass:  "product",
			Label:       "test",
			Purpose:     "Catalogue product image",
			Mapping:     "test",
			ContentType: "image/webp",
			Width:       1024,
			Height:      1024,
			ByteSize:    88,
			SHA256:      testWebPSHA256,
			ObjectKey:   "supplied/product/product-test.webp",
		}},
	}
}

func setupRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, SourceDir), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, SourceDir, "product-test.webp"), testContent(t), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

type fakeStore struct {
	enabled bool
	keys    []string
	fail    bool
}

func (f *fakeStore) Enabled() bool { return f.enabled }
func (f *fakeStore) PutOverwrite(_ context.Context, key string, _ []byte, _ string) error {
	if f.fail {
		return errors.New("provider failure")
	}
	f.keys = append(f.keys, key)
	return nil
}

type fakeMeta struct {
	keys []string
	fail bool
}

func (f *fakeMeta) Upsert(_ context.Context, a Asset, bucket string) error {
	if f.fail {
		return errors.New("database failure")
	}
	if bucket != "product-images" {
		return errors.New("wrong bucket")
	}
	f.keys = append(f.keys, a.ObjectKey)
	return nil
}

func TestManifestValidation(t *testing.T) {
	valid := testManifest()
	if err := valid.Validate(); err != nil {
		t.Fatalf("valid manifest rejected: %v", err)
	}
	tests := []struct {
		name   string
		mutate func(*Manifest)
	}{
		{"bad schema", func(m *Manifest) { m.SchemaVersion = 2 }},
		{"private class", func(m *Manifest) { m.StorageClass = "private" }},
		{"traversal filename", func(m *Manifest) { m.Assets[0].Filename = "../../secret.webp" }},
		{"client filename", func(m *Manifest) { m.Assets[0].Filename = "image1.png" }},
		{"wrong class prefix", func(m *Manifest) { m.Assets[0].AssetClass = "hero" }},
		{"path traversal key", func(m *Manifest) { m.Assets[0].ObjectKey = "supplied/product/../../secret.webp" }},
		{"private key", func(m *Manifest) { m.Assets[0].ObjectKey = "agent-licences/user/x.webp" }},
		{"wrong dimensions", func(m *Manifest) { m.Assets[0].Width = 640 }},
		{"wrong type", func(m *Manifest) { m.Assets[0].ContentType = "image/png" }},
		{"bad checksum", func(m *Manifest) { m.Assets[0].SHA256 = "xyz" }},
		{"bad size", func(m *Manifest) { m.Assets[0].ByteSize = 0 }},
		{"duplicate", func(m *Manifest) { m.Assets = append(m.Assets, m.Assets[0]) }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			m := testManifest()
			tc.mutate(&m)
			if err := m.Validate(); err == nil {
				t.Fatal("invalid manifest accepted")
			}
		})
	}
}

func TestSyncFailClosedAndIdempotent(t *testing.T) {
	root := setupRepo(t)
	manifestPath := filepath.Join(root, "assets-manifest.json")
	raw, err := json.Marshal(testManifest())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifestPath, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	m, err := LoadManifest(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := LoadAssetFile(root, m, m.Assets[0]); err != nil {
		t.Fatalf("valid asset rejected: %v", err)
	}

	disabled := &fakeStore{}
	meta := &fakeMeta{}
	if _, err := Sync(context.Background(), root, "product-images", m, disabled, meta); err == nil {
		t.Fatal("sync succeeded without storage credentials")
	}
	if len(meta.keys) != 0 {
		t.Fatal("metadata written by disabled sync")
	}

	store := &fakeStore{enabled: true}
	if _, err := Sync(context.Background(), root, "", m, store, meta); err == nil {
		t.Fatal("sync succeeded without a bucket")
	}
	for i := 0; i < 2; i++ {
		result, err := Sync(context.Background(), root, "product-images", m, store, meta)
		if err != nil {
			t.Fatalf("sync %d: %v", i, err)
		}
		if result.Validated != 1 || result.Uploaded != 1 {
			t.Fatalf("unexpected result %+v", result)
		}
	}
	if len(store.keys) != 2 || len(meta.keys) != 2 {
		t.Fatalf("rerun did not upload and persist: store=%v meta=%v", store.keys, meta.keys)
	}

	store.fail = true
	if _, err := Sync(context.Background(), root, "product-images", m, store, meta); err == nil {
		t.Fatal("provider failure was swallowed")
	}
	store.fail = false
	meta.fail = true
	if _, err := Sync(context.Background(), root, "product-images", m, store, meta); err == nil {
		t.Fatal("metadata failure was swallowed")
	}
}

func TestSyncRejectsTamperedAsset(t *testing.T) {
	root := setupRepo(t)
	m := testManifest()
	if err := os.WriteFile(filepath.Join(root, SourceDir, "product-test.webp"), []byte("tampered"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadAssetFile(root, m, m.Assets[0]); err == nil {
		t.Fatal("tampered asset accepted")
	}
}
