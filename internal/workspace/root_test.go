package workspace

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindNearestWorkspaceThroughSymlink(t *testing.T) {
	outer := t.TempDir()
	inner := filepath.Join(outer, "nested")
	repo := filepath.Join(inner, "project", "src")
	if err := os.MkdirAll(repo, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, root := range []string{outer, inner} {
		if err := os.WriteFile(filepath.Join(root, "workspace.toml"), []byte("name = \"test\"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(t.TempDir(), "project-link")
	if err := os.Symlink(repo, link); err != nil {
		t.Fatal(err)
	}
	root, err := FindRoot(link)
	want, resolveErr := filepath.EvalSymlinks(inner)
	if err != nil || resolveErr != nil || root != want {
		t.Fatalf("root=%q, want=%q; error=%v", root, want, err)
	}
}
