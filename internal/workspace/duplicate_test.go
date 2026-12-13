package workspace

import (
	"strings"
	"testing"

	"github.com/sidisinsane/keep-go/internal/config"
)

func TestDuplicateSlugIsALoadError(t *testing.T) {
	doc := "---\nslug: same\ntitle: T\nkind: recipe\nstatus: draft\ndate_created: 2026-01-01\ntags: []\n---\n"
	dir := writeWorkspaceFiles(t, map[string]string{
		"a.md":       doc,
		"notes/b.md": doc,
	})
	cfg, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	_, err = Load(cfg)
	if err == nil {
		t.Fatal("two documents with slug 'same' must be a load error")
	}
	msg := err.Error()
	if !strings.Contains(msg, "same") || !strings.Contains(msg, "a.md") || !strings.Contains(msg, "notes/b.md") {
		t.Errorf("error should name the slug and both paths: %v", err)
	}
}
