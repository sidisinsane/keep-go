// Package config reads, validates and merges workspace configuration for Keep.
package config

import (
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/sidisinsane/keep-go/internal/schema"
)

//go:embed keep.defaults.json
var defaultsJSON []byte

// builtinExtensions holds the extensions the app ships, referenced as keep:<name>.
//
//go:embed extensions/*.yml
var builtinExtensions embed.FS

var configFileCandidates = []string{
	"keep.yml",
	"keep.yaml",
	"keep.json",
}

// StalenessThreshold holds the days threshold for a status; nil means never stale.
type StalenessThreshold struct {
	Days *int
}

// CompletenessConfig holds completeness scoring thresholds.
type CompletenessConfig struct {
	MinRatio          float64
	RequiredFields    []string
	RequiredRelations int
}

// RelationSymmetry describes symmetry and reciprocal type for a relation.
type RelationSymmetry struct {
	Symmetric      bool
	ReciprocalType string
}

// ExtensionField describes a single field in a user-defined extension.
type ExtensionField struct {
	Type string
	Enum []string
	Keep bool // x-keep: the field is shown in index.md and graph.json
}

// Extension describes an extension declaration.
type Extension struct {
	AdditionalRequired []string
	Fields             map[string]ExtensionField
}

// Config is the fully merged runtime configuration for a workspace.
type Config struct {
	SchemaVersion    int
	Staleness        map[string]StalenessThreshold
	Completeness     CompletenessConfig
	RelationSymmetry map[string]RelationSymmetry
	Extensions       map[string]Extension
	Vocabularies     map[string]Vocabulary // by frontmatter field
	WorkspaceRoot    string
	KeepDir          string
	GraphPath        string
	StatePath        string
	IndexPath        string
	GeneratedBanner  string
}

// Load reads, validates and merges workspace configuration.
func Load(workspaceRoot string) (*Config, error) {
	// 1. Read app defaults.
	var defaults map[string]any
	if err := json.Unmarshal(defaultsJSON, &defaults); err != nil {
		return nil, fmt.Errorf("unmarshal defaults: %w", err)
	}

	// 2. Probe config files.
	var workspaceRaw map[string]any
	var found string
	for _, name := range configFileCandidates {
		p := filepath.Join(workspaceRoot, name)
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		found = p
		if filepath.Ext(name) == ".json" {
			if err := json.Unmarshal(data, &workspaceRaw); err != nil {
				return nil, fmt.Errorf("parse %s: %w", name, err)
			}
		} else {
			if err := yaml.Unmarshal(data, &workspaceRaw); err != nil {
				return nil, fmt.Errorf("parse %s: %w", name, err)
			}
		}
		break
	}

	if found == "" {
		return nil, fmt.Errorf("no keep config file found in %s (keep.yml, keep.yaml, or keep.json)\nMake sure you are running 'keep' from your workspace root", workspaceRoot)
	}

	// 3. Validate workspace config against schema.
	normaliseYAML(workspaceRaw)
	if violations := schema.ValidateConfig(workspaceRaw); len(violations) > 0 {
		return nil, fmt.Errorf("invalid config:\n%s", strings.Join(violations, "\n"))
	}

	// 4. Deep-merge.
	merged := deepMerge(defaults, workspaceRaw)

	// 5. Populate Config.
	cfg, err := buildConfig(merged)
	if err != nil {
		return nil, err
	}

	// 6. Resolve extension references.
	refs, _ := merged["extensions"].(map[string]any)
	cfg.Extensions, err = loadExtensions(workspaceRoot, refs)
	if err != nil {
		return nil, err
	}

	// 6b. Resolve vocabulary references.
	vocabRefs, _ := merged["vocabularies"].(map[string]any)
	cfg.Vocabularies, err = loadVocabularies(workspaceRoot, vocabRefs)
	if err != nil {
		return nil, err
	}

	cfg.WorkspaceRoot = workspaceRoot
	cfg.KeepDir = filepath.Join(workspaceRoot, ".keep")
	cfg.GraphPath = filepath.Join(cfg.KeepDir, "graph.json")
	cfg.StatePath = filepath.Join(cfg.KeepDir, "state.json")
	indexFile, err := indexPath(workspaceRoot, stringValue(merged, "index"))
	if err != nil {
		return nil, err
	}
	cfg.IndexPath = indexFile

	return cfg, nil
}

