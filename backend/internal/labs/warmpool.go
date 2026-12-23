package labs

import (
	"container/heap"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"sort"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	warmPoolActiveWindow = 15 * time.Minute

	warmPoolStartsWindow = 60 * time.Minute

	warmPoolScheduleHorizon = 60 * time.Minute

	warmPoolStuckAfter = 10 * time.Minute

	warmReadyMaxAge = 6 * time.Hour

	warmPoolHeartbeat = 15 * time.Minute

	warmPoolDecisionRetention = 14 * 24 * time.Hour

	warmPoolColdStartWindow = "14 days"
)

const (
	WarmupSourceMeasured  = "measured"
	WarmupSourceColdStart = "cold_start"
	WarmupSourceDefault   = "default"
)

func startBudget(globalMax int) int {
	b := globalMax / 10
	if b < 3 {
		return 3
	}
	return b
}

type WarmPoolOverride struct {
	Mode string

	Size int
}

type WarmPoolPlanner struct {
	repo      *Repo
	runtime   ContainerRuntime
	globalMax int
	overrides map[string]WarmPoolOverride
}

func NewWarmPoolPlanner(pool *pgxpool.Pool, runtime ContainerRuntime, globalMax int, overrides map[string]WarmPoolOverride) *WarmPoolPlanner {
	if overrides == nil {
		overrides = map[string]WarmPoolOverride{}
	}
	return &WarmPoolPlanner{repo: NewRepo(pool), runtime: runtime, globalMax: globalMax, overrides: overrides}
}

type warmPoolInputs struct {
	PlatformActive15m  int     `json:"platform_active_15m"`
	EnrolledActive     int     `json:"enrolled_active"`
	RecentStarts60m    int     `json:"recent_starts_60m"`
	HistExpectedStarts float64 `json:"hist_expected_starts"`
	ScheduledStarts60m int     `json:"scheduled_starts_60m"`
	WarmupSeconds      float64 `json:"warmup_seconds"`
	WarmupSamples      int64   `json:"warmup_samples"`
	WarmupSource       string  `json:"warmup_source"`
	Ready              int     `json:"ready"`
	Warming            int     `json:"warming"`
	MaxSize            int     `json:"max_size"`
	GlobalCap          int     `json:"global_cap"`
	Mode               string  `json:"mode"`
}

type warmPoolPlan struct {
	img    WarmPoolImage
	inputs warmPoolInputs
	target int
	reason string
}

func (p *WarmPoolPlanner) Tick(ctx context.Context) error {
	if err := p.retireStale(ctx); err != nil {
		slog.Error("labs.WarmPoolPlanner: retire stale", "error", err)
	}
	if err := p.repo.PruneWarmPoolDecisions(ctx, warmPoolDecisionRetention); err != nil {
		slog.Error("labs.WarmPoolPlanner: prune decisions", "error", err)
	}

	allImages, err := p.repo.ListWarmPoolImages(ctx)
	if err != nil {
		return fmt.Errorf("labs.WarmPoolPlanner.Tick: %w", err)
	}

	images := make([]WarmPoolImage, 0, len(allImages))
	for _, img := range allImages {
		if p.runtime.Classify(img.Image).SkipPreWarm {
			continue
		}
		images = append(images, img)
	}
	if len(images) == 0 {
		return nil
	}

	platformActive, err := p.repo.CountPlatformActiveUsers(ctx, warmPoolActiveWindow)
	if err != nil {
		return fmt.Errorf("labs.WarmPoolPlanner.Tick: %w", err)
	}
	starts, err := p.repo.CountRecentStartsByImage(ctx, warmPoolStartsWindow)
	if err != nil {
		return fmt.Errorf("labs.WarmPoolPlanner.Tick: %w", err)
	}
	enrolled, err := p.repo.CountEnrolledActiveByImage(ctx, warmPoolActiveWindow)
	if err != nil {
		return fmt.Errorf("labs.WarmPoolPlanner.Tick: %w", err)
	}
	hist, err := p.repo.HistExpectedStartsByImage(ctx)
	if err != nil {
		return fmt.Errorf("labs.WarmPoolPlanner.Tick: %w", err)
	}
	scheduled, err := p.repo.CountScheduledStartsByImage(ctx, warmPoolScheduleHorizon)
	if err != nil {
		return fmt.Errorf("labs.WarmPoolPlanner.Tick: %w", err)
	}
	lastDecisions, err := p.repo.LatestWarmPoolDecisions(ctx)
	if err != nil {
		return fmt.Errorf("labs.WarmPoolPlanner.Tick: %w", err)
	}

	plans := make([]warmPoolPlan, 0, len(images))
	for _, img := range images {
		override := p.overrides[img.Image]
		warmup, warmupSource := warmupEstimate(img)
		in := warmPoolInputs{
			PlatformActive15m:  platformActive,
			EnrolledActive:     enrolled[img.Image],
			RecentStarts60m:    starts[img.Image],
			HistExpectedStarts: hist[img.Image],
			ScheduledStarts60m: scheduled[img.Image],
			WarmupSeconds:      warmup,
			WarmupSamples:      img.WarmupSamples,
			WarmupSource:       warmupSource,
			Ready:              img.Ready,
			Warming:            img.Warming,
			MaxSize:            effectiveMaxSize(override),
			GlobalCap:          p.globalMax,
			Mode:               effectiveMode(override),
		}
		target, reason := computeWarmTarget(override, in)
		plans = append(plans, warmPoolPlan{img: img, inputs: in, target: target, reason: reason})
	}

	applyGlobalCap(plans, p.globalMax)

	for i := range plans {
		p.recordDecision(ctx, &plans[i], lastDecisions)
	}

	p.converge(ctx, plans)
	return nil
}

