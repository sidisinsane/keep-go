// Package ignore matches workspace paths against a .keepignore file. It supports
// a subset of gitignore syntax: comments, globs (* and ? within a segment, ** as
// a whole segment), a leading or inner slash to anchor, a trailing slash for
// directories, and ! to re-include. Other syntax is skipped with a warning.
package ignore

import (
	"fmt"
	"path"
	"strings"
)

// rule is one supported line from a .keepignore file.
type rule struct {
	segments []string
	negate   bool
	dirOnly  bool
}

// Matcher holds the rules from a .keepignore file.
type Matcher struct {
	rules []rule
}

// Parse reads .keepignore content. Lines outside the supported subset are
// skipped, and each gets a warning that names its line number.
func Parse(content string) (*Matcher, []string) {
	m := &Matcher{}
	var warnings []string
	for i, line := range strings.Split(content, "\n") {
		line = strings.TrimRight(line, " \t\r")
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		r, ok := parseLine(line)
		if !ok {
			warnings = append(warnings, fmt.Sprintf("line %d: unsupported syntax, skipped: %s", i+1, line))
			continue
		}
		m.rules = append(m.rules, r)
	}
	return m, warnings
}

func parseLine(line string) (rule, bool) {
	var r rule
	if strings.HasPrefix(line, "!") {
		r.negate = true
		line = line[1:]
	}
	if strings.HasSuffix(line, "/") {
		r.dirOnly = true
		line = strings.TrimSuffix(line, "/")
	}
	if strings.ContainsAny(line, "[\\") {
		return rule{}, false
	}
	anchored := strings.Contains(line, "/")
	line = strings.TrimPrefix(line, "/")
	if line == "" {
		return rule{}, false
	}
	segs := strings.Split(line, "/")
	for _, s := range segs {
		if s == "" || (strings.Contains(s, "**") && s != "**") {
			return rule{}, false
		}
	}
	if !anchored {
		segs = append([]string{"**"}, segs...)
	}
	r.segments = segs
	return r, true
}

// Ignored reports whether rel, a slash-separated path relative to the
// workspace root, is excluded. A path inside an excluded directory is excluded
// too, as in git. Paths under .keep/ are always excluded.
func (m *Matcher) Ignored(rel string, isDir bool) bool {
	segs := strings.Split(rel, "/")
	if segs[0] == ".keep" {
		return true
	}
	for i := 1; i < len(segs); i++ {
		if m.decide(segs[:i], true) {
			return true
		}
	}
	return m.decide(segs, isDir)
}

// decide reports whether the last matching rule excludes the path.
func (m *Matcher) decide(segs []string, isDir bool) bool {
	ignored := false
	for _, r := range m.rules {
		if r.dirOnly && !isDir {
			continue
		}
		if matchSegments(r.segments, segs) {
			ignored = !r.negate
		}
	}
	return ignored
}

// matchSegments reports whether the pattern segments match the path segments.
// A trailing ** must match at least one segment.
func matchSegments(pat, segs []string) bool {
	if len(pat) == 0 {
		return len(segs) == 0
	}
	if pat[0] == "**" {
		rest := pat[1:]
		if len(rest) == 0 {
			return len(segs) > 0
		}
		for i := 0; i <= len(segs); i++ {
			if matchSegments(rest, segs[i:]) {
				return true
			}
		}
		return false
	}
	if len(segs) == 0 {
		return false
	}
	ok, err := path.Match(pat[0], segs[0])
	return err == nil && ok && matchSegments(pat[1:], segs[1:])
}
