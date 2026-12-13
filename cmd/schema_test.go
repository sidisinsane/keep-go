package cmd

import (
	"bytes"
	"errors"
	"os/exec"
	"strings"
	"testing"

	"github.com/sidisinsane/keep-go/internal/schema"
)

func TestSchemaCommandPrintsEachSchemaWithoutWorkspace(t *testing.T) {
	want := map[string][]byte{
		"config":     schema.ConfigSchema,
		"document":   schema.DocumentSchema,
		"person":     schema.PersonSchema,
		"experiment": schema.ExperimentSchema,
	}
	for name, embedded := range want {
		cmd := runKeep(t, t.TempDir(), "schema", name)
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("schema %s failed: %v", name, err)
		}
		if !bytes.Equal(bytes.TrimSpace(out), bytes.TrimSpace(embedded)) {
			t.Errorf("schema %s did not print the embedded schema", name)
		}
	}
}

func TestSchemaCommandUnknownNameExitsNonzero(t *testing.T) {
	cmd := runKeep(t, t.TempDir(), "schema", "banana")
	out, err := cmd.CombinedOutput()
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("expected a non-zero exit for an unknown schema name, got err=%v", err)
	}
	if !strings.Contains(string(out), "unknown schema") {
		t.Errorf("output missing 'unknown schema': %s", out)
	}
}
