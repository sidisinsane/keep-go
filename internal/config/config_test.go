package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadValidYML(t *testing.T) {
	cfg, err := Load("testdata")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Completeness.MinRatio != 0.7 {
		t.Errorf("min_ratio = %f, want 0.7", cfg.Completeness.MinRatio)
	}
}

func TestLoadValidYAML(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "keep.yaml"), []byte("schema_version: \"0.1.0\"\nstaleness:\n  draft: { days: 3 }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if draft := cfg.Staleness["draft"].Days; draft == nil || *draft != 3 {
		t.Errorf("draft days = %v, want 3", draft)
	}
}

func TestLoadValidJSON(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "keep.json"), []byte(`{"schema_version":"0.1.0","staleness":{"draft":{"days":5}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if draft := cfg.Staleness["draft"].Days; draft == nil || *draft != 5 {
		t.Errorf("draft days = %v, want 5", draft)
	}
}

func TestLoadPrecedence(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "keep.yml"), []byte("schema_version: \"0.1.0\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "keep.yaml"), []byte("schema_version: \"0.1.0\"\nstaleness:\n  draft: { days: 99 }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	// keep.yml wins; it has no staleness override so defaults apply.
	if draft := cfg.Staleness["draft"].Days; draft == nil || *draft != 14 {
		t.Errorf("draft days = %v, want 14 (default)", draft)
	}
}

func TestDeepMergeListsReplace(t *testing.T) {
	base := map[string]any{
		"completeness": map[string]any{
			"required_fields": []any{"kind", "tags"},
		},
	}
	override := map[string]any{
		"completeness": map[string]any{
			"required_fields": []any{"kind"},
		},
	}
	merged := deepMerge(base, override)
	fields := merged["completeness"].(map[string]any)["required_fields"].([]any)
	if len(fields) != 1 || fields[0] != "kind" {
		t.Errorf("required_fields = %v, want [kind]", fields)
	}
}

func TestDeepMergeMapsMerge(t *testing.T) {
	base := map[string]any{
		"staleness": map[string]any{
			"draft":  map[string]any{"days": 14},
			"review": map[string]any{"days": 28},
		},
	}
	override := map[string]any{
		"staleness": map[string]any{
			"draft": map[string]any{"days": 7},
		},
	}
	merged := deepMerge(base, override)
	st := merged["staleness"].(map[string]any)
	if st["draft"].(map[string]any)["days"] != 7 {
		t.Errorf("draft days = %v, want 7", st["draft"])
	}
	if st["review"].(map[string]any)["days"] != 28 {
		t.Errorf("review days = %v, want 28", st["review"])
	}
}

func TestRelationSymmetryFixed(t *testing.T) {
	cfg, err := Load("testdata")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if _, ok := cfg.RelationSymmetry["contradicts"]; !ok {
		t.Error("relation_symmetry.contradicts missing")
	}
	if _, ok := cfg.RelationSymmetry["supersedes"]; !ok {
		t.Error("relation_symmetry.supersedes missing")
	}
}
func TestLoadMissingFileReturnsError(t *testing.T) {
	dir := t.TempDir()
	_, err := Load(dir)
	if err == nil {
		t.Fatal("Load with no config file: want error, got nil")
	}
	if !strings.Contains(err.Error(), "no keep config file found") {
		t.Errorf("error = %q, want mention of missing config", err)
	}
	if !strings.Contains(err.Error(), "workspace root") {
		t.Errorf("error = %q, want hint about the workspace root", err)
	}
}

func TestLoadMalformedYAMLReturnsError(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "keep.yml"), []byte("schema_version: [unclosed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(dir); err == nil {
		t.Fatal("Load with malformed YAML: want error, got nil")
	}
}

func TestLoadMalformedJSONReturnsError(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "keep.json"), []byte(`{"schema_version":`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(dir); err == nil {
		t.Fatal("Load with malformed JSON: want error, got nil")
	}
}

func TestLoadSchemaViolationReturnsError(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "keep.yml"), []byte("unknown_key: true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(dir); err == nil {
		t.Fatal("Load with schema violation: want error, got nil")
	}
}

// writeWorkspace creates a temporary workspace holding the given files,
// keyed by path relative to the workspace root.
func writeWorkspace(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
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

func TestExtensionKeepReferenceLoadsBuiltIn(t *testing.T) {
	dir := writeWorkspace(t, map[string]string{
		"keep.yml": "schema_version: \"0.1.0\"\nextensions:\n  genealogy: keep:genealogy\n",
	})
	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	ext, ok := cfg.Extensions["genealogy"]
	if !ok {
		t.Fatal("genealogy extension missing")
	}
	if !contains(ext.AdditionalRequired, "birth_date") {
		t.Errorf("additional_required = %v, want birth_date", ext.AdditionalRequired)
	}
}

func TestExtensionRelativePathLoads(t *testing.T) {
	dir := writeWorkspace(t, map[string]string{
		"keep.yml":            "schema_version: \"0.1.0\"\nextensions:\n  mine: ./extensions/mine.yml\n",
		"extensions/mine.yml": "additional_required: [serves]\nfields:\n  serves:\n    type: string\n",
	})
	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	ext, ok := cfg.Extensions["mine"]
	if !ok {
		t.Fatal("mine extension missing")
	}
	if !contains(ext.AdditionalRequired, "serves") {
		t.Errorf("additional_required = %v, want serves", ext.AdditionalRequired)
	}
}

func TestExtensionOverrideByCopyWins(t *testing.T) {
	dir := writeWorkspace(t, map[string]string{
		"keep.yml":                 "schema_version: \"0.1.0\"\nextensions:\n  genealogy: ./extensions/genealogy.yml\n",
		"extensions/genealogy.yml": "additional_required: [birth_date, family_name, nickname]\nfields:\n  birth_date:\n    type: isodate\n  family_name:\n    type: string\n  nickname:\n    type: string\n",
	})
	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !contains(cfg.Extensions["genealogy"].AdditionalRequired, "nickname") {
		t.Errorf("copied genealogy not used: additional_required = %v", cfg.Extensions["genealogy"].AdditionalRequired)
	}
}

func TestExtensionRemoteURLRejected(t *testing.T) {
	dir := writeWorkspace(t, map[string]string{
		"keep.yml": "schema_version: \"0.1.0\"\nextensions:\n  remote: https://example.com/ext.yml\n",
	})
	if _, err := Load(dir); err == nil {
		t.Fatal("Load with remote URL: want error, got nil")
	}
}

func TestExtensionUnknownBuiltInRejected(t *testing.T) {
	dir := writeWorkspace(t, map[string]string{
		"keep.yml": "schema_version: \"0.1.0\"\nextensions:\n  nope: keep:nope\n",
	})
	if _, err := Load(dir); err == nil {
		t.Fatal("Load with unknown keep: name: want error, got nil")
	}
}

func TestExtensionPathOutsideWorkspaceRejected(t *testing.T) {
	dir := writeWorkspace(t, map[string]string{
		"keep.yml": "schema_version: \"0.1.0\"\nextensions:\n  outside: ../outside.yml\n",
	})
	if _, err := Load(dir); err == nil {
		t.Fatal("Load with path outside workspace: want error, got nil")
	}
}

func TestExtensionMalformedFileReturnsError(t *testing.T) {
	dir := writeWorkspace(t, map[string]string{
		"keep.yml":           "schema_version: \"0.1.0\"\nextensions:\n  bad: ./extensions/bad.yml\n",
		"extensions/bad.yml": "applies_when: [unclosed\n",
	})
	if _, err := Load(dir); err == nil {
		t.Fatal("Load with malformed extension file: want error, got nil")
	}
}

func contains(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}

func TestGeneratedBannerDefault(t *testing.T) {
	dir := writeWorkspace(t, map[string]string{"keep.yml": "schema_version: \"0.1.0\"\n"})
	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	want := "<!-- Auto-generated by keep. Do not edit. -->"
	if cfg.GeneratedBanner != want {
		t.Errorf("GeneratedBanner = %q, want %q", cfg.GeneratedBanner, want)
	}
}

func TestGeneratedBannerOverride(t *testing.T) {
	dir := writeWorkspace(t, map[string]string{
		"keep.yml": "schema_version: \"0.1.0\"\ngenerated_banner: \"<!-- gen -->\"\n",
	})
	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.GeneratedBanner != "<!-- gen -->" {
		t.Errorf("GeneratedBanner = %q, want the override", cfg.GeneratedBanner)
	}
}

func TestGeneratedBannerEmptyRejected(t *testing.T) {
	dir := writeWorkspace(t, map[string]string{
		"keep.yml": "schema_version: \"0.1.0\"\ngenerated_banner: \"\"\n",
	})
	if _, err := Load(dir); err == nil {
		t.Fatal("an empty generated_banner would match every file; want an error")
	}
}

func TestIndexPathDefaultsToRootIndex(t *testing.T) {
	dir := writeWorkspace(t, map[string]string{"keep.yml": "schema_version: \"0.1.0\"\n"})
	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if want := filepath.Join(dir, "index.md"); cfg.IndexPath != want {
		t.Errorf("IndexPath = %q, want %q", cfg.IndexPath, want)
	}
}

func TestIndexPathOverride(t *testing.T) {
	dir := writeWorkspace(t, map[string]string{
		"keep.yml": "schema_version: \"0.1.0\"\nindex: docs/index.md\n",
	})
	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if want := filepath.Join(dir, "docs", "index.md"); cfg.IndexPath != want {
		t.Errorf("IndexPath = %q, want %q", cfg.IndexPath, want)
	}
}

func TestIndexPathRejectsEscapesAndReservedFiles(t *testing.T) {
	for _, bad := range []string{"/tmp/index.md", "../index.md", ".keep/index.md", "keep.yml"} {
		t.Run(bad, func(t *testing.T) {
			dir := writeWorkspace(t, map[string]string{
				"keep.yml": "schema_version: \"0.1.0\"\nindex: \"" + bad + "\"\n",
			})
			if _, err := Load(dir); err == nil {
				t.Errorf("index %q: want an error, got nil", bad)
			}
		})
	}
}

func TestExtensionKeepFlag(t *testing.T) {
	dir := writeWorkspace(t, map[string]string{
		"keep.yml":           "schema_version: \"0.1.0\"\nextensions:\n  ext: ./extensions/ext.yml\n",
		"extensions/ext.yml": "fields:\n  code: {type: string, x-keep: true}\n  other: {type: string}\n",
	})
	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	fields := cfg.Extensions["ext"].Fields
	if !fields["code"].Keep {
		t.Error("code: Keep = false, want true")
	}
	if fields["other"].Keep {
		t.Error("other: Keep = true, want false (no x-keep flag)")
	}
}

func TestExtensionKeepMustBeBoolean(t *testing.T) {
	dir := writeWorkspace(t, map[string]string{
		"keep.yml":           "schema_version: \"0.1.0\"\nextensions:\n  ext: ./extensions/ext.yml\n",
		"extensions/ext.yml": "fields:\n  code: {type: string, x-keep: \"yes\"}\n",
	})
	if _, err := Load(dir); err == nil {
		t.Fatal("Load with non-boolean x-keep: want error, got nil")
	}
}

func TestExtensionAppliesWhenIsLoadError(t *testing.T) {
	dir := writeWorkspace(t, map[string]string{
		"keep.yml":           "schema_version: \"0.2.0\"\nextensions:\n  ext: ./extensions/ext.yml\n",
		"extensions/ext.yml": "applies_when: {kind: note}\nfields:\n  code: {type: string}\n",
	})
	_, err := Load(dir)
	if err == nil || !strings.Contains(err.Error(), "applies_when") {
		t.Fatalf("Load with applies_when: err = %v, want an error naming applies_when", err)
	}
}

const kindVocabularyFile = "field: kind\nsections:\n  literary:\n    terms:\n      - term: letter\n        description: A written message.\n      - term: note\n        description: A short record.\n"

func TestVocabularyBindingLoads(t *testing.T) {
	dir := writeWorkspace(t, map[string]string{
		"keep.yml":              "schema_version: \"0.2.0\"\nvocabularies:\n  kind: ./vocabularies/kind.yml\n",
		"vocabularies/kind.yml": kindVocabularyFile,
	})
	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	v, ok := cfg.Vocabularies["kind"]
	if !ok {
		t.Fatal("kind vocabulary not bound")
	}
	if !contains(v.Terms, "letter") || !contains(v.Terms, "note") || len(v.Terms) != 2 {
		t.Errorf("terms = %v, want [letter note]", v.Terms)
	}
}

func TestVocabularyFileIsValidated(t *testing.T) {
	dir := writeWorkspace(t, map[string]string{
		"keep.yml":              "schema_version: \"0.2.0\"\nvocabularies:\n  kind: ./vocabularies/kind.yml\n",
		"vocabularies/kind.yml": "field: kind\n",
	})
	if _, err := Load(dir); err == nil {
		t.Fatal("Load with a vocabulary that has no sections: want error, got nil")
	}
}

func TestVocabularyFieldMustMatchKey(t *testing.T) {
	dir := writeWorkspace(t, map[string]string{
		"keep.yml":              "schema_version: \"0.2.0\"\nvocabularies:\n  kind: ./vocabularies/kind.yml\n",
		"vocabularies/kind.yml": "field: tags\nsections:\n  a:\n    terms:\n      - term: letter\n        description: A written message.\n",
	})
	if _, err := Load(dir); err == nil {
		t.Fatal("Load with field tags bound as kind: want error, got nil")
	}
}

func TestVocabularyPathOutsideWorkspaceRejected(t *testing.T) {
	dir := writeWorkspace(t, map[string]string{
		"keep.yml": "schema_version: \"0.2.0\"\nvocabularies:\n  kind: ../kind.yml\n",
	})
	if _, err := Load(dir); err == nil {
		t.Fatal("Load with a vocabulary outside the workspace: want error, got nil")
	}
}

func TestTagsRelatedTagMustBeATerm(t *testing.T) {
	dir := writeWorkspace(t, map[string]string{
		"keep.yml":              "schema_version: \"0.2.0\"\nvocabularies:\n  tags: ./vocabularies/tags.yml\n",
		"vocabularies/tags.yml": "field: tags\nsections:\n  genre:\n    terms:\n      - term: novel\n        description: Long fiction.\n        related:\n          tags: [missing]\n",
	})
	if _, err := Load(dir); err == nil || !strings.Contains(err.Error(), "missing") {
		t.Fatalf("Load with a related tag that is not a term: err = %v, want an error naming missing", err)
	}
}

func TestTagsRelatedTagValidLoads(t *testing.T) {
	dir := writeWorkspace(t, map[string]string{
		"keep.yml":              "schema_version: \"0.2.0\"\nvocabularies:\n  tags: ./vocabularies/tags.yml\n",
		"vocabularies/tags.yml": "field: tags\nsections:\n  genre:\n    terms:\n      - term: novel\n        description: Long fiction.\n        related:\n          tags: [classic]\n      - term: classic\n        description: Old canon.\n",
	})
	if _, err := Load(dir); err != nil {
		t.Fatalf("Load with a related tag that is a term: %v", err)
	}
}

func TestTagsRelatedOtherKeysNotChecked(t *testing.T) {
	dir := writeWorkspace(t, map[string]string{
		"keep.yml":              "schema_version: \"0.2.0\"\nvocabularies:\n  tags: ./vocabularies/tags.yml\n",
		"vocabularies/tags.yml": "field: tags\nsections:\n  genre:\n    terms:\n      - term: novel\n        description: Long fiction.\n        related:\n          kind: [letter]\n",
	})
	if _, err := Load(dir); err != nil {
		t.Fatalf("Load with a related entry under another key: %v", err)
	}
}
