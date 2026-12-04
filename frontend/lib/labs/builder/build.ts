import type { BuildRef, BuildStatus, Recipe, RecipeAnalysis } from "@/lib/labs/builder/types";

export function isBuildInFlight(status: BuildStatus | undefined): boolean {
  return status === "queued" || status === "rendering" || status === "verifying";
}

export function currentVerifiedBuild(recipe: Recipe, analysis: RecipeAnalysis): BuildRef | null {
  const b = recipe.latest_build;
  return b && b.status === "verified" && b.recipe_hash === analysis.recipe_hash ? b : null;
}
