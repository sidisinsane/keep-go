package index

import (
	"strings"
	"testing"

	"github.com/sidisinsane/keep-go/internal/config"
	"github.com/sidisinsane/keep-go/internal/document"
)

func makeIndexResults() []document.ParseResult {
	return []document.ParseResult{
		{
			Document: &document.Document{
				Slug:    "ragu",
				Title:   "Ragù alla Bolognese",
				Kind:    "recipe",
				Status:  "published",
				Summary: "Classic slow-cooked Bolognese built on a soffritto base.",
			},
		},
		{
			Document: &document.Document{
				Slug:    "soffritto",
				Title:   "Soffritto Base",
				Kind:    "recipe",
				Status:  "canon",
				Summary: "Foundational aromatic base.",
			},
		},
		{
			Document: &document.Document{
				Slug:    "marcella-hazan",
				Title:   "Marcella Hazan",
				Kind:    "person",
				Status:  "published",
				Summary: "Italian cooking teacher.",
				Private: true,
			},
		},
		{
			Document: &document.Document{
				Slug:    "unfinished-idea",
				Title:   "Unfinished Idea",
				Kind:    "note",
				Status:  "draft",
				Summary: "A half-formed thought.",
			},
			SchemaViolations: []string{"missing field"},
		},
	}
}

func TestBuildOnlyValidDocuments(t *testing.T) {
	results := makeIndexResults()
	rows := Build(results, nil)
	for _, r := range rows {
		if r.Slug == "unfinished-idea" {
			t.Fatal("schema-invalid document should not be in index")
		}
	}
}

func TestBuildExcludesPrivate(t *testing.T) {
	results := makeIndexResults()
	rows := Build(results, nil)
	for _, r := range rows {
		if r.Slug == "marcella-hazan" {
			t.Fatal("private document should not be in index")
		}
	}
}

func TestBuildSortedBySlug(t *testing.T) {
	results := makeIndexResults()
	rows := Build(results, nil)
	for i := 1; i < len(rows); i++ {
		if rows[i].Slug < rows[i-1].Slug {
			t.Fatalf("not sorted: %s before %s", rows[i-1].Slug, rows[i].Slug)
		}
	}
}

func TestRenderSeparatorWidths(t *testing.T) {
	rows := []IndexRow{
		{Slug: "ragu", Title: "Ragù", Kind: "recipe", Status: "published", Summary: "Classic"},
	}
	rendered := Render(rows)
	wantSep := "| ---- | ---- | ----- | ---- | ------ | ------- |"
	if !strings.Contains(rendered, wantSep) {
		t.Errorf("separator not found in:\n%s", rendered)
	}
}

func TestRenderTrailingNewline(t *testing.T) {
	rows := []IndexRow{
		{Slug: "ragu", Title: "Ragù", Kind: "recipe", Status: "published", Summary: "Classic"},
	}
	rendered := Render(rows)
	if !strings.HasSuffix(rendered, "\n") {
		t.Error("rendered output missing trailing newline")
	}
}

func TestBuildCarriesPath(t *testing.T) {
	results := []document.ParseResult{{Document: &document.Document{
		Slug: "ragu", Path: "recipes/ragu.md", Title: "Ragù", Kind: "recipe", Status: "published",
	}}}
	rows := Build(results, nil)
	if len(rows) != 1 || rows[0].Path != "recipes/ragu.md" {
		t.Fatalf("rows = %+v, want one row with Path recipes/ragu.md", rows)
	}
}

func TestRenderShowsPathColumn(t *testing.T) {
	rows := []IndexRow{
		{Slug: "ragu", Path: "recipes/ragu.md", Title: "Ragù", Kind: "recipe", Status: "published", Summary: "Classic"},
	}
	rendered := Render(rows)
	if !strings.Contains(rendered, "| slug | path | title | kind | status | summary |") {
		t.Errorf("header has no path column:\n%s", rendered)
	}
	if !strings.Contains(rendered, "| ragu | recipes/ragu.md | Ragù | recipe | published | Classic |") {
		t.Errorf("row has no path cell:\n%s", rendered)
	}
}

func TestBuildFlaggedFieldColumn(t *testing.T) {
	cfg := &config.Config{Extensions: map[string]config.Extension{
		"ext": {Fields: map[string]config.ExtensionField{"code": {Keep: true}}},
	}}
	results := []document.ParseResult{{Document: &document.Document{
		Slug: "x", Path: "x.md", Title: "X", Kind: "note", Status: "draft", Summary: "s",
		Extensions: []string{"ext"}, Extra: map[string]any{"code": "X1"},
	}}}
	rows := Build(results, cfg)
	if len(rows) != 1 || rows[0].Fields["code"] != "X1" {
		t.Fatalf("rows = %+v, want one row with code X1", rows)
	}
	rendered := Render(rows)
	if !strings.Contains(rendered, "| slug | path | title | kind | status | summary | code |") {
		t.Errorf("header has no flagged column:\n%s", rendered)
	}
	if !strings.Contains(rendered, "| x | x.md | X | note | draft | s | X1 |") {
		t.Errorf("row has no flagged cell:\n%s", rendered)
	}
}
