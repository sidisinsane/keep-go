// Package document parses Keep Markdown documents and manages their frontmatter.
package document

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/sidisinsane/keep-go/internal/config"
	"github.com/sidisinsane/keep-go/internal/schema"
)

// Relation is a typed directed edge from one document to another.
type Relation struct {
	Target       string
	Type         string
	AutoInjected bool
}

// Document is a parsed Keep document.
type Document struct {
	Slug        string
	Title       string
	Kind        string
	Status      string
	DateCreated string
	Tags        []string
	Private     bool
	Summary     string
	Relations   []Relation
	Extensions  []string // names listed in the frontmatter extensions field
	Extra       map[string]any
	SourcePath  string // absolute path on disk
	Path        string // workspace-relative path with forward slashes; empty when no workspace is known
}

// ParseResult carries the document, its schema violations (which fail lint),
// and warnings (which do not).
type ParseResult struct {
	Document         *Document
	SchemaViolations []string
	Warnings         []string
}

// Parse reads and parses a single Markdown file. A file whose frontmatter is
// missing, unclosed or malformed is not an error: it comes back as a result with
// no slug and one schema violation, so lint reports it. An error means the file
// could not be read.
func Parse(path string, cfg *config.Config) (ParseResult, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return ParseResult{}, err
	}

	lines := strings.Split(string(data), "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return unparsed(path, cfg, fmt.Sprintf("%s: no frontmatter block found", path)), nil
	}

	closing := -1
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			closing = i
			break
		}
	}
	if closing == -1 {
		return unparsed(path, cfg, fmt.Sprintf("%s: frontmatter block is not closed", path)), nil
	}

	fmText := strings.Join(lines[1:closing], "\n")
	var fm map[string]any
	if err := yaml.Unmarshal([]byte(fmText), &fm); err != nil {
		return unparsed(path, cfg, fmt.Sprintf("%s: YAML parse error: %v", path, err)), nil
	}

	// Normalise time.Time values to YYYY-MM-DD strings before schema validation.
	// YAML parses unquoted dates (e.g. 2026-01-01) as time.Time, but the schema
	// expects plain date strings.
	normaliseYAML(fm)

	// Schema validation
	violations := schema.ValidateDocument(fm)

	var warnings []string
	if cfg != nil {
		extViolations, extWarnings := checkExtensions(fm, stringVal(fm, "status"), cfg)
		violations = append(violations, extViolations...)
		warnings = append(warnings, extWarnings...)
		kindViolations, kindWarnings := checkKind(fm, stringVal(fm, "status"), cfg)
		violations = append(violations, kindViolations...)
		warnings = append(warnings, kindWarnings...)
		tagViolations, tagWarnings := checkTags(fm, stringVal(fm, "status"), cfg)
		violations = append(violations, tagViolations...)
		warnings = append(warnings, tagWarnings...)
	}

	doc := buildDocument(fm, path)
	doc.Path = workspacePath(path, cfg)
	return ParseResult{Document: doc, SchemaViolations: violations, Warnings: warnings}, nil
}

// unparsed returns the result for a file whose frontmatter could not be read.
// The document has no slug, so it cannot be linked to; it keeps its paths so
// lint can name it.
func unparsed(path string, cfg *config.Config, violation string) ParseResult {
	doc := &Document{
		SourcePath: path,
		Path:       workspacePath(path, cfg),
		Extra:      map[string]any{},
	}
	return ParseResult{Document: doc, SchemaViolations: []string{violation}}
}

// workspacePath returns path relative to the workspace root, with forward
// slashes. It is empty when no config is given or the path is not under the root.
func workspacePath(path string, cfg *config.Config) string {
	if cfg == nil {
		return ""
	}
	rel, err := filepath.Rel(cfg.WorkspaceRoot, path)
	if err != nil {
		return ""
	}
	return filepath.ToSlash(rel)
}

