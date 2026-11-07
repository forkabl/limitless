package workspace

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// FindRoot returns the nearest ancestor containing a workspace.toml file.
// Git boundaries do not affect discovery. An empty result means no workspace.
func FindRoot(cwd string) (string, error) {
	if !filepath.IsAbs(cwd) {
		return "", fmt.Errorf("hook cwd must be an absolute path")
	}
	dir, err := filepath.EvalSymlinks(cwd)
	if err != nil {
		return "", fmt.Errorf("resolve hook cwd: %w", err)
	}
	info, err := os.Stat(dir)
	if err != nil {
		return "", fmt.Errorf("inspect hook cwd: %w", err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("hook cwd must be a directory")
	}
	for {
		info, err := os.Stat(filepath.Join(dir, "workspace.toml"))
		if err == nil {
			if !info.Mode().IsRegular() {
				return "", fmt.Errorf("workspace.toml in %s is not a regular file", dir)
			}
			return dir, nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("find workspace: %w", err)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", nil
		}
		dir = parent
	}
}
