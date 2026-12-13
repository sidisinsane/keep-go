package document

import (
	"fmt"
	"slices"

	"github.com/sidisinsane/keep-go/internal/config"
)

// checkTags checks a document's tags against the tags vocabulary, when one is
// bound. Each unknown tag is a warning in draft and a violation from review.
// Tags are free when no vocabulary is bound.
func checkTags(fm map[string]any, status string, cfg *config.Config) (violations, warnings []string) {
	vocab, bound := cfg.Vocabularies["tags"]
	if !bound {
		return nil, nil
	}
	tags, ok := stringList(fm["tags"])
	if !ok {
		return nil, nil // not a list of strings; the document schema reports it
	}
	for _, tag := range tags {
		if slices.Contains(vocab.Terms, tag) {
			continue
		}
		msg := fmt.Sprintf("tag %q is not a term of the tags vocabulary", tag)
		if status == "draft" {
			warnings = append(warnings, msg)
		} else {
			violations = append(violations, msg)
		}
	}
	return violations, warnings
}
