package metrics

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/backuprun"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

const backupScrapeTimeout = 2 * time.Second

func RegisterBackupAge(pool *pgxpool.Pool) {
	for _, kind := range []string{backuprun.KindBackup, backuprun.KindDrill} {
		promauto.NewGaugeFunc(prometheus.GaugeOpts{
			Name:        "backup_last_success_timestamp_seconds",
			Help:        "Unix time of the last successful backup or restore drill; 0 if none recorded.",
			ConstLabels: prometheus.Labels{"kind": kind},
		}, func() float64 {
			ctx, cancel := context.WithTimeout(context.Background(), backupScrapeTimeout)
			defer cancel()
			t, err := backuprun.LastSuccess(ctx, pool, kind)
			if err != nil || t == nil {
				return 0
			}
			return float64(t.Unix())
		})
	}
}
