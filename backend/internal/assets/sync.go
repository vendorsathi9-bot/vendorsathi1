package assets

import (
	"context"
	"errors"
	"fmt"
)

// ObjectStore is intentionally narrow. The Supabase adapter implements it;
// the disabled adapter never satisfies Enabled() and blocks every sync.
type ObjectStore interface {
	Enabled() bool
	PutOverwrite(ctx context.Context, objectKey string, content []byte, contentType string) error
}

// MetadataRepository persists object keys and validated metadata. It never
// accepts a client-invented key; only manifest entries reach it.
type MetadataRepository interface {
	Upsert(ctx context.Context, a Asset, bucket string) error
}

type Result struct {
	Validated int
	Uploaded  int
}

// Sync validates every manifest asset against its source file, uploads it to
// the configured public bucket with an idempotent overwrite, then persists
// its metadata. It is fail-closed: no credentials means no upload and no
// metadata write. Re-running with the same manifest is safe.
func Sync(ctx context.Context, repoRoot, bucket string, m Manifest, store ObjectStore, meta MetadataRepository) (Result, error) {
	if bucket == "" {
		return Result{}, errors.New("product bucket is not configured; asset sync is disabled")
	}
	var result Result
	if store == nil || !store.Enabled() {
		return result, errors.New("product image storage is not configured; asset sync is disabled")
	}
	if meta == nil {
		return result, errors.New("asset metadata repository is missing")
	}
	if err := m.Validate(); err != nil {
		return result, err
	}
	for _, a := range m.Assets {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		content, err := LoadAssetFile(repoRoot, m, a)
		if err != nil {
			return result, err
		}
		result.Validated++
		if err := store.PutOverwrite(ctx, a.ObjectKey, content, a.ContentType); err != nil {
			return result, fmt.Errorf("upload %q: %w", a.Filename, err)
		}
		if err := meta.Upsert(ctx, a, bucket); err != nil {
			return result, fmt.Errorf("persist metadata for %q: %w", a.Filename, err)
		}
		result.Uploaded++
	}
	return result, nil
}
