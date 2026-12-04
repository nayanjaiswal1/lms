import type { ReactNode } from "react"
import type { DebugUiMode } from "@/lib/constants"
import type { Lab, LabKindBlock, LabSession, TaskCompletion } from "@/lib/labs"

export interface LabVerifyBridge {
  completions: TaskCompletion[]
  isVerifying: boolean
  selectedTaskId: string | null
  verifyError: string | null
  checkTask: (taskId: string) => void
}

export interface LabWorkspaceContentProps {
  session: LabSession
  lab: Lab
  initialCompletions: TaskCompletion[]
  orientation?: "horizontal" | "vertical"
  resetNonce?: number
  consoleMode?: "boxed" | "fixed"
  hideTaskChecklist?: boolean
  consoleActions?: ReactNode
  onVerifyStateChange?: (bridge: LabVerifyBridge) => void
  onScoreChange?: (score: number) => void
  onAuthExpiredChange?: (expired: boolean) => void
  onLogin: () => void
  kindBlock?: LabKindBlock
  labUi?: DebugUiMode
  onReset?: () => void
  resetsLeft?: number
  isResetting?: boolean
}
