package document

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sidisinsane/keep-go/internal/config"
)

// extensionFixtures is a workspace with two recipe extensions that disagree
// on a field, and one extension file with no kind rule.
var extensionFixtures = map[string]string{
	"keep.yml":              "schema_version: \"0.1.0\"\nextensions:\n  recipe: ./extensions/recipe.yml\n  rival: ./extensions/rival.yml\n  broken: ./extensions/broken.yml\n",
	"extensions/recipe.yml": "additional_required: [source]\nfields:\n  source: {type: string}\n",
	"extensions/rival.yml":  "additional_required: []\nfields:\n  source: {type: isodate}\n",
	"extensions/broken.yml": "additional_required: [x]\nfields:\n  x: {type: integer}\n",
}

// docFrontmatter returns a document with the given kind and status, plus extra lines.
func docFrontmatter(kind, status string, extra ...string) string {
	lines := []string{
		"slug: doc",
		"title: Doc",
		"kind: " + kind,
		"status: " + status,
		"date_created: 2026-01-01",
		"tags: []",
	}
	return strings.Join(append(lines, extra...), "\n")
}

// parseWithFixtures writes the fixture workspace and one document, then parses it.
func parseWithFixtures(t *testing.T, frontmatter string) ParseResult {
	t.Helper()
	dir := t.TempDir()
	for name, content := range extensionFixtures {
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
	path := filepath.Join(dir, "doc.md")
	if err := os.WriteFile(path, []byte("---\n"+frontmatter+"\n---\n\nbody\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	result, err := Parse(path, cfg)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return result
}

func anyContains(list []string, want string) bool {
	for _, s := range list {
		if strings.Contains(s, want) {
			return true
		}
	}
	return false
}

func TestExtensionRequiredFieldIsErrorFromReview(t *testing.T) {
	r := parseWithFixtures(t, docFrontmatter("recipe", "review", "extensions: [recipe]"))
	if !anyContains(r.SchemaViolations, "source") {
		t.Errorf("SchemaViolations = %v, want a violation for source", r.SchemaViolations)
	}
}

func TestExtensionRequiredFieldIsWarningInDraft(t *testing.T) {
	r := parseWithFixtures(t, docFrontmatter("recipe", "draft", "extensions: [recipe]"))
	if anyContains(r.SchemaViolations, "source") {
		t.Errorf("SchemaViolations = %v, want no error for source in draft", r.SchemaViolations)
	}
	if !anyContains(r.Warnings, "source") {
		t.Errorf("Warnings = %v, want a warning for source", r.Warnings)
	}
}

func TestExtensionUnknownNameIsError(t *testing.T) {
	r := parseWithFixtures(t, docFrontmatter("recipe", "draft", "extensions: [nope]"))
	if !anyContains(r.SchemaViolations, "nope") {
		t.Errorf("SchemaViolations = %v, want an error naming nope", r.SchemaViolations)
	}
}

func TestExtensionDuplicateNameIsWarning(t *testing.T) {
	r := parseWithFixtures(t, docFrontmatter("recipe", "draft", "extensions: [recipe, recipe]"))
	if !anyContains(r.Warnings, "duplicate") {
		t.Errorf("Warnings = %v, want a duplicate warning", r.Warnings)
	}
}

func TestExtensionUndeclaredFieldIsWarning(t *testing.T) {
	r := parseWithFixtures(t, docFrontmatter("recipe", "published", "source: Mum"))
	if !anyContains(r.Warnings, "source") {
		t.Errorf("Warnings = %v, want a warning for source from an unlisted extension", r.Warnings)
	}
}

func TestExtensionConflictingFieldIsError(t *testing.T) {
	r := parseWithFixtures(t, docFrontmatter("recipe", "draft", "extensions: [recipe, rival]"))
	if !anyContains(r.SchemaViolations, "source") {
		t.Errorf("SchemaViolations = %v, want a conflict error for source", r.SchemaViolations)
	}
}

func TestExtensionWithoutValidSchemaIsError(t *testing.T) {
	r := parseWithFixtures(t, docFrontmatter("recipe", "draft", "extensions: [broken]"))
	if !anyContains(r.SchemaViolations, "broken") {
		t.Errorf("SchemaViolations = %v, want an error naming broken", r.SchemaViolations)
	}
}

func TestUnlistedBuiltinFieldIsWarning(t *testing.T) {
	r := parseWithFixtures(t, docFrontmatter("person", "draft", "birth_date: 1900-01-01"))
	if !anyContains(r.Warnings, "birth_date") {
		t.Errorf("Warnings = %v, want a warning for birth_date from an unlisted extension", r.Warnings)
	}
}

func TestKindDoesNotActivateExtension(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"keep.yml":              "schema_version: \"0.2.0\"\nextensions:\n  recipe: ./extensions/recipe.yml\n",
		"extensions/recipe.yml": "additional_required: [source]\nfields:\n  source: {type: string}\n",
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
	path := filepath.Join(dir, "doc.md")
	if err := os.WriteFile(path, []byte("---\n"+docFrontmatter("recipe", "draft")+"\n---\n\nbody\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	result, err := Parse(path, cfg)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	for _, msg := range append(result.Warnings, result.SchemaViolations...) {
		if strings.Contains(msg, "recipe") || strings.Contains(msg, "source") {
			t.Errorf("kind alone activated the extension: %q", msg)
		}
	}
}

// kindVocabulary is a small kind vocabulary used by the binding tests.
const kindVocabulary = "field: kind\nsections:\n  literary:\n    terms:\n      - term: letter\n        description: A written message.\n      - term: note\n        description: A short record.\n"

// parseWithKindVocabulary parses one document with the given kind line and
// status, in a workspace that binds the kind vocabulary.
func parseWithKindVocabulary(t *testing.T, kindLine, status string) ParseResult {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"keep.yml":              "schema_version: \"0.2.0\"\nvocabularies:\n  kind: ./vocabularies/kind.yml\n",
		"vocabularies/kind.yml": kindVocabulary,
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
	fm := "slug: doc\ntitle: Doc\nstatus: " + status + "\ndate_created: 2026-01-01\ntags: []\n" + kindLine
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

func TestKindUnknownTermWarnsInDraft(t *testing.T) {
	r := parseWithKindVocabulary(t, "kind: memo", "draft")
	if !anyContains(r.Warnings, "memo") {
		t.Errorf("Warnings = %v, want a warning for unknown kind memo", r.Warnings)
	}
}

func TestKindUnknownTermErrorsInReview(t *testing.T) {
	r := parseWithKindVocabulary(t, "kind: memo", "review")
	if !anyContains(r.SchemaViolations, "memo") {
		t.Errorf("SchemaViolations = %v, want an error for unknown kind memo", r.SchemaViolations)
	}
}

func TestKindKnownTermIsClean(t *testing.T) {
	r := parseWithKindVocabulary(t, "kind: letter", "review")
	if anyContains(r.SchemaViolations, "kind") || anyContains(r.Warnings, "kind") {
		t.Errorf("known kind letter: violations %v, warnings %v", r.SchemaViolations, r.Warnings)
	}
}

func TestKindEmptyIsErrorInDraft(t *testing.T) {
	r := parseWithKindVocabulary(t, "kind: \"\"", "draft")
	if !anyContains(r.SchemaViolations, "kind") {
		t.Errorf("SchemaViolations = %v, want an error for an empty kind", r.SchemaViolations)
	}
}

func TestKindMissingIsErrorInDraft(t *testing.T) {
	r := parseWithKindVocabulary(t, "", "draft")
	if !anyContains(r.SchemaViolations, "kind") {
		t.Errorf("SchemaViolations = %v, want an error for a missing kind", r.SchemaViolations)
	}
}
