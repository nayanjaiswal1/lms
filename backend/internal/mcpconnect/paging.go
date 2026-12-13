package mcpconnect

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

const (
	argLimit  = "limit"
	argOffset = "offset"
)

type listPage[T any] struct {
	Items      []T  `json:"items"`
	NextOffset *int `json:"next_offset,omitempty"`
}

func withPaging(props map[string]any, def, maxLimit int) map[string]any {
	props[argLimit] = map[string]any{"type": "integer", "minimum": 1, "maximum": maxLimit, "description": fmt.Sprintf("Rows per page, 1-%d, default %d.", maxLimit, def)}
	props[argOffset] = map[string]any{"type": "integer", "minimum": 0, "description": "Rows to skip; pass the next_offset of the previous page."}
	return props
}

func pageArgs(args map[string]any, def, maxLimit int) (limit, offset int, err error) {
	if limit, err = wholeArg(args, argLimit, def); err != nil {
		return 0, 0, err
	}
	if limit < 1 || limit > maxLimit {
		return 0, 0, fmt.Errorf("%s must be 1-%d", argLimit, maxLimit)
	}
	if offset, err = wholeArg(args, argOffset, 0); err != nil {
		return 0, 0, err
	}
	if offset < 0 {
		return 0, 0, fmt.Errorf("%s must be 0 or more", argOffset)
	}
	return limit, offset, nil
}

func wholeArg(args map[string]any, key string, def int) (int, error) {
	v, ok := args[key]
	if !ok || v == nil {
		return def, nil
	}
	var n float64
	switch x := v.(type) {
	case float64:
		n = x
	case int:
		n = float64(x)
	case string:
		parsed, err := strconv.Atoi(strings.TrimSpace(x))
		if err != nil {
			return 0, fmt.Errorf("%s must be a whole number", key)
		}
		n = float64(parsed)
	default:
		return 0, fmt.Errorf("%s must be a whole number", key)
	}
	if n != math.Trunc(n) || math.Abs(n) > math.MaxInt32 {
		return 0, fmt.Errorf("%s must be a whole number", key)
	}
	return int(n), nil
}

func nextOffset(offset, limit, total int) *int {
	if offset+limit >= total {
		return nil
	}
	n := offset + limit
	return &n
}

func pageOf[T any](rows []T, limit, offset int) listPage[T] {
	if len(rows) > limit {
		n := offset + limit
		return listPage[T]{Items: rows[:limit], NextOffset: &n}
	}
	return listPage[T]{Items: rows}
}