func buildConfig(raw map[string]any) (*Config, error) {
	cfg := &Config{
		SchemaVersion:    intValue(raw, "schema_version"),
		GeneratedBanner:  stringValue(raw, "generated_banner"),
		Staleness:        map[string]StalenessThreshold{},
		RelationSymmetry: map[string]RelationSymmetry{},
		Extensions:       map[string]Extension{},
	}

	if s, ok := raw["staleness"].(map[string]any); ok {
		for k, v := range s {
			if m, ok := v.(map[string]any); ok {
				cfg.Staleness[k] = StalenessThreshold{Days: intPtrValue(m, "days")}
			}
		}
	}

	if c, ok := raw["completeness"].(map[string]any); ok {
		cfg.Completeness = CompletenessConfig{
			MinRatio:          floatValue(c, "min_ratio"),
			RequiredFields:    stringSliceValue(c, "required_fields"),
			RequiredRelations: intValue(c, "required_relations"),
		}
	}

	if rs, ok := raw["relation_symmetry"].(map[string]any); ok {
		for k, v := range rs {
			if m, ok := v.(map[string]any); ok {
				cfg.RelationSymmetry[k] = RelationSymmetry{
					Symmetric:      boolValue(m, "symmetric"),
					ReciprocalType: stringValue(m, "reciprocal_type"),
				}
			}
		}
	}

	return cfg, nil
}

// loadExtensions resolves each extension reference in the workspace config.
// A reference is either keep:<name> for a built-in, or a path relative to the
// workspace root.
func loadExtensions(workspaceRoot string, refs map[string]any) (map[string]Extension, error) {
	out := make(map[string]Extension, len(refs))
	for name, v := range refs {
		ref, ok := v.(string)
		if !ok {
			return nil, fmt.Errorf("extension %q: reference must be a string", name)
		}
		data, err := readExtensionRef(workspaceRoot, ref)
		if err != nil {
			return nil, fmt.Errorf("extension %q: %w", name, err)
		}
		var raw map[string]any
		if err := yaml.Unmarshal(data, &raw); err != nil {
			return nil, fmt.Errorf("extension %q: parse %s: %w", name, ref, err)
		}
		normaliseYAML(raw)
		ext, err := buildExtension(raw)
		if err != nil {
			return nil, fmt.Errorf("extension %q: %w", name, err)
		}
		out[name] = ext
	}
	return out, nil
}

// readExtensionRef returns the bytes behind one extension reference.
func readExtensionRef(workspaceRoot, ref string) ([]byte, error) {
	if name, ok := strings.CutPrefix(ref, "keep:"); ok {
		data, err := builtinExtensions.ReadFile("extensions/" + name + ".yml")
		if err != nil {
			return nil, fmt.Errorf("unknown built-in extension %q", name)
		}
		return data, nil
	}
	if strings.Contains(ref, "://") {
		return nil, fmt.Errorf("remote references are not supported: %s", ref)
	}
	p, err := workspacePath(workspaceRoot, ref)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(p)
}

// workspacePath resolves a relative path from keep.yml to a path inside the
// workspace. Absolute paths and paths that leave the workspace are rejected.
func workspacePath(root, ref string) (string, error) {
	if filepath.IsAbs(ref) {
		return "", fmt.Errorf("absolute paths are not supported: %s", ref)
	}
	p := filepath.Join(root, filepath.Clean(ref))
	rel, err := filepath.Rel(root, p)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path is outside the workspace: %s", ref)
	}
	return p, nil
}

