package canonical

import (
	"bytes"
	"fmt"
	"os"
	"strings"

	"github.com/mindforge/backend/internal/labblock"
	"gopkg.in/yaml.v3"
)

type RecipeSpec struct {
	LabKind            string        `yaml:"lab_kind"`
	AppRange           string        `yaml:"app_range"`
	Seed               int64         `yaml:"seed"`
	DifficultyOverride string        `yaml:"difficulty_override"`
	Blocks             []RecipeBlock `yaml:"blocks"`
}

type RecipeBlock struct {
	Block  string          `yaml:"block"`
	Role   string          `yaml:"role"`
	Pool   string          `yaml:"pool"`
	Chain  *labblock.Chain `yaml:"chain"`
	Params map[string]any  `yaml:"params"`
}

func LoadRecipe(path string) (*RecipeSpec, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("canonical.LoadRecipe: %w", err)
	}
	var r RecipeSpec
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(&r); err != nil {
		return nil, fmt.Errorf("canonical.LoadRecipe: %s: %w", path, err)
	}
	return &r, nil
}

func (r *RecipeSpec) validate(ctx string) []error {
	var errs []error
	if strings.TrimSpace(r.LabKind) == "" {
		errs = append(errs, fmt.Errorf("%s: recipe lab_kind is required", ctx))
	}
	if len(r.Blocks) == 0 {
		errs = append(errs, fmt.Errorf("%s: recipe lists no blocks", ctx))
	}
	for i, b := range r.Blocks {
		if key, version, ok := strings.Cut(b.Block, "@"); !ok || key == "" || version == "" {
			errs = append(errs, fmt.Errorf("%s: recipe block[%d] %q must be key@version", ctx, i, b.Block))
		}
	}
	return errs
}

func (r *RecipeSpec) Spec() (labblock.Spec, error) {
	spec := labblock.Spec{AppRange: r.AppRange, Seed: r.Seed, DifficultyOverride: r.DifficultyOverride, Blocks: []labblock.BlockRef{}}
	for _, b := range r.Blocks {
		key, version, ok := strings.Cut(b.Block, "@")
		if !ok {
			return spec, fmt.Errorf("canonical.RecipeSpec.Spec: block %q must be key@version", b.Block)
		}
		spec.Blocks = append(spec.Blocks, labblock.BlockRef{
			BlockVersionID: LabBlockVersionID(key, version), Role: b.Role, Pool: b.Pool, Chain: b.Chain, Params: b.Params,
		})
	}
	return spec, nil
}
