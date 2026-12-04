import type { LearningPath } from "@/lib/server/paths";

export function isGenerated(path: Pick<LearningPath, "goal_description">): boolean {
  return path.goal_description !== null && path.goal_description !== undefined;
}
