package labblock

import (
	"bytes"
	"encoding/json"
	"fmt"

	"gopkg.in/yaml.v3"
)

var (
	Stacks       = []string{"django", "fastapi", "react", "fullstack", "any"}
	Difficulties = []string{"beginner", "intermediate", "advanced", "expert"}
)

const KindPreset = "preset"

var TextKinds = []string{"ticket", "hints", "rubric", KindPreset}

type Manifest struct {
	Kind       string   `yaml:"kind" json:"kind"`
	ID         string   `yaml:"id" json:"id"`
	Version    string   `yaml:"version" json:"version"`
	Stack      string   `yaml:"stack" json:"stack"`
	Title      string   `yaml:"title" json:"title"`
	Summary    string   `yaml:"summary" json:"summary"`
	Category   string   `yaml:"category" json:"category"`
	Difficulty string   `yaml:"difficulty" json:"difficulty"`
	Skills     []string `yaml:"skills" json:"skills"`
	Changelog  string   `yaml:"changelog" json:"changelog,omitempty"`

	Params    map[string]any `yaml:"params" json:"params,omitempty"`
	Requires  []string       `yaml:"requires" json:"requires,omitempty"`
	Provides  []string       `yaml:"provides" json:"provides,omitempty"`
	Conflicts []string       `yaml:"conflicts" json:"conflicts,omitempty"`

	Budget Budget `yaml:"budget" json:"budget"`

	App    *AppSection    `yaml:"app" json:"app,omitempty"`
	Fault  *FaultSection  `yaml:"fault" json:"fault,omitempty"`
	Data   *DataSection   `yaml:"data" json:"data,omitempty"`
	Stub   *StubSection   `yaml:"stub" json:"stub,omitempty"`
	Env    *EnvSection    `yaml:"env" json:"env,omitempty"`
	Check  *CheckSection  `yaml:"check" json:"check,omitempty"`
	Ticket *TicketSection `yaml:"ticket" json:"ticket,omitempty"`
	Hints  *HintsSection  `yaml:"hints" json:"hints,omitempty"`
	Rubric *RubricSection `yaml:"rubric" json:"rubric,omitempty"`
	Preset *PresetSection `yaml:"preset" json:"preset,omitempty"`
	Custom *CustomSection `yaml:"custom" json:"custom,omitempty"`
}

type Budget struct {
	SetupSeconds   int `yaml:"setup_seconds" json:"setup_seconds"`
	WorkspaceBytes int `yaml:"workspace_bytes" json:"workspace_bytes"`
	GraderBytes    int `yaml:"grader_bytes" json:"grader_bytes"`
}

const (
	SlotRegion    = "region"
	SlotValue     = "value"
	SlotFile      = "file"
	SlotMigration = "migration"
)

const (
	LitPythonStr   = "python_str"
	LitPythonInt   = "python_int"
	LitPythonFloat = "python_float"
	LitPythonBool  = "python_bool"
	LitJSON        = "json"
	LitJSString    = "js_string"
	LitJSNumber    = "js_number"
	LitJSBool      = "js_bool"
)

type SlotDecl struct {
	Name        string `yaml:"name" json:"name"`
	Type        string `yaml:"type" json:"type"`
	Default     string `yaml:"default" json:"default,omitempty"`
	Description string `yaml:"description" json:"description,omitempty"`

	Dir    string `yaml:"dir" json:"dir,omitempty"`
	Scheme string `yaml:"scheme" json:"scheme,omitempty"`

	Literal string `yaml:"literal" json:"literal,omitempty"`
}

type HistoryCommit struct {
	Message string   `yaml:"message" json:"message"`
	Persona string   `yaml:"persona" json:"persona,omitempty"`
	Feature string   `yaml:"feature" json:"feature,omitempty"`
	Paths   []string `yaml:"paths" json:"paths,omitempty"`
}

type AppSection struct {
	Language  string          `yaml:"language" json:"language"`
	Slots     []SlotDecl      `yaml:"slots" json:"slots"`
	History   []HistoryCommit `yaml:"history" json:"history"`
	Noise     []HistoryCommit `yaml:"noise" json:"noise,omitempty"`
	Services  []string        `yaml:"services" json:"services,omitempty"`
	Ports     []int           `yaml:"ports" json:"ports,omitempty"`
	Protected []string        `yaml:"protected" json:"protected,omitempty"`

	Features []string `yaml:"features" json:"features"`

	Setup []string `yaml:"setup" json:"setup,omitempty"`

	ReadinessPath string `yaml:"readiness_path" json:"readiness_path,omitempty"`

	TestGlobs []string `yaml:"test_globs" json:"test_globs,omitempty"`
}

type SlotOverride struct {
	Slot  string `yaml:"slot" json:"slot"`
	Value string `yaml:"value" json:"value,omitempty"`
	File  string `yaml:"file" json:"file,omitempty"`
}

type FileOp struct {
	Path string `yaml:"path" json:"path"`
	From string `yaml:"from" json:"from"`
}

type Overrides struct {
	Slots []SlotOverride `yaml:"slots" json:"slots,omitempty"`
	Files []FileOp       `yaml:"files" json:"files,omitempty"`
}

