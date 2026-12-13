package document

import (
	"fmt"
	"slices"

	"github.com/sidisinsane/keep-go/internal/config"
)

// checkKind checks a document's kind against the kind vocabulary, when one is
// bound. An unknown term is a warning in draft and a violation from review.
// A missing or empty kind is left to the document schema, which reports it at
// every status.
func checkKind(fm map[string]any, status string, cfg *config.Config) (violations, warnings []string) {
	vocab, bound := cfg.Vocabularies["kind"]
	if !bound {
		return nil, nil
	}
	kind, ok := fm["kind"].(string)
	if !ok || kind == "" || slices.Contains(vocab.Terms, kind) {
		return nil, nil
	}
	msg := fmt.Sprintf("kind %q is not a term of the kind vocabulary", kind)
	if status == "draft" {
		return nil, []string{msg}
	}
	return []string{msg}, nil
}
