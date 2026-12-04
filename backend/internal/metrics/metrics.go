package metrics

import (
	"context"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	httpRequestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "mindforge_http_requests_total",
		Help: "Total HTTP requests, by method, route pattern, and status code.",
	}, []string{"method", "route", "status"})

	httpRequestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "mindforge_http_request_duration_seconds",
		Help:    "HTTP request duration in seconds, by method and route pattern.",
		Buckets: prometheus.DefBuckets,
	}, []string{"method", "route"})

	jobRunsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "mindforge_job_runs_total",
		Help: "Total background job runs, by handler and final status.",
	}, []string{"handler", "status"})

	jobDurationSeconds = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "mindforge_job_duration_seconds",
		Help:    "Background job execution duration in seconds, by handler.",
		Buckets: []float64{.1, .5, 1, 2, 5, 10, 30, 60, 120, 300},
	}, []string{"handler"})
)

func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(ww, r)

		route := chi.RouteContext(r.Context()).RoutePattern()
		if route == "" {
			route = "unmatched"
		}
		httpRequestDuration.WithLabelValues(r.Method, route).Observe(time.Since(start).Seconds())
		httpRequestsTotal.WithLabelValues(r.Method, route, strconv.Itoa(ww.status)).Inc()
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (r *statusRecorder) Flush() {
	if f, ok := r.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (r *statusRecorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

func Handler() http.Handler {
	return promhttp.Handler()
}

func RecordJobRun(handler, status string, duration time.Duration) {
	jobRunsTotal.WithLabelValues(handler, status).Inc()
	jobDurationSeconds.WithLabelValues(handler).Observe(duration.Seconds())
}

var (
	knowledgeRepeatTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "mindforge_knowledge_repeat_total",
		Help: "Recorded questions the learner had already been asked, by whether the level was the same.",
	}, []string{"same_level"})

	vetRepeatWarnTotal = promauto.NewCounter(prometheus.CounterOpts{
		Name: "mindforge_vet_repeat_warn_total",
		Help: "Planned questions flagged as repeats by get_learning_context vet_questions.",
	})

	knowledgeRecordTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "mindforge_knowledge_record_total",
		Help: "Knowledge ledger rows recorded, by source channel.",
	}, []string{"source"})

	contextTokens = promauto.NewHistogram(prometheus.HistogramOpts{
		Name:    "mindforge_context_tokens",
		Help:    "Estimated tokens of a get_learning_context response.",
		Buckets: []float64{5, 100, 300, 600, 900, 1200},
	})
)

func KnowledgeRepeat(sameLevel bool) {
	knowledgeRepeatTotal.WithLabelValues(strconv.FormatBool(sameLevel)).Inc()
}

func VetRepeatWarn() { vetRepeatWarnTotal.Inc() }

func KnowledgeRecorded(source string) { knowledgeRecordTotal.WithLabelValues(source).Inc() }

func ContextTokens(n int) { contextTokens.Observe(float64(n)) }

const stuckRatioTTL = time.Minute

var (
	stuckRatioMu   sync.Mutex
	stuckRatioAt   time.Time
	stuckRatioLast float64

	_ = promauto.NewGaugeFunc(prometheus.GaugeOpts{
		Name: "mindforge_stuck_resolved_ratio",
		Help: "Share of points that ever went wrong and are now fixed or mastered, of those plus the ones still stuck.",
	}, stuckResolvedRatio)
)

func stuckResolvedRatio() float64 {
	stuckRatioMu.Lock()
	defer stuckRatioMu.Unlock()
	pool := currentPool.Load()
	if pool == nil || time.Since(stuckRatioAt) < stuckRatioTTL {
		return stuckRatioLast
	}
	stuckRatioAt = time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var resolved, stuck int64
	err := pool.QueryRow(ctx,
		`SELECT count(*) FILTER (WHERE status IN ('fixed', 'mastered') AND misses > 0),
		        count(*) FILTER (WHERE status = 'stuck')
		   FROM user_concept_state`).Scan(&resolved, &stuck)
	if err != nil || resolved+stuck == 0 {
		return stuckRatioLast
	}
	stuckRatioLast = float64(resolved) / float64(resolved+stuck)
	return stuckRatioLast
}
