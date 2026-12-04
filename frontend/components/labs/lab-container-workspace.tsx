"use client"

import { useRef, useState } from "react"
import dynamic from "next/dynamic"
import { createPortal } from "react-dom"
import { TerminalSquare, FolderTree, Boxes, AppWindow, Loader2, CheckCircle2 } from "lucide-react"
import { Button } from "@nayanjaiswal1/kit/ui/button"
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton"
import { ResizablePanelGroup, ResizablePanel, ResizableHandle } from "@/components/ui/resizable"
import { useConsoleHeaderSlots } from "@/components/labs/lab-fixed-console"
import { LabFileTree } from "@/components/labs/lab-file-tree"
import { LabFileEditor } from "@/components/labs/lab-file-editor"
import { LabQuickOpen } from "@/components/labs/lab-quick-open"
import { LabPreviewPane } from "@/components/labs/lab-preview-pane"
import { LabResourcesPanel } from "@/components/labs/lab-resources-panel"
import { useLabFiles } from "@/hooks/use-lab-files"
import { useLabResources } from "@/hooks/use-lab-resources"
import { useLabTerminal } from "@/hooks/use-lab-terminal"
import { cn } from "@/lib/utils"

const LabTerminal = dynamic(() => import("@/components/labs/lab-terminal").then((m) => m.LabTerminal), {
  ssr: false,
  loading: () => <Skeleton className="h-full w-full rounded-none" />,
})

type Panel = "terminal" | "files" | "preview" | "resources"

const TABS: { id: Panel; label: string; icon: typeof TerminalSquare }[] = [
  { id: "terminal", label: "Terminal", icon: TerminalSquare },
  { id: "files", label: "Files", icon: FolderTree },
  { id: "preview", label: "Preview", icon: AppWindow },
  { id: "resources", label: "Resources", icon: Boxes },
]

interface LabContainerWorkspaceProps {
  sessionId: string
  taskId: string | undefined
  isTaskPassed: boolean
  isVerifying: boolean
  /** Container port of the lab's running app; 0 hides all preview UI. */
  previewPort: number
  /** Whether the lab's environment has kubectl/a cluster — hides the
   *  Resources tab and the file editor's Validate button when false, since
   *  both endpoints 500 on a plain container (see backend hasKubectl). */
  hasCluster: boolean
  onCheck: (taskId: string) => void
}

