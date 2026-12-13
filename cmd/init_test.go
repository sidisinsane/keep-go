package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInitWritesKeepYmlAndKeepignore(t *testing.T) {
	dir := t.TempDir()
	out, err := runKeep(t, dir, "init").CombinedOutput()
	if err != nil {
		t.Fatalf("init failed: %v\n%s", err, out)
	}
	keepYml, err := os.ReadFile(filepath.Join(dir, "keep.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if string(keepYml) != "schema_version: \"0.2.0\"\n" {
		t.Errorf("keep.yml = %q, want only schema_version", keepYml)
	}
	ignore, err := os.ReadFile(filepath.Join(dir, ".keepignore"))
	if err != nil {
		t.Fatal(err)
	}
	want := "# Tooling, not wiki content\n.agents/\n**/SKILL.md\n"
	if string(ignore) != want {
		t.Errorf(".keepignore = %q, want %q", ignore, want)
	}
}

func TestInitCreatesNothingElse(t *testing.T) {
	dir := t.TempDir()
	if out, err := runKeep(t, dir, "init").CombinedOutput(); err != nil {
		t.Fatalf("init failed: %v\n%s", err, out)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	if strings.Join(names, ",") != ".keepignore,keep.yml" && strings.Join(names, ",") != "keep.yml,.keepignore" {
		t.Errorf("init created %v, want only keep.yml and .keepignore", names)
	}
}

func TestInitRefusesExistingKeepYml(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "keep.yml"), "mine\n")
	out, err := runKeep(t, dir, "init").CombinedOutput()
	if err == nil {
		t.Fatalf("init over an existing keep.yml must fail\n%s", out)
	}
	if !strings.Contains(string(out), "keep.yml") {
		t.Errorf("error should name keep.yml: %s", out)
	}
	if _, statErr := os.Stat(filepath.Join(dir, ".keepignore")); statErr == nil {
		t.Error("a refused init must write nothing, but .keepignore was created")
	}
	data, _ := os.ReadFile(filepath.Join(dir, "keep.yml"))
	if string(data) != "mine\n" {
		t.Error("the existing keep.yml was changed")
	}
}

func TestInitRefusesExistingKeepignore(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, ".keepignore"), "drafts/\n")
	out, err := runKeep(t, dir, "init").CombinedOutput()
	if err == nil {
		t.Fatalf("init over an existing .keepignore must fail\n%s", out)
	}
	if !strings.Contains(string(out), ".keepignore") {
		t.Errorf("error should name .keepignore: %s", out)
	}
	if _, statErr := os.Stat(filepath.Join(dir, "keep.yml")); statErr == nil {
		t.Error("a refused init must write nothing, but keep.yml was created")
	}
}
