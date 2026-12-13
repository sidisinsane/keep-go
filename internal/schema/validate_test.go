package schema

import (
	"strings"
	"testing"
)

func TestValidateDocumentValid(t *testing.T) {
	fm := map[string]any{
		"slug":         "ragu",
		"title":        "Ragù alla Bolognese",
		"kind":         "recipe",
		"status":       "published",
		"date_created": "2026-01-10",
		"tags":         []any{"italian", "pasta"},
	}
	violations := ValidateDocument(fm)
	if len(violations) > 0 {
		t.Fatalf("expected no violations, got %v", violations)
	}
}

func TestValidateDocumentMissingRequired(t *testing.T) {
	fm := map[string]any{
		"slug":         "ragu",
		"title":        "Ragù",
		"status":       "published",
		"date_created": "2026-01-10",
		"tags":         []any{"italian"},
	}
	violations := ValidateDocument(fm)
	found := false
	for _, v := range violations {
		if strings.Contains(v, "kind") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected violation containing 'kind', got %v", violations)
	}
}

func TestValidateDocumentInvalidStatus(t *testing.T) {
	fm := map[string]any{
		"slug":         "ragu",
		"title":        "Ragù",
		"kind":         "recipe",
		"status":       "banana",
		"date_created": "2026-01-10",
		"tags":         []any{"italian"},
	}
	violations := ValidateDocument(fm)
	if len(violations) == 0 {
		t.Fatal("expected violations for invalid status, got none")
	}
}

func TestValidateDocumentInvalidRelationType(t *testing.T) {
	fm := map[string]any{
		"slug":         "ragu",
		"title":        "Ragù",
		"kind":         "recipe",
		"status":       "published",
		"date_created": "2026-01-10",
		"tags":         []any{"italian"},
		"relations": []any{
			map[string]any{"target": "soffritto", "type": "loves"},
		},
	}
	violations := ValidateDocument(fm)
	if len(violations) == 0 {
		t.Fatal("expected violations for invalid relation type, got none")
	}
}

func TestValidateDocumentExhaustive(t *testing.T) {
	fm := map[string]any{
		"slug":         "ragu",
		"title":        "Ragù",
		"status":       "banana",
		"date_created": "2026-01-10",
		"tags":         []any{"italian"},
		"relations": []any{
			map[string]any{"target": "soffritto", "type": "loves"},
		},
	}
	violations := ValidateDocument(fm)
	if len(violations) < 3 {
		t.Fatalf("expected at least 3 violations, got %d: %v", len(violations), violations)
	}
}

func TestValidateConfigValid(t *testing.T) {
	fm := map[string]any{
		"schema_version": "0.1.0",
		"staleness": map[string]any{
			"draft": map[string]any{"days": 14},
		},
	}
	violations := ValidateConfig(fm)
	if len(violations) > 0 {
		t.Fatalf("expected no violations, got %v", violations)
	}
}

func TestValidateConfigInvalid(t *testing.T) {
	fm := map[string]any{
		"schema_version": 99,
	}
	violations := ValidateConfig(fm)
	if len(violations) == 0 {
		t.Fatal("expected violations for invalid schema_version")
	}
}
