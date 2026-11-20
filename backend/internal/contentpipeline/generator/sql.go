package generator

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// sqlString returns s as a single-quoted SQL string literal with embedded
// single quotes doubled.
func sqlString(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

// sqlStringArray returns items as a Postgres TEXT[] literal, e.g. ARRAY['a','b'].
func sqlStringArray(items []string) string {
	quoted := make([]string, len(items))
	for i, it := range items {
		quoted[i] = sqlString(it)
	}
	if len(items) == 0 {
		return "ARRAY[]::text[]" // a bare ARRAY[] has no type inside a multi-statement script
	}
	return "ARRAY[" + strings.Join(quoted, ",") + "]"
}

func sqlBool(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

func sqlInt(n int) string {
	return strconv.Itoa(n)
}

// sqlNullableString returns "NULL" for an empty string, or a quoted literal
// otherwise — for optional TEXT columns authored as an empty canonical field.
func sqlNullableString(s string) string {
	if s == "" {
		return "NULL"
	}
	return sqlString(s)
}

// sqlNullableInt renders 0 as NULL (the column's "use the default" value).
func sqlNullableInt(n int) string {
	if n == 0 {
		return "NULL"
	}
	return sqlInt(n)
}

// dollarQuote wraps content in a Postgres dollar-quoted string literal,
// avoiding single-quote escaping for long bodies (markdown, scripts, JSON).
// The tag is extended with digits until neither "$tag$" nor a "$tag" suffix
// (which would fuse with the closing delimiter) occurs in content: bundle
// content is untrusted, and a body containing the closing delimiter would
// otherwise end the literal early and run the rest as SQL. Content that never
// collides keeps the plain tag, so first-party output is unchanged.
func dollarQuote(tag, content string) string {
	t := tag
	for n := 1; strings.Contains(content+"$", "$"+t+"$"); n++ {
		t = tag + strconv.Itoa(n)
	}
	return "$" + t + "$" + content + "$" + t + "$"
}

// sqlJSONB marshals v to compact JSON and returns it as a dollar-quoted JSONB
// literal (dollarQuote(...)::jsonb).
func sqlJSONB(v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", fmt.Errorf("sqlJSONB: %w", err)
	}
	return dollarQuote("json", string(b)) + "::jsonb", nil
}
