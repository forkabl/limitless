package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

var testBinary string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "limitless-tests-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	testBinary = filepath.Join(dir, "limitless")
	if output, err := exec.Command("go", "build", "-o", testBinary, ".").CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "build test CLI: %v\n%s", err, output)
		os.RemoveAll(dir)
		os.Exit(1)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func newWorkspace(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "workspace.toml"), []byte("name = \"test\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return root
}

func hookInput(cwd, id, source string) []byte {
	input, err := json.Marshal(map[string]any{
		"cwd": cwd, "session_id": id, "source": source,
		"hook_event_name": "SessionStart", "future_field": map[string]string{"ignored": "yes"},
	})
	if err != nil {
		panic(err)
	}
	return input
}

func invoke(t *testing.T, dir string, input []byte, args ...string) (string, string, error) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), testBinary, args...)
	cmd.Dir = dir
	cmd.Stdin = bytes.NewReader(input)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	return stdout.String(), stderr.String(), err
}

func readSessions(t *testing.T, root string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(root, ".limitless", "state.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestSessionLifecycle(t *testing.T) {
	root := newWorkspace(t)
	repo := filepath.Join(root, "project")
	worktree := filepath.Join(root, "worktrees", "project.fix-session-recording")
	for _, dir := range []string{repo, worktree} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if output, err := exec.Command("git", "init", "-q", repo).CombinedOutput(); err != nil {
		t.Fatalf("init nested repository: %v: %s", err, output)
	}
	// A linked worktree has a .git file rather than a directory.
	if err := os.WriteFile(filepath.Join(worktree, ".git"), []byte("gitdir: ../../project/.git/worktrees/test\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	args := []string{"session", "record", "--harness", "codex", "--supports-resume"}
	stdout, stderr, err := invoke(t, root, hookInput(repo, "shared-id", "startup"), args...)
	if err != nil || stdout != "" || stderr != "" {
		t.Fatalf("record: %v; stdout=%q stderr=%q", err, stdout, stderr)
	}
	db := readSessions(t, root)
	var firstRecordedAt string
	var supportsResume bool
	if err := db.QueryRow("SELECT recorded_at, supports_resume FROM sessions").Scan(&firstRecordedAt, &supportsResume); err != nil {
		t.Fatal(err)
	}
	if _, err := time.Parse(time.RFC3339Nano, firstRecordedAt); err != nil || !strings.HasSuffix(firstRecordedAt, "Z") || !supportsResume {
		t.Fatalf("invalid session fields: time=%q supports_resume=%v", firstRecordedAt, supportsResume)
	}
	for _, source := range []string{"resume", "compact", "startup"} {
		stdout, stderr, err := invoke(t, root, hookInput(worktree, "shared-id", source), args...)
		if err != nil || stdout != "" || stderr != "" {
			t.Fatalf("%s: %v; stdout=%q stderr=%q", source, err, stdout, stderr)
		}
	}
	var count int
	var recordedAt string
	if err := db.QueryRow("SELECT COUNT(*), MIN(recorded_at) FROM sessions").Scan(&count, &recordedAt); err != nil {
		t.Fatal(err)
	}
	if count != 1 || recordedAt != firstRecordedAt {
		t.Fatalf("duplicate hook changed record: count=%d time=%q", count, recordedAt)
	}
	// Harnesses have independent ID namespaces, and false is supported too.
	stdout, stderr, err = invoke(t, root, hookInput(repo, "shared-id", "startup"), "session", "record", "--harness", "claude-code")
	if err != nil || stdout != "" || stderr != "" {
		t.Fatalf("Claude record: %v; stdout=%q stderr=%q", err, stdout, stderr)
	}
	if err := db.QueryRow("SELECT supports_resume FROM sessions WHERE harness = 'claude-code'").Scan(&supportsResume); err != nil || supportsResume {
		t.Fatalf("resume flag: %v; error=%v", supportsResume, err)
	}
	for _, dir := range []string{repo, worktree} {
		if _, err := os.Stat(filepath.Join(dir, ".limitless")); !os.IsNotExist(err) {
			t.Fatalf("unexpected state directory inside checkout: %s", dir)
		}
	}
	info, err := os.Stat(filepath.Join(root, ".limitless", "state.sqlite"))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("database must be private: info=%v error=%v", info, err)
	}
}

func TestConcurrentSessionStarts(t *testing.T) {
	root := newWorkspace(t)
	var wg sync.WaitGroup
	errors := make(chan error, 24)
	for i := 0; i < 24; i++ {
		wg.Go(func() {
			stdout, stderr, err := invoke(t, root, hookInput(root, fmt.Sprintf("session-%d", i%8), "startup"),
				"session", "record", "--harness", "codex", "--supports-resume")
			if err != nil || stdout != "" || stderr != "" {
				errors <- fmt.Errorf("process %d: %v; stdout=%q stderr=%q", i, err, stdout, stderr)
			}
		})
	}
	wg.Wait()
	close(errors)
	for err := range errors {
		t.Error(err)
	}
	var count int
	if err := readSessions(t, root).QueryRow("SELECT COUNT(*) FROM sessions").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 8 {
		t.Fatalf("stored %d sessions, want 8", count)
	}
}

func TestOutsideWorkspaceIsNoOp(t *testing.T) {
	dir := t.TempDir()
	stdout, stderr, err := invoke(t, dir, hookInput(dir, "outside", "startup"), "session", "record", "--harness", "codex")
	if err != nil || stdout != "" || stderr != "" {
		t.Fatalf("outside workspace: %v; stdout=%q stderr=%q", err, stdout, stderr)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 0 {
		t.Fatalf("unexpected filesystem changes: %v; error=%v", entries, err)
	}
}

func TestInvalidHookInput(t *testing.T) {
	for name, input := range map[string]string{
		"malformed": "{", "null": "null", "trailing": "{} {}",
		"missing-id":   `{"hook_event_name":"SessionStart","cwd":"/tmp"}`,
		"relative-cwd": `{"hook_event_name":"SessionStart","session_id":"id","cwd":"relative"}`,
		"wrong-event":  `{"hook_event_name":"Stop","session_id":"id","cwd":"/tmp"}`,
		"oversized":    strings.Repeat(" ", (1<<20)+1),
	} {
		t.Run(name, func(t *testing.T) {
			root := newWorkspace(t)
			stdout, stderr, err := invoke(t, root, []byte(input), "session", "record", "--harness", "codex")
			exit, ok := err.(*exec.ExitError)
			if !ok || exit.ExitCode() != 1 || stdout != "" || stderr == "" {
				t.Fatalf("want diagnostic with exit 1: %v; stdout=%q stderr=%q", err, stdout, stderr)
			}
			if _, err := os.Stat(filepath.Join(root, ".limitless")); !os.IsNotExist(err) {
				t.Fatal("invalid hook created workspace state")
			}
		})
	}
}

func TestStorageFailureIsDiagnostic(t *testing.T) {
	root := newWorkspace(t)
	if err := os.WriteFile(filepath.Join(root, ".limitless"), []byte("not a directory"), 0o600); err != nil {
		t.Fatal(err)
	}
	stdout, stderr, err := invoke(t, root, hookInput(root, "id", "startup"), "session", "record", "--harness", "codex")
	exit, ok := err.(*exec.ExitError)
	if !ok || exit.ExitCode() != 1 || stdout != "" || !strings.Contains(stderr, "state directory") {
		t.Fatalf("want nonblocking failure: %v; stdout=%q stderr=%q", err, stdout, stderr)
	}
}

func TestGreetStillWorks(t *testing.T) {
	stdout, stderr, err := invoke(t, t.TempDir(), nil, "--greet")
	if err != nil || stdout != "hello world\n" || stderr != "" {
		t.Fatalf("greet: %v; stdout=%q stderr=%q", err, stdout, stderr)
	}
}

func TestHookTemplates(t *testing.T) {
	root := newWorkspace(t)
	home := filepath.Join(t.TempDir(), "home with spaces")
	bin := filepath.Join(home, ".local", "bin")
	if err := os.MkdirAll(bin, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(testBinary, filepath.Join(bin, "limitless")); err != nil {
		t.Fatal(err)
	}
	for _, harness := range []string{"codex", "claude-code"} {
		data, err := os.ReadFile(filepath.Join("..", "..", "hooks", harness+".json"))
		if err != nil {
			t.Fatal(err)
		}
		var config struct {
			Hooks map[string][]struct {
				Hooks []struct {
					Command string `json:"command"`
				} `json:"hooks"`
			} `json:"hooks"`
		}
		if err := json.Unmarshal(data, &config); err != nil {
			t.Fatal(err)
		}
		command := config.Hooks["SessionStart"][0].Hooks[0].Command
		cmd := exec.CommandContext(t.Context(), "/bin/sh", "-c", command)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "HOME="+home)
		cmd.Stdin = bytes.NewReader(hookInput(root, "template-session", "startup"))
		if output, err := cmd.CombinedOutput(); err != nil || len(output) != 0 {
			t.Fatalf("%s hook: %v; output=%q", harness, err, output)
		}
	}
	var count int
	if err := readSessions(t, root).QueryRow("SELECT COUNT(*) FROM sessions WHERE supports_resume = 1").Scan(&count); err != nil || count != 2 {
		t.Fatalf("hook templates recorded %d sessions, want 2; error=%v", count, err)
	}
}
