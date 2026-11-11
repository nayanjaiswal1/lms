package paths

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/mindforge/backend/internal/presence"
)

// PresenceKind is the presence kind name for paths; a subject's ref is the path slug.
const PresenceKind = "path"

// presenceKind plugs public paths into presence: "public" is exactly what an anonymous reader can already
// open (publicPathSQL), so stats and the public MCP never expose more than the page does.
type presenceKind struct{ pool *pgxpool.Pool }

// NewPresenceKind returns the presence.Kind for public paths.
func NewPresenceKind(pool *pgxpool.Pool) presence.Kind { return presenceKind{pool: pool} }

func (k presenceKind) Resolve(ctx context.Context, ref string) (presence.Subject, error) {
	var s presence.Subject
	err := k.pool.QueryRow(ctx, `SELECT s.id::text, s.slug, s.name FROM paths s WHERE s.slug = $1 AND `+publicPathSQL, ref).
		Scan(&s.ID, &s.Ref, &s.Name)
	if errors.Is(err, pgx.ErrNoRows) {
		return presence.Subject{}, presence.ErrNotFound
	}
	if err != nil {
		return presence.Subject{}, fmt.Errorf("paths: resolve public path: %w", err)
	}
	return s, nil
}

func (k presenceKind) PublicSubjectIDs(ctx context.Context) ([]string, error) {
	rows, err := k.pool.Query(ctx, `SELECT s.id::text FROM paths s WHERE `+publicPathSQL)
	if err != nil {
		return nil, fmt.Errorf("paths: list public path ids: %w", err)
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("paths: scan public path id: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// catalogLimit bounds the public catalog handed to an AI client.
const catalogLimit = 100

func (k presenceKind) Catalog(ctx context.Context) ([]presence.CatalogEntry, error) {
	rows, err := k.pool.Query(ctx,
		`SELECT s.slug, s.name, (SELECT COUNT(*) FROM path_items si WHERE si.path_id = s.id)
		   FROM paths s WHERE `+publicPathSQL+` ORDER BY s.created_at DESC, s.id LIMIT $1`, catalogLimit)
	if err != nil {
		return nil, fmt.Errorf("paths: public catalog: %w", err)
	}
	defer rows.Close()
	out := []presence.CatalogEntry{}
	for rows.Next() {
		var e presence.CatalogEntry
		if err := rows.Scan(&e.Ref, &e.Name, &e.ItemCount); err != nil {
			return nil, fmt.Errorf("paths: scan public catalog: %w", err)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// Detail returns a public path (roadmap or system list) with its items, text cleaned for use as model input: item text is
// user-authored.
func (k presenceKind) Detail(ctx context.Context, ref string) (presence.Detail, error) {
	subj, err := k.Resolve(ctx, ref)
	if err != nil {
		return presence.Detail{}, err
	}
	d := presence.Detail{Subject: subj, Items: []presence.Item{}}
	d.Name = presence.Clean(subj.Name, 200)
	var desc *string
	if err := k.pool.QueryRow(ctx, `SELECT COALESCE(goal_description, description) FROM paths WHERE id = $1`, subj.ID).Scan(&desc); err != nil {
		return presence.Detail{}, fmt.Errorf("paths: public path description: %w", err)
	}
	if desc != nil {
		d.Description = presence.Clean(*desc, 500)
	}
	rows, err := k.pool.Query(ctx,
		`SELECT topic_tag, title, group_path, category FROM path_items WHERE path_id = $1 ORDER BY order_index, id`, subj.ID)
	if err != nil {
		return presence.Detail{}, fmt.Errorf("paths: public path items: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var it presence.Item
		var group []string
		var category *string
		if err := rows.Scan(&it.Ref, &it.Title, &group, &category); err != nil {
			return presence.Detail{}, fmt.Errorf("paths: scan public path item: %w", err)
		}
		it.Position = len(d.Items) + 1
		it.Title = presence.Clean(it.Title, 200)
		if len(group) == 0 && category != nil { // a list's section is its category; a roadmap's is its group path
			group = []string{*category}
		}
		it.Group = presence.Clean(strings.Join(group, " / "), 200)
		d.Items = append(d.Items, it)
	}
	return d, rows.Err()
}

// UserProgress counts, per signed-in user with at least one item of the path done, how many and when the
// latest was finished.
func (k presenceKind) UserProgress(ctx context.Context, subjectID string) (presence.UserProgress, error) {
	var p presence.UserProgress
	if err := k.pool.QueryRow(ctx, `SELECT COUNT(*) FROM path_items WHERE path_id = $1`, subjectID).Scan(&p.Total); err != nil {
		return p, fmt.Errorf("paths: count items: %w", err)
	}
	rows, err := k.pool.Query(ctx,
		`SELECT COUNT(*), COALESCE(MAX(upp.solved_at), 'epoch')
		   FROM user_problem_progress upp
		   JOIN path_items si ON si.topic_tag = upp.topic_tag AND si.path_id = $1
		   JOIN path_item_acks pia ON pia.path_id = si.path_id AND pia.topic_tag = si.topic_tag AND pia.user_id = upp.user_id
		  WHERE upp.status = 'done' GROUP BY upp.user_id`, subjectID)
	if err != nil {
		return p, fmt.Errorf("paths: learner progress: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var u presence.UserDone
		if err := rows.Scan(&u.Done, &u.Last); err != nil {
			return p, fmt.Errorf("paths: scan learner progress: %w", err)
		}
		p.Learner = append(p.Learner, u)
	}
	return p, rows.Err()
}

// NewPresenceService builds the presence service with the paths kind registered; the server's HTTP router and
// its job runner each build one over the same pool and Redis.
func NewPresenceService(pool *pgxpool.Pool, rdb *redis.Client, secret string) *presence.Service {
	svc := presence.New(pool, rdb, secret)
	svc.Register(PresenceKind, NewPresenceKind(pool))
	return svc
}
