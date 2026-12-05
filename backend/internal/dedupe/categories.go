package dedupe

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"
)

const categoriesSQL = `SELECT category, count(*)::int FROM (
	SELECT category FROM entries WHERE user_id = $1 AND entry_type = 'journal' AND category <> ''
	UNION ALL
	SELECT pi.category FROM path_items pi
	  JOIN user_paths up ON up.path_id = pi.path_id AND up.user_id = $1 AND up.role = 'owner'
	 WHERE pi.category IS NOT NULL AND pi.category <> ''
) c GROUP BY category`

type categoryUse struct {
	Name  string
	Count int
}

func loadCategories(ctx context.Context, db DB, userID string) ([]categoryUse, error) {
	rows, err := db.Query(ctx, categoriesSQL, userID)
	if err != nil {
		return nil, fmt.Errorf("dedupe: categories: %w", err)
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (categoryUse, error) {
		var c categoryUse
		err := r.Scan(&c.Name, &c.Count)
		return c, err
	})
	if err != nil {
		return nil, fmt.Errorf("dedupe: categories: %w", err)
	}
	sort.Slice(out, func(a, b int) bool {
		if out[a].Count != out[b].Count {
			return out[a].Count > out[b].Count
		}
		return out[a].Name < out[b].Name
	})
	return out, nil
}

func CanonicalCategory(ctx context.Context, db DB, userID, raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	key := Norm(raw)
	if key == "" {
		return raw, nil
	}
	var canonical string
	err := db.QueryRow(ctx, `SELECT canonical FROM category_aliases WHERE user_id = $1 AND alias_norm = $2`, userID, key).Scan(&canonical)
	if err == nil {
		return canonical, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", fmt.Errorf("dedupe.CanonicalCategory: alias: %w", err)
	}
	cats, err := loadCategories(ctx, db, userID)
	if err != nil {
		return "", err
	}
	for _, c := range cats {
		if c.Name == raw {
			return raw, nil
		}
	}
	for _, c := range cats {
		if Norm(c.Name) == key {
			return c.Name, nil
		}
	}
	return raw, nil
}

type categorySnapshot struct {
	To      string            `json:"to"`
	From    []string          `json:"from"`
	Entries map[string]string `json:"entries"`
	Items   map[string]string `json:"items"`
	Aliases map[string]string `json:"aliases"`
}

func collectPairs(ctx context.Context, tx pgx.Tx, into map[string]string, sql string, args ...any) error {
	rows, err := tx.Query(ctx, sql, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return err
		}
		into[k] = v
	}
	return rows.Err()
}

func normAll(names []string) []string {
	out := make([]string, len(names))
	for i, n := range names {
		out[i] = Norm(n)
	}
	return out
}

func mergeCategories(ctx context.Context, tx pgx.Tx, userID, batch, to string, from []string) error {
	snap := categorySnapshot{To: to, From: from, Entries: map[string]string{}, Items: map[string]string{}, Aliases: map[string]string{}}
	keys := normAll(from)
	if err := collectPairs(ctx, tx, snap.Entries,
		`SELECT id::text, category FROM entries WHERE user_id = $1 AND entry_type = 'journal' AND category = ANY($2) FOR UPDATE`,
		userID, from); err != nil {
		return fmt.Errorf("dedupe: merge categories: entries: %w", err)
	}
	if err := collectPairs(ctx, tx, snap.Items,
		`SELECT pi.id::text, pi.category FROM path_items pi
		   JOIN user_paths up ON up.path_id = pi.path_id AND up.user_id = $1 AND up.role = 'owner'
		  WHERE pi.category = ANY($2) FOR UPDATE OF pi`, userID, from); err != nil {
		return fmt.Errorf("dedupe: merge categories: items: %w", err)
	}
	if err := collectPairs(ctx, tx, snap.Aliases,
		`SELECT alias_norm, canonical FROM category_aliases WHERE user_id = $1 AND (alias_norm = ANY($2) OR canonical = ANY($3))`,
		userID, keys, from); err != nil {
		return fmt.Errorf("dedupe: merge categories: aliases: %w", err)
	}
	if err := SaveVersion(ctx, tx, userID, RefCategory, to, "merge", &batch, snap); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx,
		`UPDATE entries SET category = $3, updated_at = now() WHERE user_id = $1 AND entry_type = 'journal' AND category = ANY($2)`,
		userID, from, to); err != nil {
		return fmt.Errorf("dedupe: merge categories: rename entries: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`UPDATE path_items pi SET category = $3 FROM user_paths up
		  WHERE up.path_id = pi.path_id AND up.user_id = $1 AND up.role = 'owner' AND pi.category = ANY($2)`,
		userID, from, to); err != nil {
		return fmt.Errorf("dedupe: merge categories: rename items: %w", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE category_aliases SET canonical = $3 WHERE user_id = $1 AND canonical = ANY($2)`,
		userID, from, to); err != nil {
		return fmt.Errorf("dedupe: merge categories: repoint aliases: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO category_aliases (user_id, alias_norm, canonical)
		 SELECT $1, k, $3 FROM unnest($2::text[]) k WHERE k <> $4
		 ON CONFLICT (user_id, alias_norm) DO UPDATE SET canonical = EXCLUDED.canonical`,
		userID, keys, to, Norm(to)); err != nil {
		return fmt.Errorf("dedupe: merge categories: aliases: %w", err)
	}
	return nil
}

func undoCategories(ctx context.Context, tx pgx.Tx, userID string, snap categorySnapshot) error {
	for id, cat := range snap.Entries {
		if _, err := tx.Exec(ctx, `UPDATE entries SET category = $3 WHERE id = $1::uuid AND user_id = $2`, id, userID, cat); err != nil {
			return fmt.Errorf("dedupe: undo categories: entry: %w", err)
		}
	}
	for id, cat := range snap.Items {
		if _, err := tx.Exec(ctx, `UPDATE path_items SET category = $2 WHERE id = $1::uuid`, id, cat); err != nil {
			return fmt.Errorf("dedupe: undo categories: item: %w", err)
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM category_aliases WHERE user_id = $1 AND alias_norm = ANY($2)`,
		userID, normAll(snap.From)); err != nil {
		return fmt.Errorf("dedupe: undo categories: aliases: %w", err)
	}
	for k, c := range snap.Aliases {
		if _, err := tx.Exec(ctx,
			`INSERT INTO category_aliases (user_id, alias_norm, canonical) VALUES ($1, $2, $3)
			 ON CONFLICT (user_id, alias_norm) DO UPDATE SET canonical = EXCLUDED.canonical`, userID, k, c); err != nil {
			return fmt.Errorf("dedupe: undo categories: restore alias: %w", err)
		}
	}
	return nil
}