type Cheat struct {
	Name      string `yaml:"name" json:"name"`
	Overrides `yaml:",inline"`
}

type Carrier struct {
	Feature   string `yaml:"feature" json:"feature"`
	Overrides `yaml:",inline"`
}

type CommitTemplate struct {
	Message  string `yaml:"message" json:"message"`
	Persona  string `yaml:"persona" json:"persona,omitempty"`
	Position string `yaml:"position" json:"position,omitempty"`
}

const (
	CheckSymptom    = "symptom"
	CheckRegression = "regression"
)

type CheckRef struct {
	Ref  string `yaml:"ref" json:"ref"`
	Role string `yaml:"role" json:"role"`

	Label  string         `yaml:"label,omitempty" json:"label,omitempty"`
	Params map[string]any `yaml:"params" json:"params,omitempty"`
}

func (c CheckRef) DisplayTitle(blockTitle string) string {
	if c.Label != "" {
		return c.Label
	}
	return blockTitle
}

type Symptom struct {
	Vars      map[string]string `yaml:"vars" json:"vars,omitempty"`
	Signature string            `yaml:"signature" json:"signature,omitempty"`
	Capture   string            `yaml:"capture" json:"capture,omitempty"`
}

const (
	ChainMasks     = "masks"
	ChainCompounds = "compounds"
)

type Chain struct {
	After string `yaml:"after" json:"after"`
	Mode  string `yaml:"mode" json:"mode"`
}

type RubricDefaults struct {
	KeyPoints      []string `yaml:"key_points" json:"key_points"`
	Misconceptions []string `yaml:"misconceptions" json:"misconceptions,omitempty"`
}

type FaultSection struct {
	Inject  Overrides      `yaml:"inject" json:"inject"`
	Fix     Overrides      `yaml:"fix" json:"fix"`
	Cheats  []Cheat        `yaml:"cheats" json:"cheats,omitempty"`
	Carrier Carrier        `yaml:"carrier" json:"carrier"`
	Commit  CommitTemplate `yaml:"commit" json:"commit"`
	Checks  []CheckRef     `yaml:"checks" json:"checks"`
	Symptom Symptom        `yaml:"symptom" json:"symptom"`
	Hints   []string       `yaml:"hints" json:"hints,omitempty"`
	Rubric  RubricDefaults `yaml:"rubric" json:"rubric"`
	Chain   *Chain         `yaml:"chain" json:"chain,omitempty"`

	RootCause string `yaml:"root_cause" json:"root_cause"`
}

type DataSection struct {
	Generator string `yaml:"generator" json:"generator"`
	Rows      int    `yaml:"rows" json:"rows,omitempty"`
}

type StubSection struct {
	Process  string `yaml:"process" json:"process"`
	Port     int    `yaml:"port" json:"port,omitempty"`
	FaultAPI bool   `yaml:"fault_api" json:"fault_api,omitempty"`
}

type EnvSection struct {
	Overlay    []FileOp `yaml:"overlay" json:"overlay,omitempty"`
	Supervisor []string `yaml:"supervisor" json:"supervisor,omitempty"`
	Pins       []string `yaml:"pins" json:"pins,omitempty"`
	MissingVar string   `yaml:"missing_var" json:"missing_var,omitempty"`
}

var ProbeKinds = []string{"P", "Q", "C", "M", "L", "H", "T", "J"}

type CheckSection struct {
	Probe string `yaml:"probe" json:"probe"`

	Entry          string `yaml:"entry" json:"entry,omitempty"`
	FailureMessage string `yaml:"failure_message" json:"failure_message"`
}

type TicketSection struct {
	TemplateMD   string   `yaml:"template_md" json:"template_md,omitempty"`
	TemplateFile string   `yaml:"template_file" json:"template_file,omitempty"`
	RedHerrings  []string `yaml:"red_herrings" json:"red_herrings,omitempty"`
	Severity     string   `yaml:"severity" json:"severity,omitempty"`
	Persona      string   `yaml:"persona" json:"persona,omitempty"`
}

type HintsSection struct {
	Ladder []string `yaml:"ladder" json:"ladder"`
}

type RubricSection struct {
	RubricDefaults `yaml:",inline"`
}

type PresetSection struct {
	Target string         `yaml:"target" json:"target"`
	Values map[string]any `yaml:"values" json:"values"`
}

type CustomSection struct {
	Root         string   `yaml:"root" json:"root"`
	CombinesWith []string `yaml:"combines_with" json:"combines_with,omitempty"`
}

func ParseManifest(data []byte) (*Manifest, error) {
	var m Manifest
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&m); err != nil {
		return nil, fmt.Errorf("labblock.ParseManifest: %w", err)
	}
	return &m, nil
}

func (m *Manifest) CanonicalJSON() ([]byte, error) {
	raw, err := json.Marshal(m)
	if err != nil {
		return nil, fmt.Errorf("labblock.Manifest.CanonicalJSON: %w", err)
	}
	return raw, nil
}

func ManifestFromJSON(raw []byte) (*Manifest, error) {
	var m Manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("labblock.ManifestFromJSON: %w", err)
	}
	return &m, nil
}
