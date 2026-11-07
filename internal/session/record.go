package session

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/forkabl/limitless/internal/storage"
	"github.com/forkabl/limitless/internal/workspace"
)

const maxPayloadBytes = 1 << 20

// Both harnesses send these fields on stdin. Unknown fields are deliberately
// ignored so additional hook metadata does not break recording.
type startEvent struct {
	SessionID string `json:"session_id"`
	CWD       string `json:"cwd"`
	EventName string `json:"hook_event_name"`
}

func Record(ctx context.Context, input io.Reader, harness string, supportsResume bool) error {
	if harness != "codex" && harness != "claude-code" {
		return fmt.Errorf("unsupported harness %q: use codex or claude-code", harness)
	}
	payload, err := io.ReadAll(io.LimitReader(input, maxPayloadBytes+1))
	if err != nil {
		return fmt.Errorf("read hook input: %w", err)
	}
	if len(payload) > maxPayloadBytes {
		return fmt.Errorf("hook input exceeds 1 MiB")
	}
	var event startEvent
	if err := json.Unmarshal(payload, &event); err != nil {
		return fmt.Errorf("decode hook input: %w", err)
	}
	if event.EventName != "SessionStart" {
		return fmt.Errorf("expected SessionStart hook, got %q", event.EventName)
	}
	if strings.TrimSpace(event.SessionID) == "" {
		return fmt.Errorf("hook session_id is required")
	}
	root, err := workspace.FindRoot(event.CWD)
	if err != nil {
		return err
	}
	if root == "" {
		return nil
	}

	stateDir := filepath.Join(root, ".limitless")
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		return fmt.Errorf("create workspace state directory: %w", err)
	}
	path := filepath.Join(stateDir, "state.sqlite")
	// Precreate the database with private permissions without truncating it.
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return fmt.Errorf("create workspace database: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close workspace database file: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	return storage.RecordSession(ctx, path, storage.Session{
		Harness:        harness,
		SessionID:      event.SessionID,
		SupportsResume: supportsResume,
		RecordedAt:     time.Now(),
	})
}
