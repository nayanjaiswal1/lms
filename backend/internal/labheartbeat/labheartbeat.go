package labheartbeat

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

const (
	key = "lab:heartbeats"

	flushBatch = 5000
)

var removeIfUnchanged = redis.NewScript(`
for i = 1, #ARGV, 2 do
  if redis.call('ZSCORE', KEYS[1], ARGV[i]) == ARGV[i+1] then
    redis.call('ZREM', KEYS[1], ARGV[i])
  end
end
return 1`)

func Touch(ctx context.Context, rdb *redis.Client, pool *pgxpool.Pool, sessionID string) error {
	if rdb != nil {
		err := rdb.ZAdd(ctx, key, redis.Z{Score: float64(time.Now().UnixMilli()), Member: sessionID}).Err()
		if err == nil {
			return nil
		}
		slog.Warn("labheartbeat: redis write failed, writing postgres", "session", sessionID, "error", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE lab_sessions SET last_active_at = now() WHERE id = $1`, sessionID); err != nil {
		return fmt.Errorf("labheartbeat.Touch: %w", err)
	}
	return nil
}

func Flush(ctx context.Context, rdb *redis.Client, pool *pgxpool.Pool) (int, error) {
	if rdb == nil {
		return 0, nil
	}
	pending, err := rdb.ZRangeWithScores(ctx, key, 0, flushBatch-1).Result()
	if err != nil {
		return 0, fmt.Errorf("labheartbeat.Flush: read: %w", err)
	}
	if len(pending) == 0 {
		return 0, nil
	}
	ids := make([]string, len(pending))
	millis := make([]int64, len(pending))
	removeArgs := make([]any, 0, len(pending)*2)
	for i, z := range pending {
		id, _ := z.Member.(string)
		ids[i], millis[i] = id, int64(z.Score)
		removeArgs = append(removeArgs, id, fmt.Sprintf("%d", int64(z.Score)))
	}
	tag, err := pool.Exec(ctx, `
		UPDATE lab_sessions s SET last_active_at = to_timestamp(v.ms / 1000.0)
		FROM unnest($1::uuid[], $2::bigint[]) AS v(id, ms)
		WHERE s.id = v.id AND s.last_active_at < to_timestamp(v.ms / 1000.0)`,
		ids, millis)
	if err != nil {
		return 0, fmt.Errorf("labheartbeat.Flush: update: %w", err)
	}
	if err := removeIfUnchanged.Run(ctx, rdb, []string{key}, removeArgs...).Err(); err != nil {
		return 0, fmt.Errorf("labheartbeat.Flush: trim: %w", err)
	}
	return int(tag.RowsAffected()), nil
}
