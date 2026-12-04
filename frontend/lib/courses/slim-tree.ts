import type { CourseTree } from "@/lib/server/courses";

export function withoutBodies(tree: CourseTree): CourseTree {
  return {
    ...tree,
    sections: tree.sections.map((s) => ({
      ...s,
      modules: s.modules.map((m) => ({ ...m, content_body: null })),
    })),
  };
}