// indexPath resolves the index key to a file inside the workspace. The index
// may not be keep.yml or anything under .keep/, which keep owns.
func indexPath(root, ref string) (string, error) {
	p, err := workspacePath(root, ref)
	if err != nil {
		return "", err
	}
	rel, _ := filepath.Rel(root, p)
	first := strings.SplitN(filepath.ToSlash(rel), "/", 2)[0]
	if first == ".keep" || rel == "keep.yml" {
		return "", fmt.Errorf("index may not be %s: keep owns that path", ref)
	}
	return p, nil
}

// buildExtension reads an extension file. A field's x-keep flag must be a
// boolean; any other value is an error.
func buildExtension(raw map[string]any) (Extension, error) {
	ext := Extension{
		AdditionalRequired: stringSliceValue(raw, "additional_required"),
		Fields:             map[string]ExtensionField{},
	}
	if _, present := raw["applies_when"]; present {
		return Extension{}, fmt.Errorf("applies_when is no longer supported: remove it. Extensions are activated only by the extensions field of a document")
	}
	if f, ok := raw["fields"].(map[string]any); ok {
		for k, v := range f {
			fm, ok := v.(map[string]any)
			if !ok {
				continue
			}
			field := ExtensionField{
				Type: stringValue(fm, "type"),
				Enum: stringSliceValue(fm, "enum"),
			}
			if flag, present := fm["x-keep"]; present {
				b, ok := flag.(bool)
				if !ok {
					return Extension{}, fmt.Errorf("field %q: x-keep must be true or false", k)
				}
				field.Keep = b
			}
			ext.Fields[k] = field
		}
	}
	return ext, nil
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

func deepMerge(base, override map[string]any) map[string]any {
	result := make(map[string]any, len(base))
	for k, v := range base {
		result[k] = deepCopy(v)
	}
	for k, v := range override {
		if bm, ok := result[k].(map[string]any); ok {
			if vm, ok := v.(map[string]any); ok {
				result[k] = deepMerge(bm, vm)
				continue
			}
		}
		result[k] = deepCopy(v)
	}
	return result
}

func deepCopy(v any) any {
	switch x := v.(type) {
	case map[string]any:
		m := make(map[string]any, len(x))
		for k, v2 := range x {
			m[k] = deepCopy(v2)
		}
		return m
	case []any:
		s := make([]any, len(x))
		for i, v2 := range x {
			s[i] = deepCopy(v2)
		}
		return s
	default:
		return v
	}
}

func intValue(m map[string]any, key string) int {
	v, ok := m[key]
	if !ok {
		return 0
	}
	switch x := v.(type) {
	case int:
		return x
	case int64:
		return int(x)
	case float64:
		return int(x)
	default:
		return 0
	}
}

func intPtrValue(m map[string]any, key string) *int {
	v, ok := m[key]
	if !ok {
		return nil
	}
	if v == nil {
		return nil
	}
	switch x := v.(type) {
	case int:
		return &x
	case int64:
		i := int(x)
		return &i
	case float64:
		i := int(x)
		return &i
	default:
		return nil
	}
}

func floatValue(m map[string]any, key string) float64 {
	v, ok := m[key]
	if !ok {
		return 0
	}
	switch x := v.(type) {
	case float64:
		return x
	case float32:
		return float64(x)
	case int:
		return float64(x)
	case int64:
		return float64(x)
	default:
		return 0
	}
}

func stringValue(m map[string]any, key string) string {
	v, ok := m[key]
	if !ok {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func boolValue(m map[string]any, key string) bool {
	v, ok := m[key]
	if !ok {
		return false
	}
	if b, ok := v.(bool); ok {
		return b
	}
	return false
}

func stringSliceValue(m map[string]any, key string) []string {
	v, ok := m[key]
	if !ok {
		return nil
	}
	if s, ok := v.([]any); ok {
		out := make([]string, len(s))
		for i, item := range s {
			if str, ok := item.(string); ok {
				out[i] = str
			}
		}
		return out
	}
	return nil
}
