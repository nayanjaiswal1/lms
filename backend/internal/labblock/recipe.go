package labblock

type BlockRef struct {
	BlockVersionID string `json:"block_version_id"`

	Role string `json:"role,omitempty"`

	Pool string `json:"pool,omitempty"`

	Chain *Chain `json:"chain,omitempty"`

	Params map[string]any `json:"params,omitempty"`
}

type Spec struct {
	AppRange string     `json:"app_range,omitempty"`
	Blocks   []BlockRef `json:"blocks"`

	Seed int64 `json:"seed,omitempty"`

	DifficultyOverride string `json:"difficulty_override,omitempty"`
}

type ResolvedBlock struct {
	Ref         BlockRef
	BlockID     string
	VersionID   string
	Key         string
	Version     string
	ContentHash string
	OrgID       *string
	Yanked      bool
	Manifest    *Manifest

	Params map[string]any
}

func (b *ResolvedBlock) Role() string {
	if b.Ref.Role != "" {
		return b.Ref.Role
	}
	return b.Manifest.Kind
}

type Recipe struct {
	LabKind string
	OrgID   string
	Spec    Spec
	Blocks  []*ResolvedBlock
}

func (r *Recipe) ByKind(kind string) []*ResolvedBlock {
	var out []*ResolvedBlock
	for _, b := range r.Blocks {
		if b.Manifest.Kind == kind {
			out = append(out, b)
		}
	}
	return out
}

func (r *Recipe) ByKey(key string) *ResolvedBlock {
	for _, b := range r.Blocks {
		if b.Key == key {
			return b
		}
	}
	return nil
}

type ParamValidator func(b *ResolvedBlock, values map[string]any) []Issue
