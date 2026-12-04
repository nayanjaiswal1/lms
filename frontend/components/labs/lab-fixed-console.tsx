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
import { Button } from "@nayanjaiswal1/kit/ui/button"
import { LabSessionPill } from "@/components/labs/lab-session-pill"
import { dockOffset, removeDock, setDock, subscribeDocks } from "@/lib/labs/dock-stack"
import { cn } from "@/lib/utils"

interface ConsoleHeaderSlots {
  tabs: HTMLElement | null
  end: HTMLElement | null
  status: HTMLElement | null
}
const noopSubscribe = () => () => {}

const ConsoleHeaderSlotContext = createContext<ConsoleHeaderSlots>({
  tabs: null,
  end: null,
  status: null,
})
export const useConsoleHeaderSlots = () => useContext(ConsoleHeaderSlotContext)

const LAB_CONSOLE_DEFAULT_HEIGHT = 340
const LAB_CONSOLE_COLLAPSED_HEIGHT = 44

const MIN_SIZE = 220
const MAX_SIZE_RATIO = 0.85

type Position = "bottom" | "right"

interface LabFixedConsoleProps {
  title: string
  children: ReactNode
  onHeightChange?: (px: number) => void
  positions?: Position[]
  onClose?: () => void
  actions?: ReactNode
}

export function LabFixedConsole({
  title,
  children,
  onHeightChange,
  positions = ["bottom", "right"],
  onClose,
  actions,
}: LabFixedConsoleProps) {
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
  const offset = useSyncExternalStore(
    subscribeDocks,
    () => dockOffset(dockId),
    () => 0,
  )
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

  const resolvedSize = layout.collapsed ? LAB_CONSOLE_COLLAPSED_HEIGHT : size
  const collapsedRight = layout.collapsed && isRight

  const reserveEdge = (node: HTMLDivElement | null) => {
    if (!node) return
    setDock(dockId, layout.position, resolvedSize)
    return () => removeDock(dockId)
  }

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
        <LabSessionPill bottom={offset + resolvedSize + 16} statusRef={setStatusSlot}>
          {actions}
        </LabSessionPill>
      )}
      <div
        className={cn(
          "fixed z-sticky hidden bg-card overscroll-contain md:flex",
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
          <hr
            aria-label={isRight ? "Resize panel" : "Resize console"}
            className={cn(
              "my-0 shrink-0 touch-none bg-transparent border-0 transition-colors duration-fast hover:bg-primary/30",
              isRight ? "h-full w-1 cursor-ew-resize" : "h-1 w-full cursor-ns-resize",
            )}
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
