package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/sidisinsane/keep-go/internal/config"
	"github.com/sidisinsane/keep-go/internal/workspace"
)

// runIgnore handles "keep ignore check <path>", which reports whether a path
// is scanned and which .keepignore line decided it.
func runIgnore(ws string, args []string) error {
	if len(args) != 2 || args[0] != "check" {
		return fmt.Errorf("usage: keep ignore check <path>")
	}
	cfg, err := config.Load(ws)
	if err != nil {
		return err
	}
	rel, err := workspaceRelative(cfg.WorkspaceRoot, args[1])
	if err != nil {
		return err
	}
	isDir := false
	if info, err := os.Stat(filepath.Join(cfg.WorkspaceRoot, filepath.FromSlash(rel))); err == nil {
		isDir = info.IsDir()
	}
	matcher, _, err := workspace.ReadKeepignore(cfg.WorkspaceRoot)
	if err != nil {
		return err
	}
	d := matcher.Explain(rel, isDir)
	switch {
	case d.Line == 0:
		fmt.Printf("%s: scanned (no .keepignore rule matched)\n", rel)
	case d.Ignored && d.Path != rel:
		fmt.Printf("%s: ignored through %s by .keepignore line %d (%s)\n", rel, d.Path, d.Line, d.Text)
	case d.Ignored:
		fmt.Printf("%s: ignored by .keepignore line %d (%s)\n", rel, d.Line, d.Text)
	default:
		fmt.Printf("%s: scanned by .keepignore line %d (%s)\n", rel, d.Line, d.Text)
	}
	return nil
}

// workspaceRelative turns a path given on the command line into a
// slash-separated path relative to the workspace root.
func workspaceRelative(root, arg string) (string, error) {
	p := arg
	if filepath.IsAbs(arg) {
		r, err := filepath.Rel(root, arg)
		if err != nil {
			return "", err
		}
		p = r
	}
	p = filepath.Clean(p)
	if p == ".." || strings.HasPrefix(p, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path is outside the workspace: %s", arg)
	}
	return filepath.ToSlash(p), nil
}
