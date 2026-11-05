import type { LearningPath } from "@/lib/server/paths";

/** A path built from a goal (by the AI or from a template) carries its goal; a hand-made one does not. */
export function isGenerated(path: Pick<LearningPath, "goal_description">): boolean {
  return path.goal_description !== null && path.goal_description !== undefined;
}
