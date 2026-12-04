package aiusage

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
)

type Price struct {
	Input  float64 `json:"input"`
	Output float64 `json:"output"`
}

type Prices struct {
	byPrefix map[string]Price
	fallback Price
}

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

func (p Prices) CostMicros(model string, inputTokens, outputTokens int) int64 {
	pr, best := p.fallback, -1
	for prefix, c := range p.byPrefix {
		if len(prefix) > best && strings.HasPrefix(model, prefix) {
			pr, best = c, len(prefix)
		}
	}
	return int64(math.Round(float64(inputTokens)*pr.Input + float64(outputTokens)*pr.Output))
}
