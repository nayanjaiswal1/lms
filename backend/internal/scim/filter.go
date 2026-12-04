package scim

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"
)

var filterEq = regexp.MustCompile(`(?i)^\s*([A-Za-z][A-Za-z0-9.:_-]*)\s+eq\s+"((?:[^"\\]|\\.)*)"\s*$`)

type filter struct {
	attr  string
	value string
}

func parseFilter(raw string, allowed ...string) (*filter, *Error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	m := filterEq.FindStringSubmatch(raw)
	if m == nil {
		return nil, errInvalid("invalidFilter", `Only filters of the form attribute eq "value" are supported.`)
	}
	attr := strings.ToLower(m[1])
	ok := false
	for _, a := range allowed {
		if attr == strings.ToLower(a) {
			ok = true
		}
	}
	if !ok {
		return nil, errInvalid("invalidFilter", fmt.Sprintf("Cannot filter on %q.", m[1]))
	}
	val := strings.NewReplacer(`\"`, `"`, `\\`, `\`).Replace(m[2])
	if attr == "id" {
		if _, err := uuid.Parse(val); err != nil {
			val = uuid.Nil.String()
		}
	}
	return &filter{attr: attr, value: val}, nil
}
