package notifications

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"
)

const (
	ChannelEmail = "email"
	ChannelPush  = "push"

	CategoryAssignments = "assignments"
	CategoryPaths       = "paths"
	CategoryWorkspace   = "workspace"
	CategoryLabs        = "labs"
	CategoryContent     = "content"
	CategoryOps         = "ops"
	CategoryOther       = "other"

	PrefQuietStart = "quiet_start"
	PrefQuietEnd   = "quiet_end"
)

var Categories = []string{
	CategoryAssignments, CategoryPaths, CategoryWorkspace, CategoryLabs, CategoryContent, CategoryOps, CategoryOther,
}

var Channels = []string{ChannelEmail, ChannelPush}

var categoryPrefixes = []struct{ prefix, category string }{
	{"assignment_", CategoryAssignments},
	{"path_", CategoryPaths},
	{"workspace", CategoryWorkspace},
	{"gitlab.", CategoryWorkspace},
	{"lab_", CategoryLabs},
	{"content.", CategoryContent},
	{"ops.", CategoryOps},
}

var ErrInvalidPrefs = errors.New("notifications: invalid preferences")

func Category(notifType string) string {
	for _, p := range categoryPrefixes {
		if strings.HasPrefix(notifType, p.prefix) {
			return p.category
		}
	}
	return CategoryOther
}

func PrefKey(channel, category string) string { return channel + "." + category }

type Prefs map[string]any

func (p Prefs) Enabled(channel, category string) bool {
	v, ok := p[PrefKey(channel, category)].(bool)
	return !ok || v
}

func (p Prefs) QuietHours() (start, end int, ok bool) {
	s, okS := hourValue(p[PrefQuietStart])
	e, okE := hourValue(p[PrefQuietEnd])
	if !okS || !okE || s == e {
		return 0, 0, false
	}
	return s, e, true
}

func hourValue(v any) (int, bool) {
	f, ok := v.(float64)
	if !ok || f != math.Trunc(f) || f < 0 || f > 23 {
		return 0, false
	}
	return int(f), true
}

func ValidatePrefs(p map[string]any) error {
	for key, v := range p {
		switch key {
		case PrefQuietStart, PrefQuietEnd:
			if v == nil {
				continue
			}
			if _, ok := hourValue(v); !ok {
				return fmt.Errorf("%s must be a whole hour from 0 to 23: %w", key, ErrInvalidPrefs)
			}
		default:
			channel, category, found := strings.Cut(key, ".")
			if !found || !slices.Contains(Channels, channel) {
				continue
			}
			if !slices.Contains(Categories, category) {
				return fmt.Errorf("%s is not a notification category: %w", key, ErrInvalidPrefs)
			}
			if _, ok := v.(bool); !ok {
				return fmt.Errorf("%s must be true or false: %w", key, ErrInvalidPrefs)
			}
		}
	}
	return nil
}

func QuietUntil(now time.Time, loc *time.Location, start, end int) (time.Time, bool) {
	if start == end {
		return time.Time{}, false
	}
	local := now.In(loc)
	h := local.Hour()
	inside := h >= start && h < end
	if start > end {
		inside = h >= start || h < end
	}
	if !inside {
		return time.Time{}, false
	}
	until := time.Date(local.Year(), local.Month(), local.Day(), end, 0, 0, 0, loc)
	if !until.After(local) {
		until = time.Date(local.Year(), local.Month(), local.Day()+1, end, 0, 0, 0, loc)
	}
	return until, true
}
