package labs

import (
	"fmt"
	"strconv"
	"strings"
)

func ParseWarmPoolOverrides(raw string) (map[string]WarmPoolOverride, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	out := map[string]WarmPoolOverride{}
	for _, entry := range strings.Split(raw, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		image, spec, found := strings.Cut(entry, "=")
		image, spec = strings.TrimSpace(image), strings.TrimSpace(spec)
		if !found || image == "" || spec == "" {
			return nil, fmt.Errorf("labs.ParseWarmPoolOverrides: entry %q is not image=mode[:size]", entry)
		}

		mode, sizeStr, hasSize := strings.Cut(spec, ":")
		override := WarmPoolOverride{Mode: strings.TrimSpace(mode)}
		switch override.Mode {
		case WarmPoolModeAuto, WarmPoolModeFixed, WarmPoolModeOff:
		default:
			return nil, fmt.Errorf("labs.ParseWarmPoolOverrides: entry %q has mode %q, want one of %s/%s/%s",
				entry, override.Mode, WarmPoolModeAuto, WarmPoolModeFixed, WarmPoolModeOff)
		}

		if hasSize {
			size, err := strconv.Atoi(strings.TrimSpace(sizeStr))
			if err != nil {
				return nil, fmt.Errorf("labs.ParseWarmPoolOverrides: entry %q has non-numeric size %q", entry, sizeStr)
			}
			if size < 0 || size > WarmPoolMaxOverrideSize {
				return nil, fmt.Errorf("labs.ParseWarmPoolOverrides: entry %q size %d out of range 0..%d", entry, size, WarmPoolMaxOverrideSize)
			}
			override.Size = size
		}

		if override.Mode == WarmPoolModeFixed && !hasSize {
			return nil, fmt.Errorf("labs.ParseWarmPoolOverrides: entry %q uses mode fixed without a size (use %s=off to disable warming)", entry, image)
		}

		out[image] = override
	}
	return out, nil
}
