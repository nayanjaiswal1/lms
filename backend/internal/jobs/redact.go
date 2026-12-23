package jobs

import (
	"encoding/json"
	"regexp"
	"strings"
)

const redactedValue = "[redacted]"

var emailPattern = regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`)

func redactError(s *string) *string {
	if s == nil {
		return nil
	}
	out := emailPattern.ReplaceAllString(*s, redactedValue)
	return &out
}

func redactJob(j *Job) {
	j.Payload = redactPayload(j.Payload)
	j.LastError = redactError(j.LastError)
}

func redactRuns(runs []JobRun) []JobRun {
	for i := range runs {
		runs[i].Error = redactError(runs[i].Error)
	}
	return runs
}

func redactPayload(raw json.RawMessage) json.RawMessage {
	if len(raw) == 0 {
		return raw
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return json.RawMessage(`"` + redactedValue + `"`)
	}
	out, err := json.Marshal(redactValue(v, false))
	if err != nil {
		return json.RawMessage(`"` + redactedValue + `"`)
	}
	return out
}

func redactJobs(list []Job) []Job {
	for i := range list {
		redactJob(&list[i])
	}
	return list
}

func isIDKey(k string) bool {
	k = strings.ToLower(k)
	return k == "id" || k == "ids" || strings.HasSuffix(k, "_id") || strings.HasSuffix(k, "_ids")
}

func redactValue(v any, keepStrings bool) any {
	switch t := v.(type) {
	case map[string]any:
		for k, child := range t {
			t[k] = redactValue(child, isIDKey(k))
		}
		return t
	case []any:
		for i, child := range t {
			t[i] = redactValue(child, keepStrings)
		}
		return t
	case string:
		if keepStrings {
			return t
		}
		return redactedValue
	default:
		return t
	}
}