// WriteReciprocal appends a reciprocal relation to a document's frontmatter.
func WriteReciprocal(path, sourceSlug, reciprocalType string) (bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return false, nil
	}

	lines := strings.Split(string(data), "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return false, nil
	}

	closing := -1
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			closing = i
			break
		}
	}
	if closing == -1 {
		return false, nil
	}

	fmText := strings.Join(lines[1:closing], "\n") + "\n"

	var node yaml.Node
	if err := yaml.Unmarshal([]byte(fmText), &node); err != nil {
		return false, nil
	}
	if node.Kind != yaml.DocumentNode || len(node.Content) == 0 {
		return false, nil
	}
	root := node.Content[0]
	if root.Kind != yaml.MappingNode {
		return false, nil
	}

	// Find or create relations node
	relIdx := -1
	for i := 0; i < len(root.Content); i += 2 {
		if root.Content[i].Value == "relations" {
			relIdx = i + 1
			break
		}
	}

	if relIdx == -1 {
		// Append relations key and empty sequence
		root.Content = append(root.Content, &yaml.Node{Kind: yaml.ScalarNode, Value: "relations"})
		seq := &yaml.Node{Kind: yaml.SequenceNode}
		root.Content = append(root.Content, seq)
		relIdx = len(root.Content) - 1
	}

	seq := root.Content[relIdx]
	if seq.Kind != yaml.SequenceNode {
		return false, nil
	}

	newRel := &yaml.Node{
		Kind: yaml.MappingNode,
		Content: []*yaml.Node{
			{Kind: yaml.ScalarNode, Value: "target"},
			{Kind: yaml.ScalarNode, Value: sourceSlug},
			{Kind: yaml.ScalarNode, Value: "type"},
			{Kind: yaml.ScalarNode, Value: reciprocalType},
			{Kind: yaml.ScalarNode, Value: "auto_injected"},
			{Kind: yaml.ScalarNode, Value: "true", Tag: "!!bool"},
		},
	}
	seq.Content = append(seq.Content, newRel)

	out, err := yaml.Marshal(&node)
	if err != nil {
		return false, nil
	}

	// Reassemble
	newLines := append([]string{"---"}, strings.Split(string(out), "\n")...)
	newLines = append(newLines, lines[closing:]...)

	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(strings.Join(newLines, "\n")), 0o644); err != nil {
		return false, nil
	}
	if err := os.Rename(tmp, path); err != nil {
		return false, nil
	}

	return true, nil
}

func buildDocument(fm map[string]any, path string) *Document {
	known := map[string]bool{
		"slug": true, "title": true, "date_created": true,
		"status": true, "tags": true, "kind": true,
		"private": true, "summary": true, "relations": true,
	}

	doc := &Document{
		Slug:        stringVal(fm, "slug"),
		Title:       stringVal(fm, "title"),
		Kind:        stringVal(fm, "kind"),
		Status:      stringVal(fm, "status"),
		DateCreated: dateVal(fm, "date_created"),
		Summary:     stringVal(fm, "summary"),
		SourcePath:  path,
		Extra:       map[string]any{},
	}

	if p, ok := fm["private"].(bool); ok {
		doc.Private = p
	}
	if names, ok := stringList(fm["extensions"]); ok {
		doc.Extensions = names
	}
	if t, ok := fm["tags"].([]any); ok {
		for _, v := range t {
			if s, ok := v.(string); ok {
				doc.Tags = append(doc.Tags, s)
			}
		}
	}
	if r, ok := fm["relations"].([]any); ok {
		for _, v := range r {
			if m, ok := v.(map[string]any); ok {
				rel := Relation{
					Target:       stringVal(m, "target"),
					Type:         stringVal(m, "type"),
					AutoInjected: boolVal(m, "auto_injected"),
				}
				doc.Relations = append(doc.Relations, rel)
			}
		}
	}

	for k, v := range fm {
		if !known[k] {
			if t, ok := v.(time.Time); ok {
				doc.Extra[k] = t.Format("2006-01-02")
			} else {
				doc.Extra[k] = v
			}
		}
	}

	return doc
}

func normaliseYAML(m map[string]any) {
	for k, v := range m {
		switch x := v.(type) {
		case time.Time:
			m[k] = x.Format("2006-01-02")
		case map[string]any:
			normaliseYAML(x)
		}
	}
}

func dateVal(m map[string]any, key string) string {
	v, ok := m[key]
	if !ok {
		return ""
	}
	switch x := v.(type) {
	case string:
		return x
	case time.Time:
		return x.Format("2006-01-02")
	default:
		return fmt.Sprintf("%v", v)
	}
}

func stringVal(m map[string]any, key string) string {
	v, ok := m[key]
	if !ok {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func boolVal(m map[string]any, key string) bool {
	v, ok := m[key]
	if !ok {
		return false
	}
	if b, ok := v.(bool); ok {
		return b
	}
	return false
}
