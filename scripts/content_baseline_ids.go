// Command content_baseline_ids extracts every row that `coursegen generate`
// seeds (id + content hash) from the rendered SQL fixtures, for the content
// pipeline parity oracle (content/baseline-ids.json). Run via
// scripts/content-baseline-ids.sh; stdlib only.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// generatedTables are the tables whose rows carry a canonical.ID primary key
// as their first column. Any other INSERT (fixture noise, seed rows) is ignored.
var generatedTables = map[string]bool{
	"courses":                true,
	"course_sections":        true,
	"course_modules":         true,
	"lab_definitions":        true,
	"lab_recipes":            true,
	"lab_tasks":              true,
	"lab_task_versions":      true,
	"lab_task_version_items": true,
	"assessments":            true,
	"assessment_questions":   true,
	"questions":              true,
	"question_versions":      true,
	"enrollments":            true,
}

var (
	insertRe    = regexp.MustCompile(`^INSERT INTO ([a-z_]+) \(([^)]*)\)\s*VALUES`)
	uuidRe      = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	dollarTagRe = regexp.MustCompile(`^\$[A-Za-z_]*\$`)
)

type row struct {
	Course string `json:"course"`
	Entity string `json:"entity"`
	ID     string `json:"id"`
	SHA256 string `json:"sha256"`
}

// skipToken returns the index just past the string literal, dollar-quoted
// body, quoted identifier or line comment starting at i, or -1 when src[i]
// starts none of them. Unterminated tokens run to end of input; the tuple
// parser then reports them.
func skipToken(src string, i int) int {
	switch c := src[i]; {
	case c == '\'':
		for j := i + 1; j < len(src); j++ {
			if src[j] == '\'' {
				if j+1 < len(src) && src[j+1] == '\'' {
					j++
					continue
				}
				return j + 1
			}
		}
		return len(src)
	case c == '"':
		if k := strings.IndexByte(src[i+1:], '"'); k >= 0 {
			return i + 1 + k + 1
		}
		return len(src)
	case c == '-' && i+1 < len(src) && src[i+1] == '-':
		if k := strings.IndexByte(src[i:], '\n'); k >= 0 {
			return i + k
		}
		return len(src)
	case c == '$':
		tag := dollarTagRe.FindString(src[i:])
		if tag == "" {
			return -1
		}
		body := i + len(tag)
		if k := strings.Index(src[body:], tag); k >= 0 {
			return body + k + len(tag)
		}
		return len(src)
	}
	return -1
}

// skipSpace advances past whitespace and line comments.
func skipSpace(src string, i int) int {
	for i < len(src) {
		if src[i] == ' ' || src[i] == '\t' || src[i] == '\n' || src[i] == '\r' {
			i++
			continue
		}
		if j := skipToken(src, i); j >= 0 && src[i] == '-' {
			i = j
			continue
		}
		break
	}
	return i
}

// splitStatements splits src on top-level semicolons (outside literals and
// parentheses), returning each statement's text.
func splitStatements(src string) []string {
	var stmts []string
	depth, start := 0, 0
	for i := 0; i < len(src); {
		if j := skipToken(src, i); j >= 0 {
			i = j
			continue
		}
		switch src[i] {
		case '(':
			depth++
		case ')':
			depth--
		case ';':
			if depth == 0 {
				stmts = append(stmts, src[start:i])
				start = i + 1
			}
		}
		i++
	}
	return stmts
}

// matchParen returns the index of the ')' closing the '(' at i.
func matchParen(s string, i int) (int, error) {
	depth := 0
	for j := i; j < len(s); {
		if k := skipToken(s, j); k >= 0 {
			j = k
			continue
		}
		switch s[j] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return j, nil
			}
		}
		j++
	}
	return 0, fmt.Errorf("unclosed '(' at offset %d", i)
}