func warmupEstimate(img WarmPoolImage) (float64, string) {
	if img.WarmupSamples > 0 && img.WarmupSeconds > 0 {
		return img.WarmupSeconds, WarmupSourceMeasured
	}
	if img.ColdStartSamples > 0 && img.ColdStartSeconds > 0 {
		return img.ColdStartSeconds, WarmupSourceColdStart
	}
	return WarmPoolDefaultWarmupSeconds, WarmupSourceDefault
}

func effectiveMode(o WarmPoolOverride) string {
	if o.Mode == "" {
		return WarmPoolModeAuto
	}
	return o.Mode
}

func effectiveMaxSize(o WarmPoolOverride) int {
	if o.Size > 0 {
		return o.Size
	}
	return WarmPoolDefaultMaxSize
}

func computeWarmTarget(override WarmPoolOverride, in warmPoolInputs) (int, string) {
	clamp := func(v int) int {
		if v < 0 {
			return 0
		}
		if v > in.MaxSize {
			return in.MaxSize
		}
		return v
	}

	switch effectiveMode(override) {
	case WarmPoolModeOff:
		return 0, "mode=off: pre-warming disabled by operator (LABS_WARM_POOL_OVERRIDES)"
	case WarmPoolModeFixed:
		t := clamp(override.Size)
		return t, fmt.Sprintf("mode=fixed: operator pinned pool at %d (LABS_WARM_POOL_OVERRIDES)", t)
	}

	if in.PlatformActive15m == 0 {
		return 0, "auto: 0 users active on the platform in the last 15m → scale to zero"
	}

	lambdaNow := float64(in.RecentStarts60m) / warmPoolStartsWindow.Seconds()
	lambdaHist := in.HistExpectedStarts / warmPoolStartsWindow.Seconds()
	lambda, source := lambdaNow, fmt.Sprintf("%d starts in last 60m", in.RecentStarts60m)
	if lambdaHist > lambda {
		lambda, source = lambdaHist, fmt.Sprintf("history predicts ~%.1f starts this hour (4-week same-hour avg)", in.HistExpectedStarts)
	}

	expected := lambda * in.WarmupSeconds * WarmPoolSafetyFactor
	target := 0
	dominant := ""
	if expected >= WarmPoolMinExpectedArrivals {
		target = int(math.Ceil(expected))
		dominant = fmt.Sprintf("%s; start time %.0fs (%s) → λ×W×%.0f = %.2f → %d",
			source, in.WarmupSeconds, in.WarmupSource, WarmPoolSafetyFactor, expected, target)
	}

	if fromSched := min(in.ScheduledStarts60m, in.MaxSize); fromSched > target {
		target = fromSched

		dominant = fmt.Sprintf("schedule: %d students due within 60m", in.ScheduledStarts60m)
	}

	if target == 0 {
		return 0, fmt.Sprintf(
			"auto: demand below the warming threshold (%s, start time %.0fs (%s) → expected %.2f arrivals per warmup window, need %.2f) → scale to zero",
			source, in.WarmupSeconds, in.WarmupSource, expected, WarmPoolMinExpectedArrivals)
	}

	if in.RecentStarts60m == 0 && in.ScheduledStarts60m == 0 && in.EnrolledActive == 0 && target > 1 {
		return 1, fmt.Sprintf("auto: only history predicts demand (~%.1f starts) but no enrolled user is active → hedge with 1", in.HistExpectedStarts)
	}

	t := clamp(target)
	reason := fmt.Sprintf("auto: %s; %d enrolled users active, %d on platform", dominant, in.EnrolledActive, in.PlatformActive15m)
	if t < target {
		reason += fmt.Sprintf(" (capped at max_size %d)", in.MaxSize)
	}
	return t, reason
}

