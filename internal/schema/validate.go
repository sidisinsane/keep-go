package schema

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// ExtensionField describes a single field in a user-defined extension.
type ExtensionField struct {
	Type string
	Enum []string
}

// Extension describes a user-defined extension declaration.
type Extension struct {
	AppliesWhen        map[string]string
	AdditionalRequired []string
	Fields             map[string]ExtensionField
}

var (
	compiledSchemas     map[string]*jsonschema.Schema
	compiledSchemasOnce sync.Once
)

func initCompiledSchemas() {
	compiledSchemasOnce.Do(func() {
		compiler := jsonschema.NewCompiler()

		schemas := map[string][]byte{
			"config":   ConfigSchema,
			"document": DocumentSchema,
		}

		compiledSchemas = make(map[string]*jsonschema.Schema, len(schemas))
		for name, data := range schemas {
			uri := "resource://" + name + ".json"
			s, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
			if err != nil {
				panic(fmt.Sprintf("unmarshal %s schema: %v", name, err))
			}
			if err := compiler.AddResource(uri, s); err != nil {
				panic(fmt.Sprintf("add %s schema: %v", name, err))
			}
			compiled, err := compiler.Compile(uri)
			if err != nil {
				panic(fmt.Sprintf("compile %s schema: %v", name, err))
			}
			compiledSchemas[name] = compiled
		}
	})
}

// ValidateDocument validates a document frontmatter map against the core
// document schema and returns all violation messages.
func ValidateDocument(fm map[string]any) []string {
	initCompiledSchemas()
	return validateAgainst(fm, compiledSchemas["document"])
}

// ValidateConfig validates a config map against the config schema and
// returns all violation messages.
func ValidateConfig(fm map[string]any) []string {
	initCompiledSchemas()
	return validateAgainst(fm, compiledSchemas["config"])
}

// ValidateFields checks the values of each listed extension's fields against
// the field's declared type and enum. It does not report missing required
// fields; the caller applies the status rule to those.
func ValidateFields(fm map[string]any, listed []Extension) []string {
	var out []string
	for i, ext := range listed {
		s, err := compileFieldSchema(i, ext)
		if err != nil {
			out = append(out, err.Error())
			continue
		}
		out = append(out, validateAgainst(fm, s)...)
	}
	return out
}

func compileFieldSchema(index int, ext Extension) (*jsonschema.Schema, error) {
	s, err := jsonschema.UnmarshalJSON(bytes.NewReader(fieldSchemaBytes(ext)))
	if err != nil {
		return nil, fmt.Errorf("field schema unmarshal: %w", err)
	}
	compiler := jsonschema.NewCompiler()
	uri := fmt.Sprintf("resource://extension-fields-%d.json", index)
	if err := compiler.AddResource(uri, s); err != nil {
		return nil, fmt.Errorf("field schema add: %w", err)
	}
	compiled, err := compiler.Compile(uri)
	if err != nil {
		return nil, fmt.Errorf("field schema compile: %w", err)
	}
	return compiled, nil
}

func validateAgainst(fm map[string]any, schema *jsonschema.Schema) []string {
	if schema == nil {
		return nil
	}
	b, err := json.Marshal(fm)
	if err != nil {
		return []string{fmt.Sprintf("marshal: %v", err)}
	}
	inst, err := jsonschema.UnmarshalJSON(bytes.NewReader(b))
	if err != nil {
		return []string{fmt.Sprintf("unmarshal: %v", err)}
	}

	verr, ok := schema.Validate(inst).(*jsonschema.ValidationError)
	if !ok || verr == nil {
		return nil
	}
	return collectMessages(verr)
}

func collectMessages(err *jsonschema.ValidationError) []string {
	var msgs []string
	if len(err.Causes) == 0 {
		msgs = append(msgs, err.Error())
		return msgs
	}
	for _, c := range err.Causes {
		msgs = append(msgs, collectMessages(c)...)
	}
	return msgs
}

// fieldSchemaBytes returns a JSON Schema that checks only the types and enums
// of an extension's fields. Required fields are deliberately left out.
func fieldSchemaBytes(ext Extension) []byte {
	schema := map[string]any{
		"$schema":    "https://json-schema.org/draft/2020-12/schema",
		"type":       "object",
		"properties": map[string]any{},
	}
	props := schema["properties"].(map[string]any)
	for fieldName, field := range ext.Fields {
		prop := map[string]any{"type": "string"}
		if field.Type == "isodate" {
			prop["pattern"] = "^[0-9]{4}-[0-9]{2}-[0-9]{2}$"
		}
		if len(field.Enum) > 0 {
			prop["enum"] = field.Enum
		}
		props[fieldName] = prop
	}
	b, _ := json.Marshal(schema)
	return b
}
