"use client"

import {
  createContext,
  useCallback,
  useContext,
  useId,
  useRef,
  useState,
  useSyncExternalStore,
  type PointerEvent,
  type ReactNode,
} from "react"
import { createPortal } from "react-dom"
import {
  ArrowDownToLine,
  ArrowRightToLine,
  ChevronDown,
  ChevronLeft,
  ChevronRight,
  ChevronUp,
  TerminalSquare,
  X,
} from "lucide-react"
import { Button } from "@/components/ui/button"
import { dockOffset, removeDock, setDock, subscribeDocks } from "@/lib/labs/dock-stack"
import { cn } from "@/lib/utils"

// The header's free areas. A workspace inside the panel portals its tab bar into `tabs` and its primary
// action into `end` (see LabContainerWorkspace), so the panel needs one bar, not a title bar over a tab
// bar. Both are null when the header has no room (collapsed to a side strip) or no panel is around.
interface ConsoleHeaderSlots {
  tabs: HTMLElement | null
  end: HTMLElement | null
  /** Connection status, shown in the floating session pill when `actions` is set. */
  status: HTMLElement | null
}
const noopSubscribe = () => () => {}

const ConsoleHeaderSlotContext = createContext<ConsoleHeaderSlots>({
  tabs: null,
  end: null,
  status: null,
})
export const useConsoleHeaderSlots = () => useContext(ConsoleHeaderSlotContext)

export const LAB_CONSOLE_DEFAULT_HEIGHT = 340
export const LAB_CONSOLE_COLLAPSED_HEIGHT = 44

const MIN_SIZE = 220
const MAX_SIZE_RATIO = 0.85

type Position = "bottom" | "right"

interface LabFixedConsoleProps {
  title: string
  children: ReactNode
  onHeightChange?: (px: number) => void
  /**
   * Which edges this panel may dock to, in preference order — the first
   * entry is the initial position. Defaults to both, starting bottom. Pass
   * a single entry to lock the panel there and hide the move-to-X toggle
   * (e.g. LessonCompilerToggle restricts this to ["right"] when
   * FEATURES.LESSON_COMPILER_BOTTOM_DOCK is off for the org).
   */
  positions?: Position[]
  /** Shows a close button in the header when the panel has an owning open/close toggle (e.g. LessonCompilerToggle). Omit for panels that are always mounted, like the main lab workspace console. */
  onClose?: () => void
  /** Session controls (a lab's timer and End Lab), shown in a small pill floating at the bottom right, above the console, not in the bar. */
  actions?: ReactNode
}

