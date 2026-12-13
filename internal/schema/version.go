package schema

import (
	"encoding/json"
	"fmt"
)

// ConfigSchemaVersion returns the default schema_version declared by the
// embedded config schema.
func ConfigSchemaVersion() (string, error) {
	var doc struct {
		Properties struct {
			SchemaVersion struct {
				Default string `json:"default"`
			} `json:"schema_version"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(ConfigSchema, &doc); err != nil {
		return "", fmt.Errorf("read config schema: %w", err)
	}
	v := doc.Properties.SchemaVersion.Default
	if v == "" {
		return "", fmt.Errorf("config schema declares no schema_version default")
	}
	return v, nil
}
