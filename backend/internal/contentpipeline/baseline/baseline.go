package baseline

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
)

var generatedTables = map[string]bool{
	"courses":                true,
	"course_sections":        true,
	"course_modules":         true,
	"lab_definitions":        true,
	"lab_recipes":            true,
	"lab_tasks":              true,
	"lab_task_versions":      true,
	"lab_task_version_items": true,
	"coding_problems":        true,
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

type Row struct {
	Course string `json:"course"`
	Entity string `json:"entity"`
	ID     string `json:"id"`
	SHA256 string `json:"sha256"`
}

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

type Tuple struct {
	Table   string
	Columns []string
	Values  []string
	ID      string
	Raw     string
}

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

func eachTuple(course, src string, want func(table string) bool, strict bool, fn func(table string, cols []string, tuple, id string) error) error {
	for _, raw := range splitStatements(src) {
		stmt := strings.TrimSpace(raw)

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
