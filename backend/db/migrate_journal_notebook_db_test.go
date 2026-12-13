package db_test

import (
	"context"
	"strings"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
)

func TestJournalMigrationKeepsEveryEntry(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	if err := runMigrationFile(t, pool, "075_journal_into_notebook.down.sql"); err != nil {
		t.Fatalf("down on an empty database: %v", err)
	}

	var user, a, b, c, diary, capture string
	scan := func(dst *string, query string, args ...any) {
		t.Helper()
		if err := pool.QueryRow(ctx, query, args...).Scan(dst); err != nil {
			t.Fatalf("%s: %v", query, err)
		}
	}
	scan(&user, `INSERT INTO users (email, name) VALUES ('mig-journal@mindforge.test', 'j') RETURNING id`)
	long := strings.Repeat("x", 15000)
	scan(&a, `INSERT INTO entries (user_id, entry_type, entry_date, category, subcategory, title, content) VALUES ($1, 'journal', '2026-05-01', 'Backend', 'Redis', 'SETNX', 'locks') RETURNING id`, user)
	scan(&b, `INSERT INTO entries (user_id, entry_type, entry_date, category, subcategory, title, content) VALUES ($1, 'journal', '2026-05-01', 'Infra', 'Redis', 'SETNX', 'locks') RETURNING id`, user)
	scan(&c, `INSERT INTO entries (user_id, entry_type, entry_date, category, subcategory, title, content) VALUES ($1, 'journal', '2026-05-02', 'Backend', 'Redis', 'Long', $2) RETURNING id`, user, long)
	scan(&diary, `INSERT INTO entries (user_id, entry_type, entry_date, content) VALUES ($1, 'diary', '2026-05-01', 'dear diary') RETURNING id`, user)
	scan(&capture, `INSERT INTO captures (user_id, type, kind, category, subcategory, title, content, journal_entry_id, status) VALUES ($1, 'link', 'note', 'Backend', 'Redis', 't', 'c', $2, 'promoted') RETURNING id`, user, a)

	if err := runMigrationFile(t, pool, "075_journal_into_notebook.sql"); err != nil {
		t.Fatalf("up on old-shape data: %v", err)
	}

	checks := []struct {
		name  string
		query string
		want  int
	}{
		{"three journal entries became sections with their ids", `SELECT count(*) FROM concept_sections WHERE source = 'journal' AND id IN ('` + a + `','` + b + `','` + c + `')`, 3},
		{"category and subcategory became subject and concept", `SELECT count(*) FROM concept_sections WHERE id = '` + b + `' AND subject = 'Infra' AND concept_key = 'Redis' AND entry_date = '2026-05-01'`, 1},
		{"a 15000 character body is kept whole", `SELECT count(*) FROM concept_sections WHERE id = '` + c + `' AND char_length(body) = 15000`, 1},
		{"journal rows left entries, the diary page stayed", `SELECT count(*) FROM entries WHERE user_id = '` + user + `'`, 1},
		{"diary row kept its id", `SELECT count(*) FROM entries WHERE id = '` + diary + `' AND content = 'dear diary'`, 1},
		{"capture still points at its entry", `SELECT count(*) FROM captures WHERE id = '` + capture + `' AND journal_entry_id = '` + a + `'`, 1},
	}
	for _, ch := range checks {
		if got := scalar(t, pool, ch.query); got != ch.want {
			t.Errorf("%s: got %d, want %d", ch.name, got, ch.want)
		}
	}

	if err := runMigrationFile(t, pool, "075_journal_into_notebook.sql"); err != nil {
		t.Fatalf("up is not idempotent: %v", err)
	}
	if err := runMigrationFile(t, pool, "075_journal_into_notebook.down.sql"); err != nil {
		t.Fatalf("down: %v", err)
	}
	back := []struct {
		name  string
		query string
		want  int
	}{
		{"all journal entries restored with ids", `SELECT count(*) FROM entries WHERE entry_type = 'journal' AND id IN ('` + a + `','` + b + `','` + c + `')`, 3},
		{"fields restored", `SELECT count(*) FROM entries WHERE id = '` + b + `' AND category = 'Infra' AND subcategory = 'Redis' AND title = 'SETNX' AND content = 'locks'`, 1},
		{"sections removed", `SELECT count(*) FROM concept_sections WHERE source = 'journal'`, 0},
		{"capture link restored", `SELECT count(*) FROM captures WHERE id = '` + capture + `' AND journal_entry_id = '` + a + `'`, 1},
	}
	for _, ch := range back {
		if got := scalar(t, pool, ch.query); got != ch.want {
			t.Errorf("%s: got %d, want %d", ch.name, got, ch.want)
		}
	}
}
