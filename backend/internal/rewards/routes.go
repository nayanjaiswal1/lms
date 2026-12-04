package rewards

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func New(pool *pgxpool.Pool, rdb *redis.Client) *Handler {
	repo := NewRepo(pool, rdb)
	svc := NewService(repo)
	return NewHandler(svc)
}

func NewServiceFromPool(pool *pgxpool.Pool, rdb *redis.Client) *Service {
	return NewService(NewRepo(pool, rdb))
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Get("/api/rewards/definitions", h.ListDefinitions)

	r.Get("/api/rewards/me", h.GetMyProfile)
	r.Get("/api/rewards/leaderboard", h.GetLeaderboard)
	r.Get("/api/rewards/leaderboard/me", h.GetMyRank)
}
