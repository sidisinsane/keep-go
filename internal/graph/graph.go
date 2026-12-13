// Package graph builds the workspace document graph and serialises it to JSON.
package graph

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/sidisinsane/keep-go/internal/config"
	"github.com/sidisinsane/keep-go/internal/document"
)

// Node represents a document in the graph.
type Node struct {
	Slug    string `json:"slug"`
	Path    string `json:"path"`
	Title   string `json:"title"`
	Kind    string `json:"kind"`
	Status  string `json:"status"`
	Private bool   `json:"private"`
	// Fields holds the x-keep fields the document has, by name. It is empty
	// when none of the document's listed extensions flags a field it has.
	Fields map[string]any `json:"fields"`
}

// Edge represents a relation between documents.
type Edge struct {
	From         string `json:"from"`
	To           string `json:"to"`
	Type         string `json:"type"`
	AutoInjected bool   `json:"auto_injected"`
}

// Graph is the full workspace graph.
type Graph struct {
	GeneratedAt string `json:"generated_at"`
	Nodes       []Node `json:"nodes"`
	Edges       []Edge `json:"edges"`
}

// Build creates a graph from parsed documents. cfg supplies the x-keep fields;
// a nil cfg adds none.
func Build(results []document.ParseResult, cfg *config.Config) *Graph {
	g := &Graph{
		GeneratedAt: time.Now().UTC().Format(time.RFC3339Nano),
	}
	for _, r := range results {
		if len(r.SchemaViolations) > 0 {
			continue
		}
		d := r.Document
		g.Nodes = append(g.Nodes, Node{
			Slug:    d.Slug,
			Path:    d.Path,
			Title:   d.Title,
			Kind:    d.Kind,
			Status:  d.Status,
			Private: d.Private,
			Fields:  keptFields(d, cfg),
		})
		for _, rel := range d.Relations {
			g.Edges = append(g.Edges, Edge{
				From:         d.Slug,
				To:           rel.Target,
				Type:         rel.Type,
				AutoInjected: rel.AutoInjected,
			})
		}
	}
	return g
}

// keptFields returns the x-keep fields the document has. It never returns nil,
// so the node's fields key is always an object.
func keptFields(d *document.Document, cfg *config.Config) map[string]any {
	fields := map[string]any{}
	for _, name := range document.KeptFields(d, cfg) {
		if v, ok := d.Extra[name]; ok && v != nil {
			fields[name] = v
		}
	}
	return fields
}

// Write serialises a graph to disk.
func Write(g *Graph, path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(g, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}
