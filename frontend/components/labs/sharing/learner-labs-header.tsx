import type { CSSProperties } from "react"
import Link from "next/link"
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header"
import ROUTES from "@/lib/routes"

type LearnerLabsView = "running" | "recordings"

const VIEWS: { value: LearnerLabsView; label: string; href: string }[] = [
  { value: "running", label: "Running", href: ROUTES.MENTOR_LABS },
  { value: "recordings", label: "Recordings", href: ROUTES.MENTOR_LAB_RECORDINGS },
]

const TAB_WIDTH = { width: "8rem" }

interface LearnerLabsHeaderProps {
  view: LearnerLabsView
}

export function LearnerLabsHeader({ view }: LearnerLabsHeaderProps) {
  return (
    <>
      <PageHeader
        description="Watch the lab of a learner you mentor or teach. They must allow it first, and can stop it at any time."
        title="Learner labs"
      />
      <nav aria-label="Learner labs view" className="segmented">
        <span aria-hidden className="segmented-pill" style={{ "--i": VIEWS.findIndex((v) => v.value === view), ...TAB_WIDTH } as CSSProperties} />
        {VIEWS.map((v) => (
          <Link replace aria-current={v.value === view ? "page" : undefined} className="segmented-item text-sm font-medium" href={v.href} key={v.value} style={TAB_WIDTH}>
            {v.label}
          </Link>
        ))}
      </nav>
    </>
  )
}
