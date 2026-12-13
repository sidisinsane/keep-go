package document

import (
	"fmt"
	"maps"
	"slices"

	"github.com/sidisinsane/keep-go/internal/config"
	"github.com/sidisinsane/keep-go/internal/schema"
)

// checkExtensions applies a document's extensions field to the workspace's
// extension definitions. It returns violations, which fail lint, and warnings,
// which do not.
func checkExtensions(fm map[string]any, kind, status string, cfg *config.Config) (violations, warnings []string) {
	names, ok := stringList(fm["extensions"])
	if !ok {
		return []string{"extensions: must be a list of extension names"}, nil
	}

	seen := map[string]bool{}
	listed := map[string]config.Extension{}
	var order []string
	for _, name := range names {
		if seen[name] {
			warnings = append(warnings, fmt.Sprintf("extensions: duplicate entry %q", name))
			continue
		}
		seen[name] = true

		ext, ok := cfg.Extensions[name]
		if !ok {
			violations = append(violations, fmt.Sprintf("extensions: unknown extension %q", name))
			continue
		}
		if problem := definitionProblem(ext); problem != "" {
			violations = append(violations, fmt.Sprintf("extension %q: %s", name, problem))
			continue
		}
		if ext.AppliesWhen["kind"] != kind {
			warnings = append(warnings, fmt.Sprintf("extension %q applies to kind %q, but this document is kind %q", name, ext.AppliesWhen["kind"], kind))
		}
		listed[name] = ext
		order = append(order, name)
	}

	// Two listed extensions may not define one field differently.
	type owner struct {
		name  string
		field config.ExtensionField
	}
	defined := map[string]owner{}
	for _, name := range order {
		for fieldName, field := range listed[name].Fields {
			prev, ok := defined[fieldName]
			if !ok {
				defined[fieldName] = owner{name: name, field: field}
				continue
			}
			if prev.field.Type != field.Type || !slices.Equal(prev.field.Enum, field.Enum) {
				violations = append(violations, fmt.Sprintf("extensions %q and %q define field %q differently", prev.name, name, fieldName))
			}
		}
	}

	// Missing required fields follow the status rule: a warning in draft, an error from review.
	for _, name := range order {
		for _, req := range listed[name].AdditionalRequired {
			if v, ok := fm[req]; ok && v != nil {
				continue
			}
			msg := fmt.Sprintf("extension %q: missing required field %q", name, req)
			if status == "draft" {
				warnings = append(warnings, msg)
			} else {
				violations = append(violations, msg)
			}
		}
	}

	// Fields that belong to an extension the document doesn't list, and
	// built-or-user extensions that match the kind but aren't listed.
	for _, name := range slices.Sorted(maps.Keys(cfg.Extensions)) {
		if seen[name] {
			continue
		}
		ext := cfg.Extensions[name]
		if ext.AppliesWhen["kind"] == kind {
			warnings = append(warnings, fmt.Sprintf("kind %q has extension %q available; list it in extensions to check its fields", kind, name))
		}
		for fieldName := range ext.Fields {
			if _, ok := fm[fieldName]; ok {
				warnings = append(warnings, fmt.Sprintf("field %q belongs to extension %q, which this document does not list", fieldName, name))
			}
		}
	}

	// Field types and enums for the listed extensions.
	if len(order) > 0 {
		exts := make([]schema.Extension, 0, len(order))
		for _, name := range order {
			exts = append(exts, toSchemaExtension(listed[name]))
		}
		violations = append(violations, schema.ValidateFields(fm, exts)...)
	}

	return violations, warnings
}

// definitionProblem reports why an extension definition can't be used, or
// returns an empty string when it is usable.
func definitionProblem(ext config.Extension) string {
	if ext.AppliesWhen["kind"] == "" {
		return "applies_when must name a kind"
	}
	for fieldName, field := range ext.Fields {
		if field.Type != "string" && field.Type != "isodate" {
			return fmt.Sprintf("field %q has unsupported type %q", fieldName, field.Type)
		}
	}
	return ""
}

// stringList returns v as a list of strings. A missing value is an empty list.
func stringList(v any) ([]string, bool) {
	if v == nil {
		return nil, true
	}
	items, ok := v.([]any)
	if !ok {
		return nil, false
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		s, ok := item.(string)
		if !ok {
			return nil, false
		}
		out = append(out, s)
	}
	return out, true
}

func toSchemaExtension(ext config.Extension) schema.Extension {
	fields := make(map[string]schema.ExtensionField, len(ext.Fields))
	for fn, f := range ext.Fields {
		fields[fn] = schema.ExtensionField{Type: f.Type, Enum: f.Enum}
	}
	return schema.Extension{Fields: fields}
}

// KeptFields returns the sorted names of the fields that the document's listed
// extensions flag with x-keep. Extensions the document does not list, and names
// that are not in cfg, contribute nothing. A nil cfg has no flagged fields.
func KeptFields(d *Document, cfg *config.Config) []string {
	if cfg == nil {
		return nil
	}
	var names []string
	seen := map[string]bool{}
	for _, extName := range d.Extensions {
		ext, ok := cfg.Extensions[extName]
		if !ok {
			continue
		}
		for field, def := range ext.Fields {
			if def.Keep && !seen[field] {
				seen[field] = true
				names = append(names, field)
			}
		}
	}
	slices.Sort(names)
	return names
}