type warmPoolCapHeap struct {
	idx   []int
	plans []warmPoolPlan
}

func (h warmPoolCapHeap) Len() int { return len(h.idx) }
func (h warmPoolCapHeap) Less(a, b int) bool {
	return h.plans[h.idx[a]].target > h.plans[h.idx[b]].target
}
func (h warmPoolCapHeap) Swap(a, b int) { h.idx[a], h.idx[b] = h.idx[b], h.idx[a] }
func (h *warmPoolCapHeap) Push(x any)   { h.idx = append(h.idx, x.(int)) }
func (h *warmPoolCapHeap) Pop() any {
	old := h.idx
	n := len(old)
	v := old[n-1]
	h.idx = old[:n-1]
	return v
}

func applyGlobalCap(plans []warmPoolPlan, globalMax int) {
	sum := 0
	for _, pl := range plans {
		sum += pl.target
	}
	if globalMax <= 0 || sum <= globalMax {
		return
	}

	h := &warmPoolCapHeap{plans: plans}
	for i := range plans {
		if plans[i].target > 0 {
			h.idx = append(h.idx, i)
		}
	}
	heap.Init(h)

	for sum > globalMax && h.Len() > 0 {
		i := heap.Pop(h).(int)
		plans[i].target--
		plans[i].reason += fmt.Sprintf(" (−1 by global cap %d)", globalMax)
		sum--
		if plans[i].target > 0 {
			heap.Push(h, i)
		}
	}
}

func skipDecisionWrite(target, prevTarget int, hasPrev bool, prevDecidedAt time.Time) bool {
	if hasPrev && prevTarget == target && time.Since(prevDecidedAt) < warmPoolHeartbeat {
		return true
	}
	return target == 0 && prevTarget == 0
}

func (p *WarmPoolPlanner) recordDecision(ctx context.Context, pl *warmPoolPlan, last map[string]WarmPoolDecision) {
	prev, hasPrev := last[pl.img.Image]
	prevTarget := 0
	if hasPrev {
		prevTarget = prev.Target
	}
	if skipDecisionWrite(pl.target, prevTarget, hasPrev, prev.DecidedAt) {
		return
	}
	inputsJSON, err := json.Marshal(pl.inputs)
	if err != nil {
		slog.Error("labs.WarmPoolPlanner: marshal inputs", "image", pl.img.Image, "error", err)
		return
	}
	if err := p.repo.InsertWarmPoolDecision(ctx, WarmPoolDecision{
		Image:          pl.img.Image,
		Mode:           pl.inputs.Mode,
		Target:         pl.target,
		PreviousTarget: prevTarget,
		Inputs:         inputsJSON,
		Reason:         pl.reason,
	}); err != nil {
		slog.Error("labs.WarmPoolPlanner: record decision", "image", pl.img.Image, "error", err)
	}
}

func scaleUpOrder(plans []warmPoolPlan) []int {
	deficit := func(i int) int {
		return plans[i].target - (plans[i].img.Ready + plans[i].img.Warming)
	}
	idx := make([]int, 0, len(plans))
	for i := range plans {
		if deficit(i) > 0 {
			idx = append(idx, i)
		}
	}
	sort.SliceStable(idx, func(a, b int) bool { return deficit(idx[a]) > deficit(idx[b]) })
	return idx
}