// Google Cloud Shell style: a full-viewport panel pinned to an edge of the
// browser window (bottom by default, or the right side via the dock toggle).
// Rendered via a portal to <body> so it escapes the article/sidebar layout
// instead of being boxed into the page's own scroll column. The free edge is
// drag-resizable; the chevron collapses it to just its header bar.
export function LabFixedConsole({
  title,
  children,
  onHeightChange,
  positions = ["bottom", "right"],
  onClose,
  actions,
}: LabFixedConsoleProps) {
  // Remembered per-axis so swapping edges restores each axis's own last-used
  // size instead of carrying one number over between them (e.g. a wide
  // right-docked panel no longer hands its width to the bottom dock's
  // height, and vice versa).
  const [sizes, setSizes] = useState({
    bottom: LAB_CONSOLE_DEFAULT_HEIGHT,
    right: LAB_CONSOLE_DEFAULT_HEIGHT,
  })
  const [layout, setLayout] = useState<{
    position: Position
    collapsed: boolean
  }>(() => ({
    position: positions[0] ?? "bottom",
    collapsed: false,
  }))
  const [slots, setSlots] = useState<ConsoleHeaderSlots>({
    tabs: null,
    end: null,
    status: null,
  })
  const setTabsSlot = useCallback(
    (tabs: HTMLElement | null) => setSlots((s) => (s.tabs === tabs ? s : { ...s, tabs })),
    [],
  )
  const setEndSlot = useCallback((end: HTMLElement | null) => setSlots((s) => (s.end === end ? s : { ...s, end })), [])
  const setStatusSlot = useCallback(
    (status: HTMLElement | null) => setSlots((s) => (s.status === status ? s : { ...s, status })),
    [],
  )
  const drag = useRef<{ start: number; startSize: number } | null>(null)
  const dockId = useId()
  // Distance from the edge when another panel docked to the same edge first (see lib/labs/dock-stack).
  const offset = useSyncExternalStore(
    subscribeDocks,
    () => dockOffset(dockId),
    () => 0,
  )
  // False on the server and during hydration, so a lesson SSR'd with a running lab doesn't mismatch the portal.
  const isMounted = useSyncExternalStore(
    noopSubscribe,
    () => true,
    () => false,
  )
  const isRight = layout.position === "right"
  const canTogglePosition = positions.length > 1
  const size = sizes[layout.position]

  function setSize(next: number) {
    setSizes((s) => ({ ...s, [layout.position]: next }))
  }

  function onDragStart(e: PointerEvent<HTMLDivElement>) {
    drag.current = { start: isRight ? e.clientX : e.clientY, startSize: size }
    e.currentTarget.setPointerCapture(e.pointerId)
  }

  function onDragMove(e: PointerEvent<HTMLDivElement>) {
    if (!drag.current) return
    const pointer = isRight ? e.clientX : e.clientY
    const delta = drag.current.start - pointer
    const maxSize = (isRight ? window.innerWidth : window.innerHeight) * MAX_SIZE_RATIO
    const next = Math.min(maxSize, Math.max(MIN_SIZE, drag.current.startSize + delta))
    setSize(next)
    if (!isRight) onHeightChange?.(next)
  }

  function onDragEnd() {
    drag.current = null
  }

  function toggleCollapsed() {
    setLayout((l) => {
      const collapsed = !l.collapsed
      if (l.position === "bottom") onHeightChange?.(collapsed ? LAB_CONSOLE_COLLAPSED_HEIGHT : size)
      return { ...l, collapsed }
    })
  }

  function togglePosition() {
    if (!canTogglePosition) return
    setLayout((l) => ({
      ...l,
      position: l.position === "bottom" ? "right" : "bottom",
    }))
  }

  if (!isMounted) return null

  // Collapsing always shrinks to a slim bar on whichever edge the panel is
  // docked to (bottom -> short bar, right -> narrow bar). The header can't
  // fit its horizontal title row inside a 44px-wide strip, so the collapsed
  // header drops the title and stacks just the icon buttons vertically.
  const resolvedSize = layout.collapsed ? LAB_CONSOLE_COLLAPSED_HEIGHT : size
  const collapsedRight = layout.collapsed && isRight

  // Reserves this panel's share of the docked edge (lib/labs/dock-stack sums
  // every panel on an edge into the <html> var globals.css pads the page
  // by), so the page can scroll its last lines / right column out from under
  // the panels. Inline ref re-runs on every render, so the reservation tracks
  // resize, collapse and re-dock; cleanup releases it on unmount.
  const reserveEdge = (node: HTMLDivElement | null) => {
    if (!node) return
    setDock(dockId, layout.position, resolvedSize)
    return () => removeDock(dockId)
  }

  // A plain header button on both docks, so the bar reads as one row of controls.
  const CollapseIcon = isRight
    ? layout.collapsed
      ? ChevronLeft
      : ChevronRight
    : layout.collapsed
      ? ChevronUp
      : ChevronDown
  const collapseToggle = (
    <Button
      aria-label={layout.collapsed ? "Expand panel" : "Collapse panel"}
      className="h-8 w-8"
      size="icon"
      variant="ghost"
      onClick={toggleCollapsed}
    >
      <CollapseIcon aria-hidden className="h-3.5 w-3.5" />
    </Button>
  )

  // Arrow-to-edge icon names the destination: where the panel will go, not where it is.
  const positionToggle = canTogglePosition && (
    <Button
      aria-label={isRight ? "Move to bottom" : "Move to right side"}
      className="h-8 w-8"
      size="icon"
      title={isRight ? "Move to bottom" : "Move to right side"}
      variant="ghost"
      onClick={togglePosition}
    >
      {isRight ? (
        <ArrowDownToLine aria-hidden className="h-3.5 w-3.5" />
      ) : (
        <ArrowRightToLine aria-hidden className="h-3.5 w-3.5" />
      )}
    </Button>
  )

  return createPortal(
    <>
      {actions && (
        // Same floating pill as ActiveLabsBar, lifted above this console so it never covers the bar.
        <div
          className="fixed right-4 z-sticky hidden h-12 items-center gap-3 rounded-xl border border-success/30 bg-accent pl-4 pr-2 md:flex"
          style={{ bottom: offset + resolvedSize + 16 }}
        >
          <div className="flex items-center empty:hidden" ref={setStatusSlot} />
          <span aria-hidden className="h-5 w-px bg-border" />
          {actions}
        </div>
      )}
      <div
        className={cn(
          "fixed z-sticky hidden bg-card md:flex",
          isRight
            ? "inset-y-0 right-0 flex-row border-l border-border w-[var(--lab-console-size)]"
            : "inset-x-0 bottom-0 flex-col border-t border-border h-[var(--lab-console-size)] safe-bottom",
        )}
        ref={reserveEdge}
        style={
          {
            "--lab-console-size": `${resolvedSize}px`,
            [isRight ? "right" : "bottom"]: offset,
          } as React.CSSProperties
        }
      >
        {!layout.collapsed && (
          <div
            aria-label={isRight ? "Resize panel" : "Resize console"}
            className={cn(
              "shrink-0 touch-none bg-transparent transition-colors duration-fast hover:bg-primary/30",
              isRight ? "h-full w-1 cursor-ew-resize" : "h-1 w-full cursor-ns-resize",
            )}
            role="separator"
            onPointerDown={onDragStart}
            onPointerMove={onDragMove}
            onPointerUp={onDragEnd}
          />
        )}
        <div className="flex min-h-0 min-w-0 flex-1 flex-col">
          <div
            className={cn(
              "group flex shrink-0 items-center gap-2 px-3",
              collapsedRight ? "h-full w-11 flex-col justify-center px-0 py-3" : "h-11",
            )}
          >
            {!collapsedRight && (
              <>
                <TerminalSquare
                  aria-hidden
                  className="h-3.5 w-3.5 shrink-0 text-muted-foreground group-has-[[data-console-tabs]]:hidden"
                />
                <span className="truncate text-xs font-medium text-foreground group-has-[[data-console-tabs]]:hidden">
                  {title}
                </span>
                <div className="flex h-full min-w-0 flex-1 items-center empty:hidden" ref={setTabsSlot} />
              </>
            )}
            {!collapsedRight && (
              // Primary action (e.g. Check) a workspace portals in.
              <div className="ml-auto flex shrink-0 items-center empty:hidden" ref={setEndSlot} />
            )}
            <div className={cn("flex shrink-0 items-center gap-1", collapsedRight && "flex-col")}>
              {positionToggle}
              {collapseToggle}
              {onClose && (
                <Button aria-label="Close panel" className="h-8 w-8" size="icon" variant="ghost" onClick={onClose}>
                  <X aria-hidden className="h-3.5 w-3.5" />
                </Button>
              )}
            </div>
          </div>
          <div className={cn("min-h-0 flex-1", layout.collapsed && "hidden")}>
            <ConsoleHeaderSlotContext.Provider value={slots}>{children}</ConsoleHeaderSlotContext.Provider>
          </div>
        </div>
      </div>
    </>,
    document.body,
  )
}
