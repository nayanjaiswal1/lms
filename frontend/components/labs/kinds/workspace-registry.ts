import type { ComponentType } from "react"
import { DebugWorkspace } from "@/components/labs/kinds/debug/debug-workspace"
import { MissionWorkspace } from "@/components/labs/kinds/debug/mission/mission-workspace"
import { DEBUG_UI_MODE, type DebugUiMode } from "@/lib/constants"
import type { Lab, LabKindBlock, LabSession, LabType, TaskCompletion } from "@/lib/labs"

export interface LabKindWorkspaceProps {
  session: LabSession
  lab: Lab
  initialCompletions: TaskCompletion[]
  kindBlock: LabKindBlock
  resetNonce: number
  onScoreChange?: (score: number) => void
  onAuthExpiredChange?: (expired: boolean) => void
  onLogin: () => void
  onReset?: () => void
  resetsLeft?: number
  isResetting?: boolean
}

const LAB_KIND_WORKSPACES: Partial<Record<LabType, ComponentType<LabKindWorkspaceProps>>> = {
  debug: DebugWorkspace,
}

const LAB_KIND_MISSION_WORKSPACES: Partial<Record<LabType, ComponentType<LabKindWorkspaceProps>>> = {
  debug: MissionWorkspace,
}

export function pickKindWorkspace(labType: LabType, labUi: DebugUiMode | undefined) {
  if (labUi === DEBUG_UI_MODE.NEW) {
    return LAB_KIND_MISSION_WORKSPACES[labType] ?? LAB_KIND_WORKSPACES[labType]
  }
  return LAB_KIND_WORKSPACES[labType]
}

export function usesMissionWorkspace(labType: LabType, labUi: DebugUiMode | undefined) {
  return labUi === DEBUG_UI_MODE.NEW && LAB_KIND_MISSION_WORKSPACES[labType] !== undefined
}
