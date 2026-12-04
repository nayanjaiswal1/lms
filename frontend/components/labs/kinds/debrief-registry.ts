import type { ReactNode } from "react"
import { DebugDebrief } from "@/components/labs/kinds/debug/debug-debrief"
import type { LabType } from "@/lib/labs"

export interface LabDebriefProps {
  sessionId: string
}

type LabDebriefSection = (props: LabDebriefProps) => Promise<ReactNode>

export const LAB_KIND_DEBRIEFS: Partial<Record<LabType, LabDebriefSection>> = {
  debug: DebugDebrief,
}
