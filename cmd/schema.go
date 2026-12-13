package cmd

import (
	"fmt"
	"strings"

	"github.com/sidisinsane/keep-go/internal/schema"
)

// schemaNames lists the schemas that keep schema can print.
var schemaNames = []string{"config", "document", "person", "experiment"}

// runSchema prints one embedded schema. It needs no workspace.
func runSchema(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: keep schema <%s>", strings.Join(schemaNames, "|"))
	}
	data, ok := schema.ByName(args[0])
	if !ok {
		return fmt.Errorf("unknown schema %q (want one of %s)", args[0], strings.Join(schemaNames, ", "))
	}
	out := string(data)
	if !strings.HasSuffix(out, "\n") {
		out += "\n"
	}
	fmt.Print(out)
	return nil
}
