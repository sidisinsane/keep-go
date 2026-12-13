package schema

import "testing"

func TestValidateFieldsRejectsOutOfEnumValue(t *testing.T) {
	ext := Extension{Fields: map[string]ExtensionField{
		"outcome": {Type: "string", Enum: []string{"succeeded", "failed"}},
	}}
	v := ValidateFields(map[string]any{"outcome": "maybe"}, []Extension{ext})
	if len(v) == 0 {
		t.Fatal("ValidateFields: want a violation for an out-of-enum value, got none")
	}
}

func TestValidateFieldsRejectsBadDate(t *testing.T) {
	ext := Extension{Fields: map[string]ExtensionField{
		"birth_date": {Type: "isodate"},
	}}
	v := ValidateFields(map[string]any{"birth_date": "1st May"}, []Extension{ext})
	if len(v) == 0 {
		t.Fatal("ValidateFields: want a violation for a non-ISO date, got none")
	}
}

func TestValidateFieldsLeavesRequiredToCaller(t *testing.T) {
	ext := Extension{
		AdditionalRequired: []string{"outcome"},
		Fields:             map[string]ExtensionField{"outcome": {Type: "string"}},
	}
	if v := ValidateFields(map[string]any{}, []Extension{ext}); len(v) != 0 {
		t.Errorf("ValidateFields reported missing required fields %v; the status rule should decide those", v)
	}
}
