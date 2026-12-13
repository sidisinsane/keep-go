package config

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/sidisinsane/keep-go/internal/schema"
)

// Vocabulary is a controlled vocabulary bound to one frontmatter field.
type Vocabulary struct {
	Field string
	Terms []string // sorted; every term in every section of the file
}

// loadVocabularies reads each vocabulary reference in keep.yml. A reference is
// a path relative to the workspace root. The file must validate against the
// vocabulary schema, and its field must match the key it is bound under.
func loadVocabularies(root string, refs map[string]any) (map[string]Vocabulary, error) {
	out := make(map[string]Vocabulary, len(refs))
	for field, v := range refs {
		ref, ok := v.(string)
		if !ok {
			return nil, fmt.Errorf("vocabulary %q: reference must be a string", field)
		}
		if strings.Contains(ref, "://") {
			return nil, fmt.Errorf("vocabulary %q: remote references are not allowed: %s", field, ref)
		}
		p, err := workspacePath(root, ref)
		if err != nil {
			return nil, fmt.Errorf("vocabulary %q: %w", field, err)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return nil, fmt.Errorf("vocabulary %q: %w", field, err)
		}
		var raw map[string]any
		if err := yaml.Unmarshal(data, &raw); err != nil {
			return nil, fmt.Errorf("vocabulary %q: parse %s: %w", field, ref, err)
		}
		normaliseYAML(raw)
		if violations := schema.ValidateVocabulary(raw); len(violations) > 0 {
			return nil, fmt.Errorf("vocabulary %q: invalid vocabulary file %s:\n%s", field, ref, strings.Join(violations, "\n"))
		}
		if governed, _ := raw["field"].(string); governed != field {
			return nil, fmt.Errorf("vocabulary %q: file %s governs field %q; the key must match", field, ref, governed)
		}
		if governed == "tags" {
			if problems := relatedTagProblems(raw); len(problems) > 0 {
				return nil, fmt.Errorf("vocabulary %q: invalid related tags in %s:\n%s", field, ref, strings.Join(problems, "\n"))
			}
		}
		out[field] = Vocabulary{Field: field, Terms: termsOf(raw)}
	}
	return out, nil
}

// relatedTagProblems returns one line per related.tags entry in a tags
// vocabulary that is not a term of that same file. Entries under other
// related keys are not checked.
func relatedTagProblems(raw map[string]any) []string {
	terms := termsOf(raw)
	sections, _ := raw["sections"].(map[string]any)
	var problems []string
	for _, s := range sections {
		section, _ := s.(map[string]any)
		list, _ := section["terms"].([]any)
		for _, item := range list {
			t, _ := item.(map[string]any)
			name, _ := t["term"].(string)
			related, _ := t["related"].(map[string]any)
			tags, _ := related["tags"].([]any)
			for _, tag := range tags {
				if ref, ok := tag.(string); ok && !slices.Contains(terms, ref) {
					problems = append(problems, fmt.Sprintf("term %q: related tag %q is not a term of this vocabulary", name, ref))
				}
			}
		}
	}
	slices.Sort(problems)
	return problems
}

// termsOf returns the sorted terms from every section of a vocabulary.
func termsOf(raw map[string]any) []string {
	sections, _ := raw["sections"].(map[string]any)
	var terms []string
	for _, s := range sections {
		section, _ := s.(map[string]any)
		list, _ := section["terms"].([]any)
		for _, item := range list {
			t, _ := item.(map[string]any)
			if name, ok := t["term"].(string); ok {
				terms = append(terms, name)
			}
		}
	}
	slices.Sort(terms)
	return terms
}
