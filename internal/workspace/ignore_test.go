package workspace

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/sidisinsane/keep-go/internal/config"
)

// writeWorkspaceFiles creates a workspace with a minimal keep.yml and the given files.
func writeWorkspaceFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	if _, ok := files["keep.yml"]; !ok {
		files["keep.yml"] = "schema_version: \"0.1.0\"\n"
	}
	for name, content := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestLoadHonoursRootKeepignore(t *testing.T) {
	dir := writeWorkspaceFiles(t, map[string]string{
		".keepignore": "drafts/\n",
		"drafts/x.md": "---\nslug: x\ntitle: T\nkind: recipe\nstatus: draft\ndate_created: 2026-01-01\ntags: []\n---\n",
		"a.md":        "---\nslug: a\ntitle: T\nkind: recipe\nstatus: draft\ndate_created: 2026-01-01\ntags: []\n---\n",
	})
	cfg, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	results, err := Load(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].Document.Slug != "a" {
		t.Errorf("Load returned %d documents, want only a", len(results))
	}
}

func TestLoadKeepSubstringNameIsScanned(t *testing.T) {
	dir := writeWorkspaceFiles(t, map[string]string{
		"notes/a.keepers.md": "---\nslug: keepers\ntitle: T\nkind: recipe\nstatus: draft\ndate_created: 2026-01-01\ntags: []\n---\n",
	})
	cfg, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	results, err := Load(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Errorf("Load returned %d documents, want the .keepers.md file scanned", len(results))
	}
}

func TestNestedKeepignoreDoesNotApply(t *testing.T) {
	dir := writeWorkspaceFiles(t, map[string]string{
		"sub/.keepignore": "*.md\n",
		"sub/b.md":        "---\nslug: b\ntitle: T\nkind: recipe\nstatus: draft\ndate_created: 2026-01-01\ntags: []\n---\n",
	})
	cfg, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	results, err := Load(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Errorf("Load returned %d documents, want sub/b.md scanned (keepignore is root-only)", len(results))
	}
}

func TestScanCountsIgnoredDocuments(t *testing.T) {
	dir := writeWorkspaceFiles(t, map[string]string{
		".keepignore": "drafts/\n",
		"drafts/x.md": "---\nslug: x\ntitle: T\nkind: recipe\nstatus: draft\ndate_created: 2026-01-01\ntags: []\n---\n",
		"drafts/y.md": "---\nslug: y\ntitle: T\nkind: recipe\nstatus: draft\ndate_created: 2026-01-01\ntags: []\n---\n",
		"a.md":        "---\nslug: a\ntitle: T\nkind: recipe\nstatus: draft\ndate_created: 2026-01-01\ntags: []\n---\n",
	})
	cfg, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	s, err := Scan(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if s.Ignored != 2 {
		t.Errorf("Scan.Ignored = %d, want 2 (drafts/x.md and drafts/y.md)", s.Ignored)
	}
	if len(s.Results) != 1 {
		t.Errorf("Scan.Results = %d, want 1", len(s.Results))
	}
}

func TestWhitelistRecipeScansOnlyDrafts(t *testing.T) {
	doc := func(slug string) string {
		return "---\nslug: " + slug + "\ntitle: T\nkind: recipe\nstatus: draft\ndate_created: 2026-01-01\ntags: []\n---\n"
	}
	dir := writeWorkspaceFiles(t, map[string]string{
		".keepignore": "*\n!*/\n!drafts/**\n",
		"drafts/a.md": doc("a"),
		"other/b.md":  doc("b"),
		"c.md":        doc("c"),
	})
	cfg, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	results, err := Load(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].Document.Slug != "a" {
		t.Errorf("Load returned %d documents, want only drafts/a.md", len(results))
	}
}

func TestConfiguredIndexIsExcludedAndRootIndexIsScanned(t *testing.T) {
	doc := func(slug string) string {
		return "---\nslug: " + slug + "\ntitle: T\nkind: recipe\nstatus: draft\ndate_created: 2026-01-01\ntags: []\n---\n"
	}
	dir := writeWorkspaceFiles(t, map[string]string{
		"keep.yml":      "schema_version: \"0.1.0\"\nindex: docs/index.md\n",
		"docs/index.md": doc("generated-index"),
		"index.md":      doc("root-index"),
	})
	cfg, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	results, err := Load(cfg)
	if err != nil {
		t.Fatal(err)
	}
	slugs := map[string]bool{}
	for _, r := range results {
		slugs[r.Document.Slug] = true
	}
	if slugs["generated-index"] {
		t.Error("the configured index must be excluded from scanning")
	}
	if !slugs["root-index"] {
		t.Error("with index set elsewhere, the root index.md is an ordinary document and must be scanned")
	}
}
