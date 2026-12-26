package sessions

import (
	"fmt"
	"sort"
	"time"
)

type timeRange struct {
	Start time.Time
	End   time.Time
}

func (r timeRange) overlaps(o timeRange) bool {
	return r.Start.Before(o.End) && o.Start.Before(r.End)
}

const maxSlotWindow = 62 * 24 * time.Hour

func ExpandSlots(rules []AvailabilityRule, exceptions []AvailabilityException, busy []timeRange, from, to, now time.Time, cfg Config) ([]Slot, error) {
	if !to.After(from) {
		return nil, fmt.Errorf("%w: to must be after from", ErrInvalid)
	}
	if to.Sub(from) > maxSlotWindow {
		return nil, fmt.Errorf("%w: slot range cannot exceed %d days", ErrInvalid, int(maxSlotWindow.Hours()/24))
	}

	earliest := now.Add(time.Duration(cfg.MinNoticeHours) * time.Hour)
	latest := now.AddDate(0, 0, cfg.BookingHorizonDays)

	var blocked []timeRange
	var open []struct {
		timeRange
		slotMinutes int
	}

	addOpen := func(r timeRange, slotMinutes int) {
		open = append(open, struct {
			timeRange
			slotMinutes int
		}{r, slotMinutes})
	}

	for _, exc := range exceptions {
		loc, err := time.LoadLocation(exc.Timezone)
		if err != nil {
			continue
		}
		day, err := time.ParseInLocation("2006-01-02", exc.OnDate, loc)
		if err != nil {
			continue
		}
		y, m, d := day.Date()

		startMin, endMin := 0, 1440
		if exc.StartMinute != nil && exc.EndMinute != nil {
			startMin, endMin = *exc.StartMinute, *exc.EndMinute
		}
		window := timeRange{
			Start: time.Date(y, m, d, 0, startMin, 0, 0, loc),
			End:   time.Date(y, m, d, 0, endMin, 0, 0, loc),
		}
		if exc.IsBlocked {
			blocked = append(blocked, window)
			continue
		}
		addOpen(window, exc.SlotMinutes)
	}

	for _, rule := range rules {
		if !rule.Active {
			continue
		}
		loc, err := time.LoadLocation(rule.Timezone)
		if err != nil {
			continue
		}
		cursor := from.In(loc).AddDate(0, 0, -1)
		end := to.In(loc).AddDate(0, 0, 1)
		for ; !cursor.After(end); cursor = cursor.AddDate(0, 0, 1) {
			if int(cursor.Weekday()) != rule.Weekday {
				continue
			}
			y, m, d := cursor.Date()
			addOpen(timeRange{
				Start: time.Date(y, m, d, 0, rule.StartMinute, 0, 0, loc),
				End:   time.Date(y, m, d, 0, rule.EndMinute, 0, 0, loc),
			}, rule.SlotMinutes)
		}
	}

	seen := make(map[[2]int64]int)
	out := []Slot{}
	for _, w := range open {
		if w.slotMinutes <= 0 {
			continue
		}
		step := time.Duration(w.slotMinutes) * time.Minute
		for slotStart := w.Start; !slotStart.Add(step).After(w.End); slotStart = slotStart.Add(step) {
			slot := timeRange{Start: slotStart, End: slotStart.Add(step)}

			if slot.Start.Before(from) || slot.End.After(to) {
				continue
			}
			if slot.Start.Before(earliest) || slot.Start.After(latest) {
				continue
			}
			if anyOverlap(blocked, slot) {
				continue
			}

			key := [2]int64{slot.Start.Unix(), slot.End.Unix()}
			taken := anyOverlap(busy, slot)
			if idx, dup := seen[key]; dup {
				if taken {
					out[idx].Taken = true
				}
				continue
			}
			seen[key] = len(out)
			out = append(out, Slot{StartsAt: slot.Start.UTC(), EndsAt: slot.End.UTC(), Taken: taken})
		}
	}

	sort.Slice(out, func(i, j int) bool { return out[i].StartsAt.Before(out[j].StartsAt) })
	return out, nil
}

func anyOverlap(ranges []timeRange, r timeRange) bool {
	for _, other := range ranges {
		if other.overlaps(r) {
			return true
		}
	}
	return false
}

func validateRule(r AvailabilityRule) error {
	if r.Weekday < 0 || r.Weekday > 6 {
		return fmt.Errorf("%w: weekday must be 0 (Sunday) through 6 (Saturday)", ErrInvalid)
	}
	if r.StartMinute < 0 || r.EndMinute > 1440 || r.EndMinute <= r.StartMinute {
		return fmt.Errorf("%w: the window must start at or after 00:00, end by 24:00, and end after it starts", ErrInvalid)
	}
	if r.SlotMinutes < 5 || r.SlotMinutes > 480 {
		return fmt.Errorf("%w: slot length must be between 5 and 480 minutes", ErrInvalid)
	}
	if r.EndMinute-r.StartMinute < r.SlotMinutes {
		return fmt.Errorf("%w: the window is shorter than one %d-minute slot", ErrInvalid, r.SlotMinutes)
	}
	if _, err := time.LoadLocation(r.Timezone); err != nil {
		return fmt.Errorf("%w: %q is not a known timezone", ErrInvalid, r.Timezone)
	}
	return nil
}

func validateException(e AvailabilityException, now time.Time) error {
	day, err := time.Parse(time.DateOnly, e.OnDate)
	if err != nil {
		return fmt.Errorf("%w: on_date must be a YYYY-MM-DD date", ErrInvalid)
	}
	if (e.StartMinute == nil) != (e.EndMinute == nil) {
		return fmt.Errorf("%w: set both start_minute and end_minute, or neither", ErrInvalid)
	}
	if e.StartMinute != nil {
		if *e.StartMinute < 0 || *e.EndMinute > 1440 || *e.EndMinute <= *e.StartMinute {
			return fmt.Errorf("%w: the window must start at or after 00:00, end by 24:00, and end after it starts", ErrInvalid)
		}
	} else if !e.IsBlocked {
		return fmt.Errorf("%w: an availability opening needs a start and end time", ErrInvalid)
	}
	if e.SlotMinutes < 5 || e.SlotMinutes > 480 {
		return fmt.Errorf("%w: slot length must be between 5 and 480 minutes", ErrInvalid)
	}
	loc, err := time.LoadLocation(e.Timezone)
	if err != nil {
		return fmt.Errorf("%w: %q is not a known timezone", ErrInvalid, e.Timezone)
	}
	if day.Format(time.DateOnly) < now.In(loc).Format(time.DateOnly) {
		return fmt.Errorf("%w: pick today or a later date", ErrInvalid)
	}
	return nil
}
