import type { Course } from "@/lib/server/courses"

/** Difficulty as a small pill in a card's meta row, so it never covers the cover art. */
export function DifficultyPill({ difficulty }: Pick<Course, "difficulty">) {
  return (
    <span className={`difficulty-${difficulty} shrink-0 rounded-full border px-2 py-0.5 text-xs font-medium capitalize`}>
      {difficulty}
    </span>
  )
}
