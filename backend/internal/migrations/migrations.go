package migrations

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"embed"
	"encoding/hex"
	"fmt"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

//go:embed sql/*.sql
var sqlFiles embed.FS

type Migration struct {
	Version  string
	Checksum string
	SQL      string
}

type Status struct {
	Version   string
	Applied   bool
	Checksum  string
	AppliedAt *time.Time
	Drift     bool
}

func Load() ([]Migration, error) {
	entries, err := fs.ReadDir(sqlFiles, "sql")
	if err != nil {
		return nil, fmt.Errorf("read migrations: %w", err)
	}
	var versions []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".up.sql") {
			continue
		}
		versions = append(versions, strings.TrimSuffix(e.Name(), ".up.sql"))
	}
	sort.Strings(versions)
	migs := make([]Migration, 0, len(versions))
	for _, v := range versions {
		b, err := sqlFiles.ReadFile(filepath.ToSlash(filepath.Join("sql", v+".up.sql")))
		if err != nil {
			return nil, fmt.Errorf("read migration %s: %w", v, err)
		}
		sum := sha256.Sum256(b)
		migs = append(migs, Migration{Version: v, Checksum: hex.EncodeToString(sum[:]), SQL: string(b)})
	}
	return migs, nil
}

func EnsureTable(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version TEXT PRIMARY KEY,
		checksum TEXT NOT NULL,
		applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`)
	return err
}

func Applied(ctx context.Context, db *sql.DB) (map[string]struct {
	Checksum  string
	AppliedAt time.Time
}, error) {
	if err := EnsureTable(ctx, db); err != nil {
		return nil, err
	}
	rows, err := db.QueryContext(ctx, `SELECT version, checksum, applied_at FROM schema_migrations ORDER BY version`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]struct {
		Checksum  string
		AppliedAt time.Time
	}{}
	for rows.Next() {
		var v, c string
		var t time.Time
		if err := rows.Scan(&v, &c, &t); err != nil {
			return nil, err
		}
		out[v] = struct {
			Checksum  string
			AppliedAt time.Time
		}{Checksum: c, AppliedAt: t}
	}
	return out, rows.Err()
}

func Up(ctx context.Context, db *sql.DB) ([]string, error) {
	migs, err := Load()
	if err != nil {
		return nil, err
	}
	applied, err := Applied(ctx, db)
	if err != nil {
		return nil, err
	}
	var appliedNow []string
	for _, m := range migs {
		if a, ok := applied[m.Version]; ok {
			if a.Checksum != m.Checksum {
				return appliedNow, fmt.Errorf("migration checksum drift for %s", m.Version)
			}
			continue
		}
		if _, err := db.ExecContext(ctx, m.SQL); err != nil {
			return appliedNow, fmt.Errorf("apply migration %s: %w", m.Version, err)
		}
		if _, err := db.ExecContext(ctx, `INSERT INTO schema_migrations(version, checksum, applied_at) VALUES ($1,$2,NOW()) ON CONFLICT (version) DO NOTHING`, m.Version, m.Checksum); err != nil {
			return appliedNow, fmt.Errorf("record migration %s: %w", m.Version, err)
		}
		appliedNow = append(appliedNow, m.Version)
	}
	return appliedNow, nil
}

func Statuses(ctx context.Context, db *sql.DB) ([]Status, error) {
	migs, err := Load()
	if err != nil {
		return nil, err
	}
	applied, err := Applied(ctx, db)
	if err != nil {
		return nil, err
	}
	out := make([]Status, 0, len(migs))
	for _, m := range migs {
		st := Status{Version: m.Version, Checksum: m.Checksum}
		if a, ok := applied[m.Version]; ok {
			st.Applied = true
			st.AppliedAt = &a.AppliedAt
			st.Drift = a.Checksum != m.Checksum
			if st.Drift {
				st.Checksum = a.Checksum + " != " + m.Checksum
			}
		}
		out = append(out, st)
	}
	return out, nil
}
