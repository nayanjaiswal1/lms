package entries

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/nayanjaiswal1/kit/db"

	"github.com/mindforge/backend/internal/dedupe"
)

type entrySnapshot struct {
	EntryDate   string `json:"entry_date"`
	Category    string `json:"category"`
	Subcategory string `json:"subcategory"`
	Title       string `json:"title"`
	Content     string `json:"content"`
}

func (s entrySnapshot) differs(req UpdateEntryRequest) bool {
	ne := func(p *string, v string) bool { return p != nil && *p != v }
	return ne(req.EntryDate, s.EntryDate) || ne(req.Category, s.Category) || ne(req.Subcategory, s.Subcategory) ||
		ne(req.Title, s.Title) || ne(req.Content, s.Content)
}

func (r *Repo) UpdateEntry(ctx context.Context, userID, id string, req UpdateEntryRequest) (Entry, error) {
	return r.updateEntry(ctx, userID, id, req, "edit")
}

func (r *Repo) updateEntry(ctx context.Context, userID, id string, req UpdateEntryRequest, action string) (Entry, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Entry{}, fmt.Errorf("entries: update entry: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var before entrySnapshot
	err = tx.QueryRow(ctx,
		`SELECT entry_date::text, category, subcategory, title, content FROM entries
		  WHERE id::text = $1 AND user_id = $2 AND entry_type = 'journal' FOR UPDATE`, id, userID).
		Scan(&before.EntryDate, &before.Category, &before.Subcategory, &before.Title, &before.Content)
	if errors.Is(err, pgx.ErrNoRows) {
		return Entry{}, ErrNotFound
	}
	if err != nil {
		return Entry{}, fmt.Errorf("entries: update entry: lock: %w", err)
	}
	if req.Category != nil {
		c, err := dedupe.CanonicalCategory(ctx, tx, userID, *req.Category)
		if err != nil {
			return Entry{}, err
		}
		req.Category = &c
	}
	if before.differs(req) {
		if action == "edit" {
			err = dedupe.SaveEditVersion(ctx, tx, userID, dedupe.RefEntry, id, before)
		} else {
			err = dedupe.SaveVersion(ctx, tx, userID, dedupe.RefEntry, id, action, nil, before)
		}
		if err != nil {
			return Entry{}, err
		}
	}
	e, err := scanEntry(tx.QueryRow(ctx,
		`UPDATE entries
		 SET entry_date  = COALESCE($3::date, entry_date),
		     category    = COALESCE($4, category),
		     subcategory = COALESCE($5, subcategory),
		     title       = COALESCE($6, title),
		     content     = COALESCE($7, content),
		     updated_at  = now()
		 WHERE id = $1 AND user_id = $2 AND entry_type = 'journal'
		 RETURNING `+entryColumns,
		id, userID, req.EntryDate, req.Category, req.Subcategory, req.Title, req.Content,
	))
	if err != nil {
		if db.IsUniqueViolation(err) {
			return Entry{}, ErrDuplicate
		}
		return Entry{}, fmt.Errorf("entries: update entry: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Entry{}, fmt.Errorf("entries: update entry: commit: %w", err)
	}
	return e, nil
}

func (r *Repo) ListVersions(ctx context.Context, userID, id string) ([]dedupe.Version, error) {
	if _, err := r.GetEntry(ctx, userID, id); err != nil {
		return nil, err
	}
	return dedupe.ListVersions(ctx, r.pool, userID, dedupe.RefEntry, id)
}

func (r *Repo) RestoreVersion(ctx context.Context, userID, id, versionID string) (Entry, error) {
	v, err := dedupe.GetVersion(ctx, r.pool, userID, dedupe.RefEntry, id, versionID)
	if errors.Is(err, dedupe.ErrVersionNotFound) {
		return Entry{}, ErrNotFound
	}
	if err != nil {
		return Entry{}, err
	}
	var s entrySnapshot
	if err := json.Unmarshal(v.Snapshot, &s); err != nil || s.Title == "" {
		return Entry{}, ErrNotFound
	}
	return r.updateEntry(ctx, userID, id, UpdateEntryRequest{
		EntryDate: &s.EntryDate, Category: &s.Category, Subcategory: &s.Subcategory, Title: &s.Title, Content: &s.Content,
	}, "restore")
}
