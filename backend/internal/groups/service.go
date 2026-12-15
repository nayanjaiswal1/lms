package groups

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/nayanjaiswal1/kit/httputil"
)

const URLParamGroup = "groupID"

type Service struct {
	pool  *pgxpool.Pool
	perms *authz.Service
}

func NewService(pool *pgxpool.Pool, perms *authz.Service) *Service {
	return &Service{pool: pool, perms: perms}
}

func (s *Service) IsManager(ctx context.Context, claims *auth.Claims) (bool, error) {
	ok, err := s.perms.HasPermission(ctx, claims.UserID, claims.OrgID, PermManage)
	if err != nil {
		return false, fmt.Errorf("groups: manager check: %w", err)
	}
	return ok, nil
}

func (s *Service) Access(ctx context.Context, claims *auth.Claims, groupID string) (Level, error) {
	var exists bool
	var rank int
	err := s.pool.QueryRow(ctx,
		`WITH RECURSIVE `+AncestorsCTE("up", "$1")+`
		 SELECT EXISTS (SELECT 1 FROM groups WHERE id = $1 AND org_id = $2),
		        COALESCE((SELECT max(CASE WHEN gm.role = 'mentor' AND gm.is_lead THEN 3 WHEN gm.role = 'mentor' THEN 2 WHEN gm.group_id = $1 THEN 1 ELSE 0 END)
		                  FROM group_members gm JOIN up ON gm.group_id = up.id
		                  WHERE gm.user_id = $3), 0)`,
		groupID, claims.OrgID, claims.UserID).Scan(&exists, &rank)
	if err != nil {
		return LevelNone, fmt.Errorf("groups: access: %w", err)
	}
	if !exists {
		return LevelNone, ErrNotFound
	}
	manager, err := s.IsManager(ctx, claims)
	if err != nil {
		return LevelNone, err
	}
	if manager {
		return LevelManager, nil
	}
	return Level(rank), nil
}

func (s *Service) MentoredIDs(ctx context.Context, claims *auth.Claims) (ids []string, scoped bool, err error) {
	manager, err := s.IsManager(ctx, claims)
	if err != nil || manager {
		return nil, false, err
	}
	rows, err := s.pool.Query(ctx, MentoredSubtreeSQL, claims.OrgID, claims.UserID)
	if err != nil {
		return nil, true, fmt.Errorf("groups: mentored groups: %w", err)
	}
	defer rows.Close()
	ids = []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, true, fmt.Errorf("groups: scan mentored group: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, true, rows.Err()
}

type levelKey struct{}

func LevelFromContext(ctx context.Context) Level {
	l, _ := ctx.Value(levelKey{}).(Level)
	return l
}

func (s *Service) RequireAccess(min Level) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := auth.RequireClaims(w, r)
			if !ok {
				return
			}
			level, err := s.Access(r.Context(), claims, httputil.URLParam(r, URLParamGroup))
			switch {
			case errors.Is(err, ErrNotFound), isBadUUID(err):
				httputil.WriteError(w, http.StatusNotFound, "Group not found.")
				return
			case err != nil:
				httputil.WriteError(w, http.StatusInternalServerError, "Could not verify access.")
				return
			case level < min:
				httputil.WriteError(w, http.StatusForbidden, "You do not have access to this group.")
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), levelKey{}, level)))
		})
	}
}

func isBadUUID(err error) bool {
	var pgErr interface{ SQLState() string }
	return errors.As(err, &pgErr) && pgErr.SQLState() == "22P02"
}

func (s *Service) tx(ctx context.Context, fn func(pgx.Tx) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("groups: begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fn(tx); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("groups: commit: %w", err)
	}
	return nil
}
