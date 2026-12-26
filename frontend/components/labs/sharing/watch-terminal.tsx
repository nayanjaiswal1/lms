"use client"

import { useState, useSyncExternalStore } from "react"
import { Button } from "@nayanjaiswal1/kit/ui/button"
import { TerminalPicker } from "@/components/labs/sharing/terminal-picker"
import { TerminalScreen } from "@/components/labs/sharing/terminal-screen"
import { mintAttachTokenAction } from "@/lib/labs/sharing-actions"
import { createWatchConnection, type WatchState } from "@/lib/labs/watch-connection"

interface WatchTerminalProps {
  attachmentId: string
  learnerName: string
  onEnded: () => void
}

function statusText({ status, canWrite, terminals }: WatchState, learner: string): string {
  if (status === "connecting") return "Connecting."
  if (status === "failed") return "Couldn't connect to the terminal."
  if (status === "ended") return "Watching has ended."
  if (terminals.length === 0) return `${learner} has no terminal open yet.`
  return canWrite ? `You can type. ${learner} sees everything you do.` : `You are watching only. ${learner} can let you type.`
}

export function WatchTerminal({ attachmentId, learnerName, onEnded }: WatchTerminalProps) {
  const [connection] = useState(() =>
    createWatchConnection(async () => (await mintAttachTokenAction(attachmentId)).data?.attach_token ?? null, onEnded),
  )
  const state = useSyncExternalStore(connection.subscribe, connection.getSnapshot, connection.getSnapshot)

  return (
    <div className="flex flex-col gap-3">
      <div className="flex flex-wrap items-center gap-3">
        <p aria-live="polite" className="text-sm font-medium">
          {statusText(state, learnerName)}
        </p>
        {state.status === "failed" && (
          <Button className="min-h-11" variant="outline" onClick={connection.retry}>
            Try again
          </Button>
        )}
        {state.selected && (
          <TerminalPicker selected={state.selected} terminals={state.terminals} onSelect={connection.select} />
        )}
      </div>
      <TerminalScreen label={`${learnerName}'s terminal`} source={connection} />
    </div>
  )
}
