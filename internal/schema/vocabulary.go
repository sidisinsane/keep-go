package schema

import (
	"bytes"
	"fmt"
	"sync"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// The IDs of the embedded vocabulary and citation schemas. A vocabulary's
// $ref to the citation resolves against its own $id, so both are registered
// under these URLs.
const (
	vocabularySchemaID = "https://raw.githubusercontent.com/sidisinsane/keep-go/main/schema/keep-vocabulary.schema.json"
	citationSchemaID   = "https://raw.githubusercontent.com/sidisinsane/keep-go/main/schema/keep-citation.schema.json"
)

var (
	vocabularyCompiled *jsonschema.Schema
	vocabularyOnce     sync.Once
)

// initVocabularySchema compiles the vocabulary schema once. A failure here is a
// build defect, so it panics, as the other embedded schemas do.
func initVocabularySchema() {
	vocabularyOnce.Do(func() {
		compiler := jsonschema.NewCompiler()
		citation, err := jsonschema.UnmarshalJSON(bytes.NewReader(CitationSchema))
		if err != nil {
			panic(fmt.Sprintf("unmarshal citation schema: %v", err))
		}
		if err := compiler.AddResource(citationSchemaID, citation); err != nil {
			panic(fmt.Sprintf("add citation schema: %v", err))
		}
		vocabulary, err := jsonschema.UnmarshalJSON(bytes.NewReader(VocabularySchema))
		if err != nil {
			panic(fmt.Sprintf("unmarshal vocabulary schema: %v", err))
		}
		if err := compiler.AddResource(vocabularySchemaID, vocabulary); err != nil {
			panic(fmt.Sprintf("add vocabulary schema: %v", err))
		}
		compiled, err := compiler.Compile(vocabularySchemaID)
		if err != nil {
			panic(fmt.Sprintf("compile vocabulary schema: %v", err))
		}
		vocabularyCompiled = compiled
	})
}

// ValidateVocabulary validates a parsed vocabulary file against the vocabulary
// schema and returns all violation messages.
func ValidateVocabulary(raw map[string]any) []string {
	initVocabularySchema()
	return validateAgainst(raw, vocabularyCompiled)
}
