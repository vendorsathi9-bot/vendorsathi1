package assets

import (
	"context"
	"database/sql"
)

// Postgres stores metadata for published supplied assets. Object keys can
// only originate from a validated manifest; this repository never accepts a
// key from a request path.
type Postgres struct{ DB *sql.DB }

func NewPostgres(db *sql.DB) *Postgres { return &Postgres{DB: db} }

func (p *Postgres) Upsert(ctx context.Context, a Asset, bucket string) error {
	_, err := p.DB.ExecContext(ctx, `
		INSERT INTO storage_assets(
			asset_class, source_filename, object_key, bucket, storage_class,
			content_type, byte_size, width, height, sha256, purpose, mapping)
		VALUES ($1,$2,$3,$4,'public',$5,$6,$7,$8,$9,$10,$11)
		ON CONFLICT (object_key) DO UPDATE SET
			asset_class=EXCLUDED.asset_class,
			source_filename=EXCLUDED.source_filename,
			bucket=EXCLUDED.bucket,
			content_type=EXCLUDED.content_type,
			byte_size=EXCLUDED.byte_size,
			width=EXCLUDED.width,
			height=EXCLUDED.height,
			sha256=EXCLUDED.sha256,
			purpose=EXCLUDED.purpose,
			mapping=EXCLUDED.mapping,
			uploaded_at=NOW(),
			updated_at=NOW()`,
		a.AssetClass, a.Filename, a.ObjectKey, bucket, a.ContentType,
		a.ByteSize, a.Width, a.Height, a.SHA256, a.Purpose, a.Mapping)
	return err
}

func (p *Postgres) Count(ctx context.Context) (int, error) {
	var n int
	err := p.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM storage_assets`).Scan(&n)
	return n, err
}
