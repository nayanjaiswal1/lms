import { BookOpen } from "lucide-react"
import type { Course } from "@/lib/server/courses"

interface CourseCardCoverProps {
  course: Pick<Course, "title" | "cover_url">
}

/** 5:2 cover with no overlays; shared by the grid card and its hover popover so they stay identical. */
export function CourseCardCover({ course }: CourseCardCoverProps) {
  return (
    <div className="relative aspect-[5/2] w-full overflow-hidden rounded-t-[inherit] bg-muted">
      {course.cover_url ? (
        // oxlint-disable-next-line @next/next/no-img-element -- dynamic remote cover, no known dimensions (same convention as course detail page)
        <img alt="" className="absolute inset-0 h-full w-full object-cover" loading="lazy" src={course.cover_url} />
      ) : (
        <div className="flex h-full w-full items-center justify-center bg-gradient-to-br from-primary/15 to-muted">
          <span aria-hidden className="text-5xl font-bold text-primary/40">
            {course.title.trim().charAt(0).toUpperCase() || <BookOpen className="h-10 w-10" />}
          </span>
        </div>
      )}
    </div>
  )
}