func (p *WarmPoolPlanner) converge(ctx context.Context, plans []warmPoolPlan) {
	budget := startBudget(p.globalMax)
	var wg sync.WaitGroup

	for i := range plans {
		pl := &plans[i]
		if pl.img.Ready <= pl.target {
			continue
		}
		excess, err := p.repo.ListExcessReadyWarmContainers(ctx, pl.img.Image, pl.img.Ready-pl.target)
		if err != nil {
			slog.Error("labs.WarmPoolPlanner: list excess", "image", pl.img.Image, "error", err)
			continue
		}
		for _, e := range excess {
			containerID, deleted, err := p.repo.DeleteReadyWarmContainer(ctx, e.ID)
			if err != nil {
				slog.Error("labs.WarmPoolPlanner: delete excess row", "warm_id", e.ID, "error", err)
				continue
			}
			if !deleted {
				continue
			}
			if containerID != nil {
				if err := p.runtime.Kill(ctx, *containerID); err != nil {
					slog.Error("labs.WarmPoolPlanner: kill excess", "container", *containerID, "error", err)
				}
			}
		}
	}

	for _, i := range scaleUpOrder(plans) {
		pl := &plans[i]
		have := pl.img.Ready + pl.img.Warming
		for have < pl.target && budget > 0 {
			have++
			budget--
			warmID, err := p.repo.InsertWarmContainer(ctx, pl.img.Image)
			if err != nil {
				slog.Error("labs.WarmPoolPlanner: insert warming row", "image", pl.img.Image, "error", err)
				continue
			}
			wg.Add(1)
			go func(warmID, image string) {
				defer wg.Done()
				p.startWarmContainer(warmID, image)
			}(warmID, pl.img.Image)
		}
	}
	wg.Wait()
}

func (p *WarmPoolPlanner) startWarmContainer(warmID, image string) {
	ctx, cancel := context.WithTimeout(context.Background(), ProvisionTimeoutSeconds*time.Second)
	defer cancel()

	drop := func() {
		if err := p.repo.DeleteWarmContainer(context.Background(), warmID); err != nil {
			slog.Error("labs.WarmPoolPlanner: delete failed warming row", "warm_id", warmID, "error", err)
		}
	}

	started := time.Now()
	cid, host, err := p.runtime.StartWarm(ctx, warmID, image)
	if err != nil {
		slog.Error("labs.WarmPoolPlanner: start warm", "image", image, "warm_id", warmID, "error", err)
		drop()
		return
	}

	if _, err := WaitContainerReady(ctx, p.runtime, cid); err != nil {
		slog.Error("labs.WarmPoolPlanner: warm container never became ready", "image", image, "warm_id", warmID, "error", err)
		_ = p.runtime.Kill(context.Background(), cid)
		drop()
		return
	}

	if err := p.repo.RecordWarmupSample(context.Background(), image, time.Since(started).Seconds()); err != nil {
		slog.Error("labs.WarmPoolPlanner: record warmup sample", "image", image, "error", err)
	}

	if err := p.repo.MarkWarmContainerReady(context.Background(), warmID, cid, host); err != nil {
		slog.Error("labs.WarmPoolPlanner: mark ready", "warm_id", warmID, "error", err)
		_ = p.runtime.Kill(context.Background(), cid)
		drop()
	}
}

func (p *WarmPoolPlanner) retireStale(ctx context.Context) error {
	stale, err := p.repo.ListStaleWarmContainers(ctx, warmPoolStuckAfter)
	if err != nil {
		return fmt.Errorf("labs.retireStale: %w", err)
	}
	for _, s := range stale {
		if s.Kill && s.ContainerID != nil {
			if err := p.runtime.Kill(ctx, *s.ContainerID); err != nil {
				slog.Error("labs.WarmPoolPlanner: kill stale", "container", *s.ContainerID, "error", err)
			}
		}
		if err := p.repo.DeleteWarmContainer(ctx, s.ID); err != nil {
			slog.Error("labs.WarmPoolPlanner: delete stale row", "warm_id", s.ID, "error", err)
		}
	}
	return nil
}
