package storage

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// Open opens or creates a SQLite database. The parent directory must exist.
// The caller is responsible for closing the returned database.
func Open(ctx context.Context, path string) (*sql.DB, error) {
	// Encode the path so filenames containing '?' or '#' remain filenames.
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolve sqlite path: %w", err)
	}
	dsn := url.URL{Scheme: "file", Path: filepath.ToSlash(absPath)}
	options := url.Values{}
	options.Set("_pragma", "busy_timeout(3000)")
	options.Set("_txlock", "immediate")
	dsn.RawQuery = options.Encode()
	db, err := sql.Open("sqlite", dsn.String())
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("connect to sqlite: %w", err)
	}
	return db, nil
}
