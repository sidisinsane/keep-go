package document

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/sidisinsane/keep-go/internal/config"
)

func TestDocumentCarriesWorkspaceRelativePath(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "keep.yml"), []byte("schema_version: \"0.1.0\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(dir, "notes")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(sub, "a.md")
	content := "---\nslug: a\ntitle: T\nkind: recipe\nstatus: draft\ndate_created: 2026-01-01\ntags: []\n---\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	result, err := Parse(path, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if result.Document.Path != "notes/a.md" {
		t.Errorf("Document.Path = %q, want notes/a.md (workspace-relative, forward slashes)", result.Document.Path)
	}
}
