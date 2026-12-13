// Package schema provides JSON Schema validation and runtime schema generation
// for Keep documents and workspace configuration.
package schema

import _ "embed"

// ConfigSchema holds the embedded JSON Schema for workspace configuration.
//
//go:embed keep-config.schema.json
var ConfigSchema []byte

// DocumentSchema holds the embedded JSON Schema for Keep documents.
//
//go:embed keep-document.schema.json
var DocumentSchema []byte

// PersonSchema holds the embedded JSON Schema for person (genealogy) extensions.
//
//go:embed keep-document-person.schema.json
var PersonSchema []byte

// ExperimentSchema holds the embedded JSON Schema for experiment extensions.
//
//go:embed keep-document-experiment.schema.json
var ExperimentSchema []byte

// VocabularySchema holds the embedded JSON Schema for controlled vocabulary files.
//
//go:embed keep-vocabulary.schema.json
var VocabularySchema []byte

// CitationSchema holds the embedded JSON Schema for citations, which vocabulary
// files reference.
//
//go:embed keep-citation.schema.json
var CitationSchema []byte

// ByName returns the embedded schema with the given name, and false if there is none.
// The names are config, document, person and experiment.
func ByName(name string) ([]byte, bool) {
	switch name {
	case "config":
		return ConfigSchema, true
	case "document":
		return DocumentSchema, true
	case "person":
		return PersonSchema, true
	case "experiment":
		return ExperimentSchema, true
	default:
		return nil, false
	}
}

//go:generate go run generate.go
