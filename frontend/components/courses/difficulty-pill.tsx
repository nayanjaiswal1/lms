"use client"

import type { Course } from "@/lib/server/courses"
import { useI18n } from "@/lib/i18n/context"

export function DifficultyPill({ difficulty }: Pick<Course, "difficulty">) {
  const { text } = useI18n()
  return (
    <span className={`difficulty-${difficulty} shrink-0 rounded-full border px-2 py-0.5 text-xs font-medium capitalize`}>
      {text(difficulty)}
    </span>
  )
}
