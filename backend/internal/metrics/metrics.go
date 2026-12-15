package metrics

import (
	"context"
	"strconv"
	"sync"
	"time"

	kitmetrics "github.com/nayanjaiswal1/kit/metrics"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var App = kitmetrics.New("mindforge", prometheus.DefaultRegisterer)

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

	codeRunCacheTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "mindforge_code_run_cache_total",
		Help: "Practice code runs by cache result: hit, miss, or skip (not cacheable).",
	}, []string{"result"})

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

func CodeRunCache(result string) { codeRunCacheTotal.WithLabelValues(result).Inc() }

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
	pool := App.Pool()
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
