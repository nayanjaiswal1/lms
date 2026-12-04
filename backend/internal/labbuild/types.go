package labbuild

import (
	"encoding/json"
	"time"

	"github.com/mindforge/backend/internal/labauthor"
	"github.com/mindforge/backend/internal/labblock"
)

const (
	StatusQueued    = "queued"
	StatusRendering = "rendering"
	StatusVerifying = "verifying"
	StatusVerified  = "verified"
	StatusFailed    = "failed"
)

const (
	HandlerRecipeBuild  = "lab.recipe_build"
	HandlerRecipeVerify = "lab.recipe_verify"
	HandlerBuildGC      = "lab.build_gc"
)

type Snapshot struct {
	LabKind string        `json:"lab_kind"`
	OrgID   string        `json:"org_id"`
	Spec    labblock.Spec `json:"spec"`
}

type Build struct {
	ID         string `json:"id"`
	RecipeID   string `json:"recipe_id"`
	RecipeHash string `json:"recipe_hash"`

	RuntimeID         string          `json:"runtime_id"`
	Status            string          `json:"status"`
	Report            json.RawMessage `json:"report"`
	DerivedDifficulty *string         `json:"derived_difficulty"`
	CreatedBy         string          `json:"created_by"`
	CreatedAt         time.Time       `json:"created_at"`
	FinishedAt        *time.Time      `json:"finished_at"`
	Snapshot          Snapshot        `json:"-"`
}

type Report struct {
	Error string `json:"error,omitempty"`

	Infra bool `json:"infra,omitempty"`

	Issues []labblock.Issue `json:"issues,omitempty"`

	RecipeHash string `json:"recipe_hash,omitempty"`

	RuntimeID    string  `json:"runtime_id,omitempty"`
	Difficulty   string  `json:"difficulty,omitempty"`
	VariantCount int     `json:"variant_count,omitempty"`
	RenderSecs   float64 `json:"render_seconds,omitempty"`

	Variants []VariantReport `json:"variants,omitempty"`
}

type VariantReport struct {
	Key         string      `json:"variant_key"`
	Passed      bool        `json:"passed"`
	Runs        []RunReport `json:"runs"`
	BriefFilled bool        `json:"brief_filled"`
	CaptureNote string      `json:"capture_note,omitempty"`

	Pending []string `json:"pending_runs,omitempty"`

	Captured map[string]string `json:"captured,omitempty"`
}

type RunReport struct {
	Name         string          `json:"name"`
	Description  string          `json:"description"`
	Overlay      string          `json:"overlay"`
	Passed       bool            `json:"passed"`
	Expectations []string        `json:"expectations"`
	Failures     []string        `json:"failures,omitempty"`
	Seeds        []SeedResult    `json:"seeds"`
	SetupSeconds float64         `json:"setup_seconds"`
	StderrTail   string          `json:"stderr_tail,omitempty"`
	Error        string          `json:"error,omitempty"`
	Messages     []string        `json:"author_messages,omitempty"`
	Extra        json.RawMessage `json:"extra,omitempty"`
}

type SeedResult struct {
	Seed  string                `json:"seed"`
	Modes map[string]ModeResult `json:"modes"`
}

type ModeResult struct {
	Passed bool          `json:"passed"`
	Error  string        `json:"error,omitempty"`
	Checks []CheckResult `json:"checks"`
}

type CheckResult struct {
	Name    string `json:"name"`
	Passed  bool   `json:"passed"`
	Message string `json:"message,omitempty"`
}

type VariantRow struct {
	BuildID           string
	Key               string
	WorkspaceKey      string
	WorkspaceSHA      string
	GraderKey         string
	GraderSHA         string
	BriefMD           string
	ProtectedManifest json.RawMessage
	AppPorts          []int
	Payload           json.RawMessage
}

type VerifyBundle struct {
	Key string `json:"verify_bundle_key"`
	SHA string `json:"verify_bundle_sha256"`
}

type Analysis = labauthor.Analysis
