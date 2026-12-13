package ignore

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type matchCase struct {
	name    string
	pattern string
	path    string
	isDir   bool
	want    bool
}

// matchCases pairs gitignore patterns with paths. Each case is checked by
// this package and by git check-ignore.
var matchCases = []matchCase{
	{"glob matches at any depth", "*.tmp", "a.tmp", false, true},
	{"glob matches nested file", "*.tmp", "dir/a.tmp", false, true},
	{"dir pattern matches dir", "drafts/", "drafts", true, true},
	{"dir pattern matches files inside", "drafts/", "drafts/x.md", false, true},
	{"dir pattern matches nested dir", "drafts/", "notes/drafts", true, true},
	{"dir pattern ignores a file of that name", "drafts/", "drafts", false, false},
	{"dir pattern leaves similar file", "drafts/", "drafts.md", false, false},
	{"leading slash anchors to root", "/a.md", "a.md", false, true},
	{"anchored pattern misses nested", "/a.md", "x/a.md", false, false},
	{"inner slash anchors", "doc/*.md", "doc/a.md", false, true},
	{"anchored star does not cross dirs", "doc/*.md", "doc/sub/a.md", false, false},
	{"anchored star misses other root", "doc/*.md", "x/doc/a.md", false, false},
	{"leading double star matches root", "**/SKILL.md", "SKILL.md", false, true},
	{"leading double star matches nested", "**/SKILL.md", "a/b/SKILL.md", false, true},
	{"trailing double star matches inside", "docs/**", "docs/a.md", false, true},
	{"trailing double star matches deep", "docs/**", "docs/x/y.md", false, true},
	{"trailing double star misses dir itself", "docs/**", "docs", true, false},
	{"negation re-includes file", "*.md\n!keep.md", "keep.md", false, false},
	{"negation leaves other files ignored", "*.md\n!keep.md", "other.md", false, true},
	{"file under ignored dir stays ignored", "drafts/\n!drafts/keep.md", "drafts/keep.md", false, true},
	{"whitelist recipe scans drafts", "*\n!*/\n!drafts/**", "drafts/a.md", false, false},
	{"whitelist recipe ignores other dirs", "*\n!*/\n!drafts/**", "other/a.md", false, true},
	{"whitelist recipe keeps dir open", "*\n!*/\n!drafts/**", "drafts", true, false},
	{"comment is not a rule", "# drafts\n", "drafts", true, false},
}

func TestMatchTable(t *testing.T) {
	for _, c := range matchCases {
		t.Run(c.name, func(t *testing.T) {
			m, warnings := Parse(c.pattern)
			if len(warnings) != 0 {
				t.Fatalf("unexpected warnings: %v", warnings)
			}
			if got := m.Ignored(c.path, c.isDir); got != c.want {
				t.Errorf("Ignored(%q, dir=%v) = %v, want %v", c.path, c.isDir, got, c.want)
			}
		})
	}
}

// TestAgainstGit runs each case through git check-ignore, so the matcher
// is checked against git's own answer.
func TestAgainstGit(t *testing.T) {
	gitPath, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git not installed")
	}
	for _, c := range matchCases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			run := func(args ...string) error {
				cmd := exec.Command(gitPath, args...)
				cmd.Dir = dir
				return cmd.Run()
			}
			if err := run("init", "-q"); err != nil {
				t.Fatalf("git init: %v", err)
			}
			if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(c.pattern+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			target := filepath.Join(dir, filepath.FromSlash(c.path))
			if c.isDir {
				if err := os.MkdirAll(target, 0o755); err != nil {
					t.Fatal(err)
				}
			} else {
				if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(target, []byte("x"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			gitIgnored := run("check-ignore", "-q", "--no-index", "--", c.path) == nil
			if gitIgnored != c.want {
				t.Errorf("git check-ignore(%q) = %v, but the case expects %v; the case is wrong", c.path, gitIgnored, c.want)
			}
		})
	}
}

func TestKeepDirIsExcludedAndNotReincluded(t *testing.T) {
	m, _ := Parse("!.keep/\n")
	if !m.Ignored(".keep", true) {
		t.Error(".keep dir must be excluded")
	}
	if !m.Ignored(".keep/graph.json", false) {
		t.Error(".keep/graph.json must be excluded even when negated")
	}
}

func TestKeepSubstringNamesAreNotExcluded(t *testing.T) {
	m, _ := Parse("")
	if m.Ignored("notes/a.keepers.md", false) {
		t.Error("a file whose name contains .keep must not be excluded")
	}
}

func TestUnsupportedSyntaxWarnsAndIsSkipped(t *testing.T) {
	m, warnings := Parse("[ab].md\nkeep.md\n")
	if len(warnings) != 1 || !strings.Contains(warnings[0], "line 1") {
		t.Fatalf("warnings = %v, want one warning naming line 1", warnings)
	}
	if m.Ignored("a.md", false) {
		t.Error("the unsupported line must be skipped, not applied")
	}
	if !m.Ignored("keep.md", false) {
		t.Error("supported lines after the bad one must still apply")
	}
}

func TestExplainReportsDecidingLine(t *testing.T) {
	m, _ := Parse("# comment\n*.md\n!keep.md\n")
	d := m.Explain("keep.md", false)
	if d.Ignored || d.Line != 3 || d.Text != "!keep.md" {
		t.Errorf("Explain(keep.md) = %+v, want re-included by line 3 (!keep.md)", d)
	}
	d = m.Explain("a.md", false)
	if !d.Ignored || d.Line != 2 {
		t.Errorf("Explain(a.md) = %+v, want ignored by line 2", d)
	}
	d = m.Explain("x.txt", false)
	if d.Ignored || d.Line != 0 {
		t.Errorf("Explain(x.txt) = %+v, want no rule matched", d)
	}
}

func TestExplainNamesTheAncestorThatDecided(t *testing.T) {
	m, _ := Parse("drafts/\n!drafts/keep.md\n")
	d := m.Explain("drafts/keep.md", false)
	if !d.Ignored || d.Path != "drafts" || d.Line != 1 {
		t.Errorf("Explain(drafts/keep.md) = %+v, want ignored through drafts (line 1)", d)
	}
}