// quotedLiteral decodes the '...' literal starting at i and returns its value.
func quotedLiteral(s string, i int) (string, error) {
	if i >= len(s) || s[i] != '\'' {
		return "", fmt.Errorf("expected quoted literal at offset %d", i)
	}
	end := skipToken(s, i)
	if end > len(s) || end-i < 2 || s[end-1] != '\'' {
		return "", fmt.Errorf("unterminated literal at offset %d", i)
	}
	return strings.ReplaceAll(s[i+1:end-1], "''", "'"), nil
}

// extractRows returns one row per VALUES tuple of every generated-table INSERT
// in one fixture file.
func extractRows(course, src string) ([]row, error) {
	var rows []row
	for _, raw := range splitStatements(src) {
		stmt := strings.TrimSpace(raw)
		// Leading comment lines belong to the statement that follows them.
		for strings.HasPrefix(stmt, "--") {
			if k := strings.IndexByte(stmt, '\n'); k >= 0 {
				stmt = strings.TrimSpace(stmt[k+1:])
			} else {
				stmt = ""
			}
		}
		m := insertRe.FindStringSubmatchIndex(stmt)
		if m == nil {
			continue
		}
		table := stmt[m[2]:m[3]]
		if !generatedTables[table] {
			continue
		}
		firstCol := strings.TrimSpace(strings.SplitN(stmt[m[4]:m[5]], ",", 2)[0])
		if firstCol != "id" {
			return nil, fmt.Errorf("%s: %s first column is %q, want \"id\"", course, table, firstCol)
		}
		pos := skipSpace(stmt, m[1])
		for pos < len(stmt) && stmt[pos] == '(' {
			end, err := matchParen(stmt, pos)
			if err != nil {
				return nil, fmt.Errorf("%s: %s: %w", course, table, err)
			}
			tuple := stmt[pos : end+1]
			id, err := quotedLiteral(tuple, skipSpace(tuple, 1))
			if err != nil {
				return nil, fmt.Errorf("%s: %s: %w", course, table, err)
			}
			if !uuidRe.MatchString(id) {
				return nil, fmt.Errorf("%s: %s: id %q is not a canonical uuid", course, table, id)
			}
			sum := sha256.Sum256([]byte(tuple))
			rows = append(rows, row{Course: course, Entity: table, ID: id, SHA256: hex.EncodeToString(sum[:])})
			pos = skipSpace(stmt, end+1)
			if pos < len(stmt) && stmt[pos] == ',' {
				pos = skipSpace(stmt, pos+1)
				continue
			}
			break
		}
	}
	return rows, nil
}

func main() {
	in := flag.String("in", "", "directory of coursegen-generated *.sql fixtures")
	out := flag.String("out", "", "path to write baseline-ids.json")
	flag.Parse()
	if *in == "" || *out == "" {
		fmt.Fprintln(os.Stderr, "usage: content_baseline_ids -in DIR -out FILE")
		os.Exit(2)
	}

	files, err := filepath.Glob(filepath.Join(*in, "*.sql"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "content_baseline_ids: %v\n", err)
		os.Exit(1)
	}
	sort.Strings(files)

	rows := []row{}
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			fmt.Fprintf(os.Stderr, "content_baseline_ids: reading %s: %v\n", f, err)
			os.Exit(1)
		}
		course := strings.TrimSuffix(filepath.Base(f), ".sql")
		got, err := extractRows(course, string(src))
		if err != nil {
			fmt.Fprintf(os.Stderr, "content_baseline_ids: %v\n", err)
			os.Exit(1)
		}
		rows = append(rows, got...)
	}
	sort.Slice(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if a.Course != b.Course {
			return a.Course < b.Course
		}
		if a.Entity != b.Entity {
			return a.Entity < b.Entity
		}
		if a.ID != b.ID {
			return a.ID < b.ID
		}
		return a.SHA256 < b.SHA256
	})

	buf, err := json.MarshalIndent(rows, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "content_baseline_ids: encoding: %v\n", err)
		os.Exit(1)
	}
	if err := os.WriteFile(*out, append(buf, '\n'), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "content_baseline_ids: writing %s: %v\n", *out, err)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "content_baseline_ids: %d rows from %d fixtures -> %s\n", len(rows), len(files), *out)
}
