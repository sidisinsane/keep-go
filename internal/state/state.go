// Package state manages the workspace state store, tracking per-document hashes and modification times.
package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/sidisinsane/keep-go/internal/config"
	"github.com/sidisinsane/keep-go/internal/document"
	"github.com/sidisinsane/keep-go/internal/hashing"
)

// SchemaVersion is the current state file format version.
const SchemaVersion = 1

// DocumentState holds per-document state.
type DocumentState struct {
	Path                       string `json:"path"`
	LastMeaningfulModification string `json:"last_meaningful_modification"`
	ContentHash                string `json:"content_hash"`
	MeaningfulHash             string `json:"meaningful_hash"`
	StatusAtLastCheck          string `json:"status_at_last_check"`
}

// State is the full workspace state store.
type State struct {
	SchemaVersion int                      `json:"schema_version"`
	GeneratedAt   string                   `json:"generated_at"`
	Documents     map[string]DocumentState `json:"documents"`
}

// Load reads state from disk. A missing file is a first run and gives an empty
// state. A file that cannot be read or parsed is an error, so a corrupt state
// never resets the staleness clocks without a word.
func Load(path string) (*State, error) {
	empty := func() *State { return &State{SchemaVersion: SchemaVersion, Documents: map[string]DocumentState{}} }
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return empty(), nil
	}
	if err != nil {
		return nil, err
	}
	var s State
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("%s: corrupt state file, delete it to start over: %w", path, err)
	}
	if s.Documents == nil {
		s.Documents = map[string]DocumentState{}
	}
	return &s, nil
}

// Update recomputes state from the current document set.
func Update(current *State, results []document.ParseResult, cfg *config.Config) *State {
	updated := &State{
		SchemaVersion: SchemaVersion,
		GeneratedAt:   now(),
		Documents:     map[string]DocumentState{},
	}

	for _, r := range results {
		if len(r.SchemaViolations) > 0 {
			keepInvalid(updated, current, r.Document)
			continue
		}
		d := r.Document
		extFields := fieldsForKind(d.Kind, cfg.Extensions)
		cHash := hashing.ContentHash(d)
		mHash := hashing.MeaningfulHash(d, extFields)

		existing, ok := current.Documents[d.Slug]
		var next DocumentState
		switch {
		case !ok:
			info, err := os.Stat(d.SourcePath)
			mtime := now()
			if err == nil {
				mtime = info.ModTime().UTC().Format(time.RFC3339Nano)
			}
			next = DocumentState{
				LastMeaningfulModification: mtime,
				ContentHash:                cHash,
				MeaningfulHash:             mHash,
				StatusAtLastCheck:          d.Status,
			}
		case existing.ContentHash == cHash:
			next = existing
		case existing.MeaningfulHash == mHash:
			next = DocumentState{
				LastMeaningfulModification: existing.LastMeaningfulModification,
				ContentHash:                cHash,
				MeaningfulHash:             mHash,
				StatusAtLastCheck:          d.Status,
			}
		default:
			next = DocumentState{
				LastMeaningfulModification: now(),
				ContentHash:                cHash,
				MeaningfulHash:             mHash,
				StatusAtLastCheck:          d.Status,
			}
		}
		// The path is always the current one, so an entry written before the
		// path field existed, or a moved document, is corrected here.
		next.Path = d.Path
		updated.Documents[d.Slug] = next
	}

	return updated
}

// Write persists state to disk.
func Write(s *State, path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}

func now() string {
	return time.Now().UTC().Format(time.RFC3339Nano)
}

func fieldsForKind(kind string, extensions map[string]config.Extension) []string {
	var result []string
	for _, ext := range extensions {
		if ext.AppliesWhen["kind"] == kind {
			for name := range ext.Fields {
				result = append(result, name)
			}
		}
	}
	return result
}

// keepInvalid carries a document that is on disk but currently fails validation
// over to the new state, unchanged except for its path. Its modification history
// survives until the document is fixed. A document without a slug, or with no
// state entry yet, has nothing to carry.
func keepInvalid(updated, current *State, d *document.Document) {
	if d.Slug == "" {
		return
	}
	existing, ok := current.Documents[d.Slug]
	if !ok {
		return
	}
	existing.Path = d.Path
	updated.Documents[d.Slug] = existing
}
