"use client"

import { Button } from "@nayanjaiswal1/kit/ui/button";

import type { ReactNode } from "react"
import { Plus, X, TerminalSquare, FlaskConical } from "lucide-react"
import { cn } from "@/lib/utils"
import { SandboxTerminalTab } from "@/components/labs/sandbox-terminal-tab"

export const MAX_SANDBOX_TERMINALS = 4

interface SandboxTerminalPanelProps {
  sessionId: string
  terminalIds: number[]
  activeTab: number | "tests"
  testsContent: ReactNode
  showTests: boolean
  onSelectTab: (tab: number | "tests") => void
  onAddTerminal: () => void
  onCloseTerminal: (id: number) => void
}

export function SandboxTerminalPanel({
  sessionId,
  terminalIds,
  activeTab,
  testsContent,
  showTests,
  onSelectTab,
  onAddTerminal,
  onCloseTerminal,
}: SandboxTerminalPanelProps) {
  return (
    <div className="flex h-full flex-col">
      <div
        aria-label="Sandbox panel tabs"
        className="flex items-center gap-1 border-b border-border bg-card px-2 shrink-0 overflow-x-auto"
        role="tablist"
      >
        {terminalIds.map((id, index) => (
          <div
            className={cn(
              "flex items-center border-b-2 -mb-px",
              activeTab === id ? "border-primary" : "border-transparent",
            )}
            key={id}
          >
            <Button aria-selected={activeTab === id}
              className={cn(
                "flex items-center gap-1.5 pl-3 pr-1 py-1 text-xs font-medium",
                activeTab === id ? "text-primary" : "text-muted-foreground hover:text-foreground",
              )}
              role="tab"
              type="button"
              variant="unstyled"
              onClick={() => onSelectTab(id)}
            >
              <TerminalSquare aria-hidden className="h-3.5 w-3.5" />
              Terminal {index + 1}
            </Button>
            {terminalIds.length > 1 && (
              <Button aria-label={`Close terminal ${index + 1}`}
                className="p-1 text-muted-foreground hover:text-foreground"
                type="button"
                variant="unstyled"
                onClick={() => onCloseTerminal(id)}
              >
                <X aria-hidden className="h-3 w-3" />
              </Button>
            )}
          </div>
        ))}

        {terminalIds.length < MAX_SANDBOX_TERMINALS && (
          <Button aria-label="Open a new terminal"
            className="p-1.5 text-muted-foreground hover:text-foreground"
            type="button"
            variant="unstyled"
            onClick={onAddTerminal}
          >
            <Plus aria-hidden className="h-3.5 w-3.5" />
          </Button>
        )}

        {showTests && (
          <Button aria-selected={activeTab === "tests"}
            className={cn(
              "ml-auto flex items-center gap-1.5 px-3 py-1 text-xs font-medium border-b-2 -mb-px",
              activeTab === "tests"
                ? "border-primary text-primary"
                : "border-transparent text-muted-foreground hover:text-foreground",
            )}
            role="tab"
            type="button"
            variant="unstyled"
            onClick={() => onSelectTab("tests")}
          >
            <FlaskConical aria-hidden className="h-3.5 w-3.5" />
            Tests
          </Button>
        )}
      </div>

      <div className="flex-1 min-h-0 relative">
        {terminalIds.map((id) => (
          <div
            className={cn(
              "absolute inset-0",
              activeTab !== id && "invisible pointer-events-none",
            )}
            key={id}
          >
            <SandboxTerminalTab sessionId={sessionId} />
          </div>
        ))}
        {showTests && (
          <div
            className={cn(
              "absolute inset-0 overflow-auto bg-background",
              activeTab !== "tests" && "invisible pointer-events-none",
            )}
          >
            {testsContent}
          </div>
        )}
      </div>
    </div>
  )
}
