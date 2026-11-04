package paths

import (
	"bytes"
	"encoding/json"
)

// Patch is a PATCH-body field that tells "key absent" (Set=false, leave unchanged) from
// "explicit null" (Set=true, Value=nil, clear) and "value" (Set=true, Value!=nil).
type Patch[T any] struct {
	Set   bool
	Value *T
}

// UnmarshalJSON runs only when the key is present, so Set is true for both null and a value.
func (p *Patch[T]) UnmarshalJSON(b []byte) error {
	p.Set = true
	if bytes.Equal(bytes.TrimSpace(b), []byte("null")) {
		p.Value = nil
		return nil
	}
	return json.Unmarshal(b, &p.Value)
}

// Clear reports whether the field was explicitly sent as null.
func (p Patch[T]) Clear() bool { return p.Set && p.Value == nil }
