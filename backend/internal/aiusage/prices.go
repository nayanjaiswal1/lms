// Package aiusage records every LLM call (org, user, model, feature, tokens,
// estimated cost, latency, outcome), enforces the optional per-org monthly
// budget, rolls usage up to daily rows, and serves the /platform/ai-usage
// reports. It implements ai.UsageSink.
package aiusage

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
)

// Price is a model's list price in USD per million tokens.
type Price struct {
	Input  float64 `json:"input"`
	Output float64 `json:"output"`
}

// Prices maps a model-name prefix to its Price; the longest matching prefix
// wins, so "claude-sonnet-4-6" also prices "claude-sonnet-4-6-20250929".
type Prices struct {
	byPrefix map[string]Price
	fallback Price
}

// ParsePrices reads the LLM_PRICES JSON object. Models it does not list cost
// fallback. An empty raw string means every model costs fallback.
func ParsePrices(raw string, fallback Price) (Prices, error) {
	p := Prices{byPrefix: map[string]Price{}, fallback: fallback}
	if strings.TrimSpace(raw) == "" {
		return p, nil
	}
	if err := json.Unmarshal([]byte(raw), &p.byPrefix); err != nil {
		return Prices{}, fmt.Errorf("aiusage: LLM_PRICES must be a JSON object of model -> {input, output}: %w", err)
	}
	for model, pr := range p.byPrefix {
		if model == "" || pr.Input < 0 || pr.Output < 0 {
			return Prices{}, fmt.Errorf("aiusage: LLM_PRICES entry %q needs a name and non-negative prices", model)
		}
	}
	return p, nil
}

// CostMicros estimates the cost of one call in USD micro-dollars: tokens times
// USD per million tokens is exactly micro-dollars.
func (p Prices) CostMicros(model string, inputTokens, outputTokens int) int64 {
	pr, best := p.fallback, -1
	for prefix, c := range p.byPrefix {
		if len(prefix) > best && strings.HasPrefix(model, prefix) {
			pr, best = c, len(prefix)
		}
	}
	return int64(math.Round(float64(inputTokens)*pr.Input + float64(outputTokens)*pr.Output))
}
