"use client"

import { WifiOff } from "lucide-react"
import { Button } from "@nayanjaiswal1/kit/ui/button"
import { LAB_FILE_DRAG_MIME } from "@/lib/labs/files"

import "@xterm/xterm/css/xterm.css"

interface LabTerminalProps {
  containerRef: (node: HTMLDivElement | null) => void
  isConnected: boolean
  hasGivenUp?: boolean
  giveUpReason?: string | null
  reconnectManually: () => void
  sendText: (text: string) => void
}

export function LabTerminal({ containerRef, isConnected, hasGivenUp, giveUpReason, reconnectManually, sendText }: LabTerminalProps) {
  return (
    <div
      className="relative h-full bg-terminal"
      onDragOver={(e) => {
        if (e.dataTransfer.types.includes(LAB_FILE_DRAG_MIME)) e.preventDefault()
      }}
      onDrop={(e) => {
        const path = e.dataTransfer.getData(LAB_FILE_DRAG_MIME)
        if (!path) return
        e.preventDefault()
        sendText(path.includes(" ") ? `'${path}'` : path)
      }}
    >
      <div className="h-full w-full px-5 py-4">
        <div className="h-full w-full" ref={containerRef} />
      </div>

      {!isConnected && (
        <div className="absolute inset-0 flex flex-col items-center justify-center gap-4 bg-terminal/90 backdrop-blur-sm z-raised">
          <WifiOff aria-hidden className="h-8 w-8 text-terminal-muted-foreground" />
          <p className="text-sm font-medium text-terminal-foreground">
            {hasGivenUp ? "Couldn't reconnect" : "Connection lost"}
          </p>
          <p className="text-xs text-terminal-muted-foreground text-center max-w-xs">
            {hasGivenUp
              ? (giveUpReason ?? "Automatic reconnect attempts ran out. Try again, or end the session.")
              : "The terminal connection was interrupted. Reconnecting automatically…"}
          </p>
          <Button
            aria-label="Reconnect to terminal"
            size="sm"
            variant="outline"
            onClick={reconnectManually}
          >
            Reconnect
          </Button>
        </div>
      )}
    </div>
  )
}
