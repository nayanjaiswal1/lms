import type { Metadata } from "next"
import Link from "next/link"
import { redirect } from "next/navigation"
import { AlertCircle } from "lucide-react"
import { Button } from "@nayanjaiswal1/kit/ui/button"
import { LabEnvironment } from "@/components/labs/lab-environment"
import { LabSessionRouter } from "@/app/(app)/labs/sessions/[sessionId]/lab-session-router"
import { apiGet } from "@/lib/server/api"
import ROUTES from "@/lib/routes"
import { DEBUG_UI_MODE } from "@/lib/constants"
import type { Lab, GetSessionResponse, LabKindBlocks } from "@/lib/labs"

export const metadata: Metadata = {
  title: "Lab Session",
  robots: { index: false, follow: false },
}

interface PageProps {
  params: Promise<{ sessionId: string }>
}

export default async function LabSessionPage({ params }: PageProps) {
  const { sessionId } = await params
  const sessionResponse = await apiGet<GetSessionResponse>(`/api/labs/sessions/${sessionId}`)
  const { session, task_completions } = sessionResponse

  if (
    session.status === "completed" ||
    session.status === "expired" ||
    session.status === "terminated_abuse"
  ) {
    redirect(ROUTES.labSessionResult(sessionId))
  }

  const lab = await apiGet<Lab>(`/api/labs/${session.lab_id}?task_version_id=${session.task_version_id}`)

  if (session.status === "provisioning") {
    return (
      <LabSessionRouter
        missionTitle={sessionResponse.lab_ui === DEBUG_UI_MODE.NEW ? lab.title : undefined}
        sessionId={sessionId}
      />
    )
  }

  if (session.status === "failed") {
    return (
      <main className="page-container-sm">
        <div className="card-raised flex flex-col items-center gap-4 p-8 text-center">
          <AlertCircle aria-hidden className="h-12 w-12 text-destructive" />
          <div className="flex flex-col gap-1">
            <h1 className="text-xl font-bold">Lab failed to start</h1>
            <p className="text-muted-foreground text-sm">
              {session.end_reason === "no_capacity" && session.provision_error
                ? session.provision_error
                : "The lab environment could not be provisioned. This is usually a temporary infrastructure issue."}
            </p>
          </div>
          <Button asChild>
            <Link href={ROUTES.lab(session.lab_id)}>Try Again</Link>
          </Button>
        </div>
      </main>
    )
  }

  // The kind block is keyed by lab_type in the response (only kind labs have one).
  const kindBlock = sessionResponse[lab.lab_type as keyof LabKindBlocks]

  return (
    <LabEnvironment
      initialCompletions={task_completions}
      kindBlock={kindBlock}
      lab={lab}
      labUi={sessionResponse.lab_ui}
      session={session}
    />
  )
}
