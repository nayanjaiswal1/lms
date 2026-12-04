package paths

import (
	"bytes"
	"encoding/json"
)

type Patch[T any] struct {
	Set   bool
	Value *T
}

func (p *Patch[T]) UnmarshalJSON(b []byte) error {
	p.Set = true
	if bytes.Equal(bytes.TrimSpace(b), []byte("null")) {
		p.Value = nil
		return nil
	}
	return json.Unmarshal(b, &p.Value)
}

func (p Patch[T]) Clear() bool { return p.Set && p.Value == nil }
