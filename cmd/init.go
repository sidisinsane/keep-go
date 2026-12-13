package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/sidisinsane/keep-go/internal/schema"
)

// initIgnoreLines is the .keepignore that keep init writes: tooling that is
// not wiki content.
const initIgnoreLines = "# Tooling, not wiki content\n.agents/\n**/SKILL.md\n"

// runInit scaffolds a workspace in the current folder: a minimal keep.yml and
// a default .keepignore. It refuses to overwrite either file.
func runInit(args []string) error {
	if len(args) != 0 {
		return fmt.Errorf("usage: keep init")
	}
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	version, err := schema.ConfigSchemaVersion()
	if err != nil {
		return err
	}
	files := map[string]string{
		"keep.yml":    fmt.Sprintf("schema_version: %q\n", version),
		".keepignore": initIgnoreLines,
	}
	names := []string{"keep.yml", ".keepignore"}
	for _, name := range names {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			return fmt.Errorf("%s already exists in %s; keep init will not overwrite it", name, dir)
		}
	}
	for _, name := range names {
		f, err := os.OpenFile(filepath.Join(dir, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		if _, err := f.WriteString(files[name]); err != nil {
			f.Close()
			return fmt.Errorf("%s: %w", name, err)
		}
		if err := f.Close(); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	fmt.Printf("initialised workspace in %s (keep.yml, .keepignore)\n", dir)
	return nil
}
