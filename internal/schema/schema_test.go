package schema

import (
	"bytes"
	"testing"
)

func TestByNameReturnsEmbeddedSchema(t *testing.T) {
	cases := map[string][]byte{
		"config":     ConfigSchema,
		"document":   DocumentSchema,
		"person":     PersonSchema,
		"experiment": ExperimentSchema,
	}
	for name, want := range cases {
		got, ok := ByName(name)
		if !ok {
			t.Errorf("ByName(%q): not found", name)
			continue
		}
		if !bytes.Equal(got, want) {
			t.Errorf("ByName(%q) returned a different schema than the embedded one", name)
		}
	}
}

func TestByNameUnknownNotFound(t *testing.T) {
	if _, ok := ByName("banana"); ok {
		t.Error("ByName(banana): found a schema, want none")
	}
}

func TestConfigSchemaVersionDefault(t *testing.T) {
	v, err := ConfigSchemaVersion()
	if err != nil {
		t.Fatalf("ConfigSchemaVersion: %v", err)
	}
	if v != "0.1.0" {
		t.Errorf("ConfigSchemaVersion = %q, want 0.1.0", v)
	}
}
