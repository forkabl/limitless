package storage

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRecordSessionRejectsNewerSchema(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.sqlite")
	db, err := Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec("PRAGMA user_version = 2"); err != nil {
		t.Fatal(err)
	}
	err = RecordSession(t.Context(), path, Session{Harness: "codex", SessionID: "id", RecordedAt: time.Now()})
	if err == nil || !strings.Contains(err.Error(), "unsupported database schema version 2") {
		t.Fatalf("expected unsupported schema error, got %v", err)
	}
	var version int
	if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil || version != 2 {
		t.Fatalf("schema version changed: %d; error=%v", version, err)
	}
}

func TestDatabasePathIsNotInterpretedAsOptions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state?# name.sqlite")
	if err := RecordSession(t.Context(), path, Session{Harness: "codex", SessionID: "id", RecordedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob(filepath.Join(filepath.Dir(path), "*.sqlite"))
	if err != nil || len(files) != 1 || files[0] != path {
		t.Fatalf("unexpected database files: %v; error=%v", files, err)
	}
}
