// Package workspace discovers and loads Markdown documents from a keep workspace.
package workspace

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/sidisinsane/keep-go/internal/config"
	"github.com/sidisinsane/keep-go/internal/document"
	"github.com/sidisinsane/keep-go/internal/ignore"
)

// ScanResult is the outcome of walking the workspace.
type ScanResult struct {
	Results  []document.ParseResult
	Ignored  int      // Markdown documents excluded by .keepignore.
	Warnings []string // .keepignore lines that were skipped.
}

// Load walks the workspace and parses all Markdown documents that are not ignored.
func Load(cfg *config.Config) ([]document.ParseResult, error) {
	s, err := Scan(cfg)
	if err != nil {
		return nil, err
	}
	return s.Results, nil
}

// Scan walks the workspace, applies the root .keepignore, and parses the
// documents it keeps. It also counts the documents it ignored.
func Scan(cfg *config.Config) (ScanResult, error) {
	var out ScanResult
	matcher, warnings, err := ReadKeepignore(cfg.WorkspaceRoot)
	if err != nil {
		return out, err
	}
	out.Warnings = warnings

	var files []string
	err = filepath.WalkDir(cfg.WorkspaceRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(cfg.WorkspaceRoot, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		slashRel := filepath.ToSlash(rel)
		if d.IsDir() && slashRel == ".keep" {
			return filepath.SkipDir
		}
		if matcher.Ignored(slashRel, d.IsDir()) {
			if d.IsDir() {
				out.Ignored += countMarkdown(path)
				return filepath.SkipDir
			}
			if filepath.Ext(path) == ".md" {
				out.Ignored++
			}
			return nil
		}
		if d.IsDir() || filepath.Ext(path) != ".md" {
			return nil
		}
		if path == cfg.IndexPath {
			return nil
		}
		if hasBanner(path, cfg.GeneratedBanner) {
			return nil
		}
		files = append(files, path)
		return nil
	})
	if err != nil {
		return out, err
	}

	sort.Strings(files)

	for _, path := range files {
		result, err := document.Parse(path, cfg)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: skipping %s: %v\n", path, err)
			continue
		}
		out.Results = append(out.Results, result)
	}

	// A slug names one document. Two documents with one slug can't be
	// linked or looked up, so the load fails.
	bySlug := map[string]string{}
	for _, r := range out.Results {
		slug := r.Document.Slug
		if slug == "" {
			continue
		}
		if first, ok := bySlug[slug]; ok {
			return out, fmt.Errorf("duplicate slug %q in %s and %s", slug, first, r.Document.Path)
		}
		bySlug[slug] = r.Document.Path
	}

	return out, nil
}

// ReadKeepignore reads the .keepignore file at the workspace root. A missing
// file means no rules.
func ReadKeepignore(root string) (*ignore.Matcher, []string, error) {
	data, err := os.ReadFile(filepath.Join(root, ".keepignore"))
	if errors.Is(err, fs.ErrNotExist) {
		m, _ := ignore.Parse("")
		return m, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	m, warnings := ignore.Parse(string(data))
	return m, warnings, nil
}

// countMarkdown counts the Markdown files under dir.
func countMarkdown(dir string) int {
	n := 0
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && filepath.Ext(p) == ".md" {
			n++
		}
		return nil
	})
	return n
}

// hasBanner reports whether the first line of the file starts with the
// generated banner. An empty banner matches nothing.
func hasBanner(path, banner string) bool {
	if banner == "" {
		return false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	first, _, _ := strings.Cut(string(data), "\n")
	return strings.HasPrefix(first, banner)
}
