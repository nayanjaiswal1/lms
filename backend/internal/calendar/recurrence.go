package calendar

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

type RRule struct {
	Freq     string
	Interval int
	Count    int
	Until    *time.Time
}

func ParseRRule(rule string) (RRule, error) {
	r := RRule{Interval: 1}
	rule = strings.TrimSpace(rule)
	if rule == "" {
		return RRule{}, fmt.Errorf("calendar: empty recurrence rule")
	}

	sawFreq := false
	for _, part := range strings.Split(rule, ";") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		kv := strings.SplitN(part, "=", 2)
		if len(kv) != 2 {
			return RRule{}, fmt.Errorf("calendar: invalid recurrence segment %q", part)
		}
		key, val := strings.ToUpper(strings.TrimSpace(kv[0])), strings.TrimSpace(kv[1])

		switch key {
		case "FREQ":
			val = strings.ToUpper(val)
			if val != "DAILY" && val != "WEEKLY" {
				return RRule{}, fmt.Errorf("calendar: unsupported FREQ %q (only DAILY, WEEKLY are supported)", val)
			}
			r.Freq = val
			sawFreq = true
		case "INTERVAL":
			n, err := strconv.Atoi(val)
			if err != nil || n <= 0 {
				return RRule{}, fmt.Errorf("calendar: invalid INTERVAL %q", val)
			}
			r.Interval = n
		case "COUNT":
			n, err := strconv.Atoi(val)
			if err != nil || n <= 0 {
				return RRule{}, fmt.Errorf("calendar: invalid COUNT %q", val)
			}
			r.Count = n
		case "UNTIL":
			t, err := parseRRuleTime(val)
			if err != nil {
				return RRule{}, fmt.Errorf("calendar: invalid UNTIL %q: %w", val, err)
			}
			r.Until = &t
		default:
			return RRule{}, fmt.Errorf("calendar: unsupported recurrence field %q (only FREQ, INTERVAL, COUNT, UNTIL are supported)", key)
		}
	}
	if !sawFreq {
		return RRule{}, fmt.Errorf("calendar: recurrence rule missing FREQ")
	}
	if r.Count > 0 && r.Until != nil {
		r.Count = 0
	}
	return r, nil
}

func parseRRuleTime(val string) (time.Time, error) {
	if t, err := time.Parse("20060102T150405Z", val); err == nil {
		return t, nil
	}
	if t, err := time.Parse("20060102", val); err == nil {
		return t, nil
	}
	return time.Parse(time.RFC3339, val)
}

const maxOccurrenceScan = 400

func occurrenceIndexAtOrAfter(start time.Time, stepDays int, from time.Time) int {
	if !from.After(start) {
		return 0
	}
	elapsedDays := from.Sub(start).Hours() / 24
	idx := int(elapsedDays / float64(stepDays))
	if idx < 0 {
		idx = 0
	}
	for start.AddDate(0, 0, idx*stepDays).Before(from) {
		idx++
	}
	for idx > 0 && !start.AddDate(0, 0, (idx-1)*stepDays).Before(from) {
		idx--
	}
	return idx
}

func ExpandOccurrences(base Event, from, to time.Time) ([]Event, error) {
	if base.RecurrenceRule == nil || strings.TrimSpace(*base.RecurrenceRule) == "" {
		return nil, fmt.Errorf("calendar: ExpandOccurrences requires a recurrence rule")
	}
	rule, err := ParseRRule(*base.RecurrenceRule)
	if err != nil {
		return nil, fmt.Errorf("calendar.ExpandOccurrences: %w", err)
	}

	var stepDays int
	switch rule.Freq {
	case "DAILY":
		stepDays = rule.Interval
	case "WEEKLY":
		stepDays = 7 * rule.Interval
	}

	var duration time.Duration
	if base.EndsAt != nil {
		duration = base.EndsAt.Sub(base.StartsAt)
	}

	excluded := make(map[int64]struct{}, len(base.ExcludedOccurrences))
	for _, ex := range base.ExcludedOccurrences {
		excluded[ex.UTC().Unix()] = struct{}{}
	}

	startIdx := occurrenceIndexAtOrAfter(base.StartsAt, stepDays, from)
	if rule.Count > 0 && startIdx >= rule.Count {
		return nil, nil
	}

	var out []Event
	cur := base.StartsAt.AddDate(0, 0, startIdx*stepDays)
	for i := startIdx; i < startIdx+maxOccurrenceScan; i++ {
		if rule.Count > 0 && i >= rule.Count {
			break
		}
		if rule.Until != nil && cur.After(*rule.Until) {
			break
		}
		if cur.After(to) {
			break
		}
		if _, skip := excluded[cur.UTC().Unix()]; !skip {
			occ := base
			occ.StartsAt = cur
			if base.EndsAt != nil {
				end := cur.Add(duration)
				occ.EndsAt = &end
			}
			out = append(out, occ)
		}
		cur = cur.AddDate(0, 0, stepDays)
	}
	return out, nil
}
