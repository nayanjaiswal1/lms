// Package baseline extracts every row that the generator seeds (id + content
// hash of its VALUES tuple) from rendered SQL. It is the single implementation
// behind content/baseline-ids.json (`mf baseline`) and the M3 parity gate.
package baseline

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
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

// Row is one seeded row: its id and the sha256 of its VALUES tuple.
type Row struct {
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

// Tuple is one VALUES tuple of an INSERT: its table, column list, the raw SQL
// of each value (parallel to Columns) and the whole tuple text.
type Tuple struct {
	Table   string
	Columns []string
	Values  []string
	ID      string
	Raw     string
}

// ExtractRows returns one row per VALUES tuple of every generated-table INSERT
// in one fixture file.
func ExtractRows(course, src string) ([]Row, error) {
	var rows []Row
	err := eachTuple(course, src, func(table string) bool { return generatedTables[table] }, true,
		func(table string, _ []string, tuple, id string) error {
			sum := sha256.Sum256([]byte(tuple))
			rows = append(rows, Row{Course: course, Entity: table, ID: id, SHA256: hex.EncodeToString(sum[:])})
			return nil
		})
	return rows, err
}

// ExtractTuples returns every VALUES tuple of every INSERT in src whose first
// column is "id" (any table, not just the generated ones), with its columns and
// per-column values split out, so a caller can compare a rendered row to the
// database column by column.
func ExtractTuples(course, src string) ([]Tuple, error) {
	var out []Tuple
	err := eachTuple(course, src, func(string) bool { return true }, false,
		func(table string, cols []string, tuple, id string) error {
			vals, err := splitValues(tuple)
			if err != nil {
				return fmt.Errorf("%s: %s: %w", course, table, err)
			}
			if len(vals) != len(cols) {
				return fmt.Errorf("%s: %s: %d values for %d columns", course, table, len(vals), len(cols))
			}
			out = append(out, Tuple{Table: table, Columns: cols, Values: vals, ID: id, Raw: tuple})
			return nil
		})
	return out, err
}

// splitValues splits "(a, 'b,c', f(1,2))" into its top-level values.
func splitValues(tuple string) ([]string, error) {
	if len(tuple) < 2 || tuple[0] != '(' || tuple[len(tuple)-1] != ')' {
		return nil, fmt.Errorf("malformed tuple")
	}
	body := tuple[1 : len(tuple)-1]
	var vals []string
	depth, start := 0, 0
	for i := 0; i < len(body); i++ {
		if end := skipToken(body, i); end >= 0 {
			i = end - 1
			continue
		}
		switch body[i] {
		case '(', '[':
			depth++
		case ')', ']':
			depth--
		case ',':
			if depth == 0 {
				vals = append(vals, strings.TrimSpace(body[start:i]))
				start = i + 1
			}
		}
	}
	return append(vals, strings.TrimSpace(body[start:])), nil
}

// eachTuple walks every INSERT of src. strict makes a first column other than
// "id" an error (the baseline contract); otherwise such inserts are skipped.
func eachTuple(course, src string, want func(table string) bool, strict bool, fn func(table string, cols []string, tuple, id string) error) error {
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
		if !want(table) {
			continue
		}
		var cols []string
		for _, c := range strings.Split(stmt[m[4]:m[5]], ",") {
			cols = append(cols, strings.TrimSpace(c))
		}
		if cols[0] != "id" {
			if !strict {
				continue
			}
			return fmt.Errorf("%s: %s first column is %q, want \"id\"", course, table, cols[0])
		}
		pos := skipSpace(stmt, m[1])
		for pos < len(stmt) && stmt[pos] == '(' {
			end, err := matchParen(stmt, pos)
			if err != nil {
				return fmt.Errorf("%s: %s: %w", course, table, err)
			}
			tuple := stmt[pos : end+1]
			id, err := quotedLiteral(tuple, skipSpace(tuple, 1))
			if err != nil {
				return fmt.Errorf("%s: %s: %w", course, table, err)
			}
			if !uuidRe.MatchString(id) {
				return fmt.Errorf("%s: %s: id %q is not a canonical uuid", course, table, id)
			}
			if err := fn(table, cols, tuple, id); err != nil {
				return err
			}
			pos = skipSpace(stmt, end+1)
			if pos < len(stmt) && stmt[pos] == ',' {
				pos = skipSpace(stmt, pos+1)
				continue
			}
			break
		}
	}
	return nil
}

// Sort orders rows by (course, entity, id, hash).
func Sort(rows []Row) {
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
}

// Collect extracts and sorts the rows of every <course>.sql under dir.
func Collect(dir string) ([]Row, int, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.sql"))
	if err != nil {
		return nil, 0, fmt.Errorf("baseline.Collect: %w", err)
	}
	sort.Strings(files)
	rows := []Row{}
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			return nil, 0, fmt.Errorf("baseline.Collect: reading %s: %w", f, err)
		}
		got, err := ExtractRows(strings.TrimSuffix(filepath.Base(f), ".sql"), string(src))
		if err != nil {
			return nil, 0, fmt.Errorf("baseline.Collect: %w", err)
		}
		rows = append(rows, got...)
	}
	Sort(rows)
	return rows, len(files), nil
}

// Marshal renders rows exactly as stored in content/baseline-ids.json.
func Marshal(rows []Row) ([]byte, error) {
	buf, err := json.MarshalIndent(rows, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("baseline.Marshal: %w", err)
	}
	return append(buf, '\n'), nil
}

// CourseCount returns how many distinct courses a baseline-ids.json covers.
func CourseCount(jsonPath string) (int, error) {
	raw, err := os.ReadFile(jsonPath)
	if err != nil {
		return 0, fmt.Errorf("baseline.CourseCount: %w", err)
	}
	var rows []Row
	if err := json.Unmarshal(raw, &rows); err != nil {
		return 0, fmt.Errorf("baseline.CourseCount: %s: %w", jsonPath, err)
	}
	seen := map[string]bool{}
	for _, r := range rows {
		seen[r.Course] = true
	}
	return len(seen), nil
}
