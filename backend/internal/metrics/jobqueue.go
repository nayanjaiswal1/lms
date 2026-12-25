package metrics

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
)

const queueSQL = `
	SELECT count(*) FILTER (WHERE status IN ('pending', 'queued') AND run_at <= now()),
	       count(*) FILTER (WHERE status = 'running'),
	       COALESCE(EXTRACT(EPOCH FROM now() - min(run_at) FILTER (WHERE status IN ('pending', 'queued') AND run_at <= now())), 0)::float8
	FROM jobs
	WHERE deleted_at IS NULL AND job_type = 'one_time' AND status IN ('pending', 'queued', 'running')`

type queueCollector struct {
	pool   *pgxpool.Pool
	depth  *prometheus.Desc
	oldest *prometheus.Desc
}

func (c *queueCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.depth
	ch <- c.oldest
}

func (c *queueCollector) Collect(ch chan<- prometheus.Metric) {
	ctx, cancel := context.WithTimeout(context.Background(), backupScrapeTimeout)
	defer cancel()
	var due, running int
	var oldest float64
	if err := c.pool.QueryRow(ctx, queueSQL).Scan(&due, &running, &oldest); err != nil {
		slog.Warn("metrics: job queue", "error", err)
		return
	}
	ch <- prometheus.MustNewConstMetric(c.depth, prometheus.GaugeValue, float64(due), "due")
	ch <- prometheus.MustNewConstMetric(c.depth, prometheus.GaugeValue, float64(running), "running")
	ch <- prometheus.MustNewConstMetric(c.oldest, prometheus.GaugeValue, oldest)
}

func RegisterJobQueue(pool *pgxpool.Pool) {
	prometheus.MustRegister(&queueCollector{
		pool:   pool,
		depth:  prometheus.NewDesc("mindforge_job_queue_depth", "One-time jobs that are due or running.", []string{"state"}, nil),
		oldest: prometheus.NewDesc("mindforge_job_queue_oldest_seconds", "How long the oldest due job has waited.", nil, nil),
	})
}
