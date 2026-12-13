package document

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/sidisinsane/keep-go/internal/config"
)

// tagsVocabulary is a small tags vocabulary used by the binding tests.
const tagsVocabulary = "field: tags\nsections:\n  genre:\n    terms:\n      - term: novel\n        description: Long fiction.\n      - term: classic\n        description: Old canon.\n"

// parseWithTags parses one document with the given tags line and status, in a
// workspace that binds the tags vocabulary. An empty bind leaves tags free.
func parseWithTags(t *testing.T, tagsLine, status string, bind bool) ParseResult {
	t.Helper()
	dir := t.TempDir()
	keep := "schema_version: \"0.2.0\"\n"
	if bind {
		keep += "vocabularies:\n  tags: ./vocabularies/tags.yml\n"
	}
	files := map[string]string{
		"keep.yml":              keep,
		"vocabularies/tags.yml": tagsVocabulary,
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
	cfg, err := config.Load(dir)
	if err != nil {
		t.Fatalf("Load config: %v", err)
	}
	fm := "slug: doc\ntitle: Doc\nkind: letter\nstatus: " + status + "\ndate_created: 2026-01-01\n" + tagsLine
	path := filepath.Join(dir, "doc.md")
	if err := os.WriteFile(path, []byte("---\n"+fm+"\n---\n\nbody\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	result, err := Parse(path, cfg)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return result
}

func TestUnknownTagWarnsInDraft(t *testing.T) {
	r := parseWithTags(t, "tags: [novel, stray]", "draft", true)
	if !anyContains(r.Warnings, "stray") {
		t.Errorf("Warnings = %v, want a warning for unknown tag stray", r.Warnings)
	}
}

func TestUnknownTagErrorsInReview(t *testing.T) {
	r := parseWithTags(t, "tags: [novel, stray]", "review", true)
	if !anyContains(r.SchemaViolations, "stray") {
		t.Errorf("SchemaViolations = %v, want an error for unknown tag stray", r.SchemaViolations)
	}
}

func TestKnownTagsAreClean(t *testing.T) {
	r := parseWithTags(t, "tags: [novel, classic]", "review", true)
	if anyContains(r.SchemaViolations, "tags") || anyContains(r.Warnings, "tags") {
		t.Errorf("known tags: violations %v, warnings %v", r.SchemaViolations, r.Warnings)
	}
}

func TestUnboundTagsAreFree(t *testing.T) {
	r := parseWithTags(t, "tags: [anything, goes]", "review", false)
	if anyContains(r.SchemaViolations, "anything") || anyContains(r.Warnings, "anything") {
		t.Errorf("unbound tags: violations %v, warnings %v", r.SchemaViolations, r.Warnings)
	}
}
