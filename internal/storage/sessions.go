package storage

import (
	"context"
	_ "embed"
	"fmt"
	"time"
)

//go:embed migrations/001_sessions.sql
var sessionsSchema string

type Session struct {
	Harness        string
	SessionID      string
	SupportsResume bool
	RecordedAt     time.Time
}

// RecordSession initializes the schema and records the first observation of a
// session. Repeated start, resume, and compaction hooks leave that record intact.
func RecordSession(ctx context.Context, path string, session Session) error {
	db, err := Open(ctx, path)
	if err != nil {
		return err
	}
	defer db.Close()

	// Open configures BEGIN IMMEDIATE and a busy timeout, serializing concurrent
	// initialization and writes across separate hook processes.
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin session transaction: %w", err)
	}
	defer tx.Rollback()

	var version int
	if err := tx.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return fmt.Errorf("read schema version: %w", err)
	}
	switch version {
	case 0:
		if _, err := tx.ExecContext(ctx, sessionsSchema); err != nil {
			return fmt.Errorf("create sessions schema: %w", err)
		}
		if _, err := tx.ExecContext(ctx, "PRAGMA user_version = 1"); err != nil {
			return fmt.Errorf("set schema version: %w", err)
		}
	case 1:
	default:
		return fmt.Errorf("unsupported database schema version %d", version)
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO sessions (harness, session_id, supports_resume, recorded_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT (harness, session_id) DO NOTHING`,
		session.Harness, session.SessionID, session.SupportsResume,
		session.RecordedAt.UTC().Format(time.RFC3339Nano))
	if err != nil {
		return fmt.Errorf("record session: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit session: %w", err)
	}
	return nil
}
