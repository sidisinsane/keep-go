package cmd

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCommandFromSubfolderFindsNearestWorkspace(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "keep.yml"), "schema_version: \"0.1.0\"\n")
	sub := filepath.Join(root, "notes", "deep")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}

	out, err := runKeep(t, sub, "graph").CombinedOutput()
	if err != nil {
		t.Fatalf("graph from a subfolder failed: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(root, ".keep", "graph.json")); err != nil {
		t.Errorf("graph.json should be written at the workspace root: %v", err)
	}
}

func TestNearestKeepYmlWins(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "keep.yml"), "schema_version: \"0.1.0\"\n")
	inner := filepath.Join(root, "project")
	mustWrite(t, filepath.Join(inner, "keep.yml"), "schema_version: \"0.1.0\"\n")
	sub := filepath.Join(inner, "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}

	out, err := runKeep(t, sub, "graph").CombinedOutput()
	if err != nil {
		t.Fatalf("graph failed: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(inner, ".keep", "graph.json")); err != nil {
		t.Errorf("the nearest keep.yml (project/) should own the output: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, ".keep", "graph.json")); err == nil {
		t.Error("the outer workspace must not be used when a nearer keep.yml exists")
	}
}
