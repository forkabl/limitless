package storage

import (
	"path/filepath"
	"testing"
)

func TestDatabasePersistsAfterReopening(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.sqlite")
	db, err := Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	if _, err := db.ExecContext(t.Context(), "CREATE TABLE messages (body TEXT NOT NULL)"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(t.Context(), "INSERT INTO messages (body) VALUES (?)", "hello world"); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	reopened, err := Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { reopened.Close() })

	var message string
	if err := reopened.QueryRowContext(t.Context(), "SELECT body FROM messages").Scan(&message); err != nil {
		t.Fatal(err)
	}
	if message != "hello world" {
		t.Fatalf("stored message = %q, want %q", message, "hello world")
	}
}

func TestOpenRejectsMissingParentDirectory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "state.sqlite")
	db, err := Open(t.Context(), path)
	if db != nil {
		db.Close()
	}
	if err == nil {
		t.Fatal("expected an error for a missing parent directory")
	}
}
