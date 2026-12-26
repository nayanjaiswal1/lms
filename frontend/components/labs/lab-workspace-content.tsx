"use client"

import { createElement } from "react"
import { KindEmbedNotice } from "@/components/labs/kinds/kind-embed-notice"
import { pickKindWorkspace } from "@/components/labs/kinds/workspace-registry"
import { LabSharingBar } from "@/components/labs/sharing/lab-sharing-bar"
import {
  StandardLabWorkspace,
  type LabWorkspaceContentProps,
} from "@/components/labs/standard-lab-workspace"

export { isLabAuthError } from "@/lib/labs/auth-error"
export type { LabVerifyBridge } from "@/components/labs/standard-lab-workspace"

export function LabWorkspaceContent(props: LabWorkspaceContentProps) {
  return (
    <>
      {props.lab.lab_type !== "code" && <LabSharingBar sessionId={props.session.id} />}
      <LabWorkspaceView {...props} />
    </>
  )
}

function LabWorkspaceView(props: LabWorkspaceContentProps) {
  const { lab, session, kindBlock } = props
  const KindWorkspace = pickKindWorkspace(lab.lab_type, props.labUi)

  if (!KindWorkspace) return <StandardLabWorkspace {...props} />

  if (!kindBlock) return <KindEmbedNotice sessionId={session.id} />

  return createElement(KindWorkspace, {
    initialCompletions: props.initialCompletions,
    isResetting: props.isResetting,
    kindBlock,
    lab,
    resetNonce: props.resetNonce ?? 0,
    resetsLeft: props.resetsLeft,
    session,
    onAuthExpiredChange: props.onAuthExpiredChange,
    onLogin: props.onLogin,
    onReset: props.onReset,
    onScoreChange: props.onScoreChange,
  })
}
