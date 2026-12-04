package generator

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

func sqlString(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

func sqlStringArray(items []string) string {
	quoted := make([]string, len(items))
	for i, it := range items {
		quoted[i] = sqlString(it)
	}
	if len(items) == 0 {
		return "ARRAY[]::text[]"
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

func sqlNullableString(s string) string {
	if s == "" {
		return "NULL"
	}
	return sqlString(s)
}

func sqlNullableInt(n int) string {
	if n == 0 {
		return "NULL"
	}
	return sqlInt(n)
}

func dollarQuote(tag, content string) string {
	t := tag
	for n := 1; strings.Contains(content+"$", "$"+t+"$"); n++ {
		t = tag + strconv.Itoa(n)
	}
	return "$" + t + "$" + content + "$" + t + "$"
}

func sqlJSONB(v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", fmt.Errorf("sqlJSONB: %w", err)
	}
	return dollarQuote("json", string(b)) + "::jsonb", nil
}
