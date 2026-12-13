package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIgnoreCheckReportsIgnoredPath(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "keep.yml"), "schema_version: \"0.1.0\"\n")
	mustWrite(t, filepath.Join(dir, ".keepignore"), "# drafts are private\ndrafts/\n")
	mustWrite(t, filepath.Join(dir, "drafts", "a.md"), "x")

	out, err := runKeep(t, dir, "ignore", "check", "drafts/a.md").CombinedOutput()
	if err != nil {
		t.Fatalf("ignore check failed: %v\n%s", err, out)
	}
	s := string(out)
	if !strings.Contains(s, "ignored") || !strings.Contains(s, "line 2") {
		t.Errorf("output = %q, want ignored by line 2", s)
	}
}

func TestIgnoreCheckReportsScannedPath(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "keep.yml"), "schema_version: \"0.1.0\"\n")
	mustWrite(t, filepath.Join(dir, ".keepignore"), "drafts/\n")
	mustWrite(t, filepath.Join(dir, "a.md"), "x")

	out, err := runKeep(t, dir, "ignore", "check", "a.md").CombinedOutput()
	if err != nil {
		t.Fatalf("ignore check failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "scanned") {
		t.Errorf("output = %q, want scanned", out)
	}
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
