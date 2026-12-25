package labs

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

const (
	provisionLeaseTTL     = 30 * time.Second
	provisionLeaseRenew   = 10 * time.Second
	provisionMaxAttempts  = 2
	provisionResumeBatch  = 5
	provisionLeasePrefix  = "lab:provision:"
	provisionTriesPrefix  = "lab:provision:tries:"
	provisionTriesKeepFor = time.Hour
)

func (s *Service) holdProvision(ctx context.Context, sessionID string) (release func(), held bool) {
	key := provisionLeasePrefix + sessionID
	ok, err := s.rdb.SetNX(ctx, key, "1", provisionLeaseTTL).Result()
	if err != nil {
		slog.Error("labs.Service.holdProvision: take lease", "session_id", sessionID, "error", err)
		return func() {}, true
	}
	if !ok {
		return nil, false
	}
	if err := s.countProvisionTry(ctx, sessionID); err != nil {
		slog.Error("labs.Service.holdProvision: count try", "session_id", sessionID, "error", err)
	}
	stop := make(chan struct{})
	go func() {
		tick := time.NewTicker(provisionLeaseRenew)
		defer tick.Stop()
		for {
			select {
			case <-stop:
				return
			case <-tick.C:
				if err := s.rdb.Expire(ctx, key, provisionLeaseTTL).Err(); err != nil {
					slog.Error("labs.Service.holdProvision: renew lease", "session_id", sessionID, "error", err)
				}
			}
		}
	}()
	return func() {
		close(stop)
		if err := s.rdb.Del(context.WithoutCancel(ctx), key).Err(); err != nil {
			slog.Error("labs.Service.holdProvision: drop lease", "session_id", sessionID, "error", err)
		}
	}, true
}

func (s *Service) countProvisionTry(ctx context.Context, sessionID string) error {
	pipe := s.rdb.TxPipeline()
	pipe.Incr(ctx, provisionTriesPrefix+sessionID)
	pipe.Expire(ctx, provisionTriesPrefix+sessionID, provisionTriesKeepFor)
	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("labs: count provision try: %w", err)
	}
	return nil
}

func (s *Service) ResumeProvisioning(ctx context.Context) (int, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id FROM lab_sessions
		 WHERE status = $1 AND started_at < now() - make_interval(secs => $2)
		   AND started_at > now() - make_interval(secs => $3)
		 ORDER BY started_at LIMIT $4`,
		SessionStatusProvisioning, provisionLeaseTTL.Seconds(), ProvisionTimeoutSeconds, provisionResumeBatch)
	if err != nil {
		return 0, fmt.Errorf("labs: list interrupted setups: %w", err)
	}
	defer rows.Close()
	ids := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return 0, fmt.Errorf("labs: scan interrupted setup: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return 0, fmt.Errorf("labs: list interrupted setups: %w", err)
	}

	var wg sync.WaitGroup
	resumed := 0
	for _, id := range ids {
		interrupted, err := s.provisionInterrupted(ctx, id)
		if err != nil {
			return resumed, err
		}
		if !interrupted {
			continue
		}
		session, err := s.repo.GetSessionByID(ctx, id)
		if err != nil {
			return resumed, fmt.Errorf("labs: load interrupted setup: %w", err)
		}
		lab, err := s.repo.GetLabForSession(ctx, session)
		if err != nil {
			slog.Error("labs.Service.ResumeProvisioning: load lab", "session_id", id, "error", err)
			continue
		}
		resumed++
		wg.Go(func() { s.provisionContainer(ctx, session, lab) })
	}
	wg.Wait()
	return resumed, nil
}

func (s *Service) provisionInterrupted(ctx context.Context, sessionID string) (bool, error) {
	held, err := s.rdb.Exists(ctx, provisionLeasePrefix+sessionID).Result()
	if err != nil {
		return false, fmt.Errorf("labs: read provision lease: %w", err)
	}
	if held > 0 {
		return false, nil
	}
	tries, err := s.rdb.Exists(ctx, provisionTriesPrefix+sessionID).Result()
	if err != nil {
		return false, fmt.Errorf("labs: read provision tries: %w", err)
	}
	if tries == 0 {
		return true, nil
	}
	n, err := s.rdb.Get(ctx, provisionTriesPrefix+sessionID).Int()
	if err != nil {
		return false, fmt.Errorf("labs: read provision tries: %w", err)
	}
	return n < provisionMaxAttempts, nil
}
