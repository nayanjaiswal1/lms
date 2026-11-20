package verify

import (
	"context"
	"fmt"
	"time"

	"github.com/mindforge/backend/internal/labauthor"
	"github.com/mindforge/backend/internal/labblock"
	"github.com/mindforge/backend/internal/labbuild"
	"github.com/mindforge/backend/internal/labs"
)

// RecipeTimeout bounds one recipe's whole render + matrix.
const RecipeTimeout = 60 * time.Minute

// Recipe renders and verifies a resolved lab-block recipe (fix passes,
// untouched and cheat variants fail) exactly like the lab.recipe_build and
// lab.recipe_verify jobs, against the local block payloads. A recipe that did
// not resolve (analysis nil) yields a failed report carrying issues.
func Recipe(rt labs.ContainerRuntime, recipe *labblock.Recipe, an *labauthor.Analysis, issues []labblock.Issue, payloads map[string][]byte, opts labbuild.LocalOptions) (*labbuild.Report, []labbuild.VariantArtifact, error) {
	if an == nil {
		return &labbuild.Report{Error: "the recipe does not resolve against the block tree", Issues: issues}, nil, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), RecipeTimeout)
	defer cancel()
	rep, arts, err := labbuild.VerifyLocal(ctx, rt, recipe, an, payloads, opts)
	if err != nil {
		return nil, nil, fmt.Errorf("verify.Recipe: %w", err)
	}
	return rep, arts, nil
}
