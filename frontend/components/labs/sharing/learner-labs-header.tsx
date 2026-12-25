import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header"
import { Segmented } from "@nayanjaiswal1/kit/ui/segmented"
import ROUTES from "@/lib/routes"

type LearnerLabsView = "running" | "recordings"

const VIEWS: { value: LearnerLabsView; label: string; href: string }[] = [
  { value: "running", label: "Running", href: ROUTES.MENTOR_LABS },
  { value: "recordings", label: "Recordings", href: ROUTES.MENTOR_LAB_RECORDINGS },
]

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
      <Segmented showLabels ariaLabel="Learner labs view" options={VIEWS} value={view} />
    </>
  )
}
