package knowledge

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
)

const minSubjectStem = 4

var copySuffix = regexp.MustCompile(`\s*\([1-9]\d?\)\s*$`)

func canonLabel(label string) string {
	return pointKey(copySuffix.ReplaceAllString(strings.TrimSpace(label), ""))
}

func (r *Repo) twin(ctx context.Context, q querier, userID, concept, label, except string) (string, error) {
	want := canonLabel(label)
	if want == "" {
		return "", nil
	}
	rows, err := q.Query(ctx,
		`SELECT point_key, label FROM user_concept_state
		  WHERE user_id = $1 AND concept_key = $2 AND point_key <> $3 ORDER BY ref`, userID, concept, except)
	if err != nil {
		return "", fmt.Errorf("find twin: %w", err)
	}
	var key, have, found string
	_, err = pgx.ForEachRow(rows, []any{&key, &have}, func() error {
		if found == "" && (canonLabel(have) == want || key == want) {
			found = key
		}
		return nil
	})
	if err != nil {
		return "", fmt.Errorf("find twin: %w", err)
	}
	return found, nil
}

func notebookDupes(nb Notebook) [][]int {
	var out [][]int
	for _, sub := range sortedKeys(nb.Subjects) {
		groups := map[string][]int{}
		var order []string
		for _, concept := range sortedKeys(nb.Subjects[sub]) {
			for _, pt := range nb.Subjects[sub][concept] {
				key := canonLabel(pt[1].(string))
				if key == "" {
					continue
				}
				if _, seen := groups[key]; !seen {
					order = append(order, key)
				}
				groups[key] = append(groups[key], pt[0].(int))
			}
		}
		for _, k := range order {
			if len(groups[k]) > 1 {
				out = append(out, groups[k])
			}
		}
	}
	return out
}

func similarSubjects(subjects []string) [][]string {
	var out [][]string
	for i, a := range subjects {
		for _, b := range subjects[i+1:] {
			if sameSubject(a, b) {
				out = append(out, []string{a, b})
			}
		}
	}
	return out
}

func sameSubject(a, b string) bool {
	wa, wb := strings.Split(canonLabel(a), "-"), strings.Split(canonLabel(b), "-")
	if len(wa) != len(wb) || wa[0] == "" {
		return false
	}
	for i := range wa {
		if wa[i] == wb[i] {
			continue
		}
		if min(len(wa[i]), len(wb[i])) < minSubjectStem || !strings.HasPrefix(wa[i], wb[i]) && !strings.HasPrefix(wb[i], wa[i]) {
			return false
		}
	}
	return true
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
