// Package index builds and renders the Markdown index table for a keep workspace.
package index

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/sidisinsane/keep-go/internal/config"
	"github.com/sidisinsane/keep-go/internal/document"
)

// IndexRow is a single entry in the index table.
type IndexRow struct {
	Slug    string
	Path    string
	Title   string
	Kind    string
	Status  string
	Summary string
	// Fields holds the x-keep fields of the document's listed extensions, by
	// name. A flagged field the document lacks has an empty value.
	Fields map[string]string
}

// fixedColumns are the columns every index table has, in order.
var fixedColumns = []string{"slug", "path", "title", "kind", "status", "summary"}

// Build creates index rows from parsed documents. cfg supplies the x-keep
// fields; a nil cfg adds none.
func Build(results []document.ParseResult, cfg *config.Config) []IndexRow {
	var rows []IndexRow
	for _, r := range results {
		if len(r.SchemaViolations) > 0 {
			continue
		}
		d := r.Document
		if d.Private {
			continue
		}
		rows = append(rows, IndexRow{
			Slug:    d.Slug,
			Path:    d.Path,
			Title:   d.Title,
			Kind:    d.Kind,
			Status:  d.Status,
			Summary: d.Summary,
			Fields:  keptValues(d, cfg),
		})
	}
	sort.Slice(rows, func(i, j int) bool {
		return rows[i].Slug < rows[j].Slug
	})
	return rows
}

// keptValues returns the cell text for each x-keep field the document's listed
// extensions flag.
func keptValues(d *document.Document, cfg *config.Config) map[string]string {
	names := document.KeptFields(d, cfg)
	if len(names) == 0 {
		return nil
	}
	values := make(map[string]string, len(names))
	for _, name := range names {
		values[name] = cell(d.Extra[name])
	}
	return values
}

// cell formats a value for one Markdown table cell: nil is empty, and a pipe
// or newline cannot break the row.
func cell(v any) string {
	if v == nil {
		return ""
	}
	s := fmt.Sprint(v)
	s = strings.ReplaceAll(s, "|", `\|`)
	return strings.ReplaceAll(s, "\n", " ")
}

// flaggedColumns returns the sorted union of the x-keep fields across rows.
func flaggedColumns(rows []IndexRow) []string {
	seen := map[string]bool{}
	var names []string
	for _, row := range rows {
		for name := range row.Fields {
			if !seen[name] {
				seen[name] = true
				names = append(names, name)
			}
		}
	}
	sort.Strings(names)
	return names
}

// Render returns the Markdown table string, opened by banner, the configured
// generated_banner text. Each x-keep field becomes a column after the fixed ones.
func Render(rows []IndexRow, banner string) string {
	columns := flaggedColumns(rows)

	header := append([]string{}, fixedColumns...)
	separator := []string{"----", "----", "-----", "----", "------", "-------"}
	header = append(header, columns...)
	for range columns {
		separator = append(separator, "----")
	}

	var lines []string
	lines = append(lines, banner)
	lines = append(lines, "")
	lines = append(lines, "| "+strings.Join(header, " | ")+" |")
	lines = append(lines, "| "+strings.Join(separator, " | ")+" |")
	for _, row := range rows {
		cells := []string{row.Slug, row.Path, row.Title, row.Kind, row.Status, row.Summary}
		for _, name := range columns {
			cells = append(cells, row.Fields[name])
		}
		lines = append(lines, "| "+strings.Join(cells, " | ")+" |")
	}
	lines = append(lines, "")
	return strings.Join(lines, "\n")
}

// Write renders the index under banner and writes it to path.
func Write(rows []IndexRow, banner, path string) error {
	return os.WriteFile(path, []byte(Render(rows, banner)), 0o644)
}