// Composes the terminal alongside the file explorer/editor and cluster
// resources panel as tabs. The terminal stays mounted (never unmounted)
// under an `invisible` class when another tab is active — unmounting it
// would tear down its WebSocket connection. The terminal's WebSocket hook is
// owned here (not inside LabTerminal) so its connection status and the task
// Check action can live in this persistent tab-bar header instead of a
// second header duplicated inside the terminal itself.
export function LabContainerWorkspace({
  sessionId,
  taskId,
  isTaskPassed,
  isVerifying,
  previewPort,
  hasCluster,
  onCheck,
}: LabContainerWorkspaceProps) {
  // Web labs (previewPort > 0) open on the IDE view — editor + live app —
  // since that's where all their work happens; pure terminal labs (k8s)
  // keep the terminal front and center.
  const [activePanel, setActivePanel] = useState<Panel>(previewPort > 0 ? "files" : "terminal")
  // Always autoload the file list (not just for web labs) so Ctrl+P quick
  // open can search files before the Files tab is ever visited.
  const filesState = useLabFiles(sessionId, true)
  const resourcesState = useLabResources(sessionId)
  const { containerRef, isConnected, hasGivenUp, giveUpReason, reconnectManually, sendText } = useLabTerminal({ sessionId })
  const tabs = TABS.filter((t) => (t.id !== "preview" || previewPort > 0) && (t.id !== "resources" || hasCluster))
  const { tabs: headerSlot, end: endSlot, status: statusSlot } = useConsoleHeaderSlots()
  const tabRefs = useRef<(HTMLButtonElement | null)[]>([])

  function selectPanel(panel: Panel) {
    setActivePanel(panel)
    // Re-list on every visit: the terminal writes files behind the tree's back.
    if (panel === "files") filesState.loadFiles()
    if (panel === "resources" && !resourcesState.hasLoaded) resourcesState.refresh()
  }

  // WAI-ARIA tablist pattern: arrow keys move focus and selection between
  // tabs, Home/End jump to the ends — Tab key alone only stops once at
  // whichever tab is currently selected (roving tabindex below).
  function onTabKeyDown(e: React.KeyboardEvent, index: number) {
    let next: number | null = null
    if (e.key === "ArrowRight") next = (index + 1) % tabs.length
    else if (e.key === "ArrowLeft") next = (index - 1 + tabs.length) % tabs.length
    else if (e.key === "Home") next = 0
    else if (e.key === "End") next = tabs.length - 1
    if (next === null) return
    e.preventDefault()
    selectPanel(tabs[next].id)
    tabRefs.current[next]?.focus()
  }

  const checkControl = taskId ? (
    isTaskPassed ? (
      <div className="flex h-8 items-center gap-1.5 rounded-md border border-success/20 bg-success/10 px-3">
        <CheckCircle2 aria-hidden className="h-3.5 w-3.5 text-success shrink-0" />
        <span className="text-xs font-medium text-success whitespace-nowrap">Passed</span>
      </div>
    ) : (
      <Button
        aria-label={isVerifying ? "Verifying…" : "Check task"}
        className="h-8 gap-1.5 text-xs"
        disabled={isVerifying}
        size="sm"
        onClick={() => onCheck(taskId)}
      >
        {isVerifying ? (
          <>
            <Loader2 aria-hidden className="h-3.5 w-3.5 animate-spin" />
            Checking…
          </>
        ) : (
          <>
            <CheckCircle2 aria-hidden className="h-3.5 w-3.5" />
            Check
          </>
        )}
      </Button>
    )
  ) : null

  const statusControl = (
    <output className="flex items-center gap-1.5 text-xs text-muted-foreground">
      <span
        aria-hidden
        className={cn("h-1.5 w-1.5 rounded-full", isConnected ? "bg-success animate-pulse" : "bg-destructive")}
      />
      {isConnected ? "Connected" : "Disconnected"}
    </output>
  )

  const tabBar = (
    <div
      aria-label="Lab workspace view"
      className={cn(
        "flex items-center gap-1",
        // In the console header the bar shares one row with the panel controls.
        headerSlot ? "h-full min-w-0 flex-1" : "shrink-0 border-b border-border bg-card px-2",
      )}
      data-console-tabs={headerSlot ? "" : undefined}
      role="tablist"
    >
      {tabs.map(({ id, label, icon: Icon }, index) => (
        <Button
          aria-selected={activePanel === id}
          className={cn(
            // Compact tabs: desktop-only surface, no 44px touch-target here.
            "flex items-center gap-1.5 px-3 py-1.5 text-xs font-medium border-b-2 -mb-px",
            headerSlot && "h-full py-0 -mb-0",
            activePanel === id
              ? "border-primary text-primary"
              : "border-transparent text-muted-foreground hover:text-foreground",
          )}
          key={id}
          ref={(el) => {
            tabRefs.current[index] = el
          }}
          role="tab"
          tabIndex={activePanel === id ? 0 : -1}
          variant="unstyled"
          onClick={() => selectPanel(id)}
          onKeyDown={(e) => onTabKeyDown(e, index)}
        >
          <Icon aria-hidden className="h-3.5 w-3.5" />
          {label}
        </Button>
      ))}

      {!statusSlot && statusControl}
      <div className="ml-auto flex items-center gap-3 shrink-0">{!endSlot && checkControl}</div>
    </div>
  )

  return (
    <div className="flex flex-col h-full">
      {/* Ctrl+P go-to-file; opening a result jumps to the Files panel. */}
      <LabQuickOpen
        files={filesState.files}
        onOpen={(path) => {
          setActivePanel("files")
          filesState.openFile(path)
        }}
      />
      {headerSlot ? createPortal(tabBar, headerSlot) : tabBar}
      {endSlot && checkControl && createPortal(checkControl, endSlot)}
      {statusSlot && createPortal(statusControl, statusSlot)}

      <div className="flex-1 min-h-0 relative">
        <div
          className={cn("absolute inset-0", activePanel !== "terminal" && "invisible")}
          // Terminal stays mounted under the other tabs (see comment above) —
          // inert keeps its focusable xterm.js input out of the tab order and
          // off pointer events while hidden, instead of leaving a keyboard
          // trap a Tab press could land in without any visible focus ring.
          inert={activePanel !== "terminal"}
        >
          <LabTerminal
            containerRef={containerRef}
            hasGivenUp={hasGivenUp}
            giveUpReason={giveUpReason}
            isConnected={isConnected}
            reconnectManually={reconnectManually}
            sendText={sendText}
          />
        </div>

        {activePanel === "files" && (
          <div className="absolute inset-0 flex">
            <aside className="w-56 shrink-0 border-r border-border overflow-hidden">
              <LabFileTree
                files={filesState.files}
                isBusy={filesState.isLoading || filesState.isSaving}
                selectedPath={filesState.activePath ?? undefined}
                onCreate={filesState.createFile}
                onCreateFolder={filesState.createFolder}
                onDelete={filesState.deleteFile}
                onOpen={filesState.openFile}
                onRename={filesState.renameFile}
              />
            </aside>
            <div className="flex-1 overflow-hidden">
              {previewPort > 0 ? (
                <ResizablePanelGroup orientation="horizontal">
                  <ResizablePanel defaultSize="55%" id="lab-ide-editor" minSize="30%">
                    <LabFileEditor
                      activePath={filesState.activePath}
                      isSaving={filesState.isSaving}
                      openFiles={filesState.openFiles}
                      validateResult={filesState.validateResult}
                      onChange={filesState.updateContent}
                      onCloseTab={filesState.closeFile}
                      onSave={filesState.save}
                      onSelectTab={filesState.openFile}
                      onValidate={hasCluster ? filesState.validate : undefined}
                    />
                  </ResizablePanel>
                  <ResizableHandle withHandle orientation="horizontal" />
                  <ResizablePanel defaultSize="45%" id="lab-ide-preview" minSize="20%">
                    <LabPreviewPane previewPort={previewPort} sessionId={sessionId} />
                  </ResizablePanel>
                </ResizablePanelGroup>
              ) : (
                <LabFileEditor
                  activePath={filesState.activePath}
                  isSaving={filesState.isSaving}
                  openFiles={filesState.openFiles}
                  validateResult={filesState.validateResult}
                  onChange={filesState.updateContent}
                  onCloseTab={filesState.closeFile}
                  onSave={filesState.save}
                  onSelectTab={filesState.openFile}
                  onValidate={hasCluster ? filesState.validate : undefined}
                />
              )}
            </div>
          </div>
        )}

        {activePanel === "preview" && previewPort > 0 && (
          <div className="absolute inset-0">
            <LabPreviewPane previewPort={previewPort} sessionId={sessionId} />
          </div>
        )}

        {activePanel === "resources" && (
          <div className="absolute inset-0">
            <LabResourcesPanel
              hasLoaded={resourcesState.hasLoaded}
              isLoading={resourcesState.isLoading}
              resources={resourcesState.resources}
              onRefresh={resourcesState.refresh}
            />
          </div>
        )}
      </div>
    </div>
  )
}
