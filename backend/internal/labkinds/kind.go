package labkinds

import (
	"encoding/json"
	"fmt"

	"github.com/mindforge/backend/internal/labblock"
)

const DefaultHintPenaltyPct = 10

type TaskTemplate struct {
	Key         string
	Title       string
	Description string

	Grader string

	Mode       string
	Points     int
	IsOptional bool
}

type VerifyIssue struct {
	Label string

	Masked bool

	Cheats []string
}

type VerifyInput struct {
	Issues []VerifyIssue

	Seeds int
}

const OverlayNone = ""

func OverlayFix(n int) string { return fmt.Sprintf("fix:%d", n) }

func OverlayCheat(issue, cheat int) string { return fmt.Sprintf("cheat:%d:%d", issue, cheat) }

func IssueCheckPrefix(i, total int) string {
	if total <= 1 {
		return ""
	}
	return fmt.Sprintf("Issue %d: ", i+1)
}

func IssueOfCheck(name string) int {
	var n int
	if _, err := fmt.Sscanf(name, "Issue %d: ", &n); err == nil && n >= 1 {
		return n - 1
	}
	return 0
}

type VerifyRun struct {
	Name        string
	Description string

	Overlay string

	Modes []string

	Seeds int

	ExpectTasksPass []string
	ExpectTasksFail []string

	ExpectAnyRequiredFail bool

	ExpectIssuesPass []int
	ExpectIssuesFail []int

	MaxSetupSeconds int

	Capture bool
}

type RenderInput struct {
	Recipe *labblock.Recipe

	VariantKey string
	Seed       int64
	ActiveIDs  map[string]bool

	AxisParams map[string]map[string]any

	BlockDirs map[string]string

	ReadFile func(versionID, path string) ([]byte, error)

	Literal func(lit string, v any) (string, error)
}

type VariantView struct {
	BuildID    string
	VariantKey string

	WorkspaceBundle []byte
	GraderBundle    []byte
	BriefMD         string

	ProtectedManifest json.RawMessage
	AppPorts          []int
	IDEPort           int

	Payload json.RawMessage
}

type HintContext struct {
	GroundTruth string

	Ladder []string

	ReferenceFix string

	BaselineRef string
}

type CompletionPolicy string

const (
	CompleteOnRequiredPass CompletionPolicy = "required_pass"

	CompleteOnFinish CompletionPolicy = "finish"
)

type Kind interface {
	Name() string

	BlockKinds() []string

	Tasks() []TaskTemplate

	CompletionPolicy() CompletionPolicy

	GradeModes() []string

	VerifyMatrix(in VerifyInput) []VerifyRun

	VerifyInput(payload json.RawMessage) VerifyInput

	SetupScript() string

	Image() string

	RenderSpec(in RenderInput) (json.RawMessage, error)

	ValidateRecipe(r *labblock.Recipe, pv labblock.ParamValidator) []labblock.Issue

	DeriveDifficulty(r *labblock.Recipe) string

	SessionPayload(v *VariantView) any

	Debrief(v *VariantView) any

	HintContext(v *VariantView) HintContext

	WriteupFilePath() string

	WriteupRubric(v *VariantView) (keyPoints, misconceptions []string)
}
