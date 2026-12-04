import type { Course } from "@/lib/server/courses"

export function DifficultyPill({ difficulty }: Pick<Course, "difficulty">) {
  return (
    <span className={`difficulty-${difficulty} shrink-0 rounded-full border px-2 py-0.5 text-xs font-medium capitalize`}>
      {difficulty}
    </span>
  )
}
