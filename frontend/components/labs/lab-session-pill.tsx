"use client"

import { useRef, useState, type KeyboardEvent, type PointerEvent, type ReactNode } from "react"
import { GripVertical } from "lucide-react"
import { Button } from "@nayanjaiswal1/kit/ui/button"
import { cn } from "@/lib/utils"

const EDGE_GAP = 8
const KEY_STEP = 16

interface LabSessionPillProps {
  /** Resting distance from the window's bottom edge, in px (above a docked console). Omit to position with `className`. */
  bottom?: number
  /** Receives the node a workspace portals its connection status into; omit when `children` carry their own status. */
  statusRef?: (node: HTMLDivElement | null) => void
  /** Overrides the default desktop-only visibility and placement. */
  className?: string
  /** False drops the drag grip (the collapsed icon-only form has no room for it). Default true. */
  movable?: boolean
  /** Session controls: tasks, timer, End Lab. */
  children: ReactNode
}

// ponytail: the dragged offset lives in this component only, so it resets on reload; saving it on the account
// is the upgrade if people ask for it.
/** The running lab's floating session pill. Drag the grip (or focus it and use the arrow keys) to move it. */
export function LabSessionPill({ bottom, statusRef, className, movable = true, children }: LabSessionPillProps) {
  const [offset, setOffset] = useState({ x: 0, y: 0 })
  const pill = useRef<HTMLDivElement>(null)
  const lastPointer = useRef<{ x: number; y: number } | null>(null)

  // Shifts by (dx, dy), stopping at the window edges.
  function move(dx: number, dy: number) {
    const rect = pill.current?.getBoundingClientRect()
    if (!rect) return
    const clampedX = Math.min(Math.max(dx, EDGE_GAP - rect.left), window.innerWidth - EDGE_GAP - rect.right)
    const clampedY = Math.min(Math.max(dy, EDGE_GAP - rect.top), window.innerHeight - EDGE_GAP - rect.bottom)
    setOffset((o) => ({ x: o.x + clampedX, y: o.y + clampedY }))
  }

  function onPointerDown(e: PointerEvent<HTMLButtonElement>) {
    lastPointer.current = { x: e.clientX, y: e.clientY }
    e.currentTarget.setPointerCapture(e.pointerId)
  }

  function onPointerMove(e: PointerEvent<HTMLButtonElement>) {
    const last = lastPointer.current
    if (!last) return
    move(e.clientX - last.x, e.clientY - last.y)
    lastPointer.current = { x: e.clientX, y: e.clientY }
  }

  function onKeyDown(e: KeyboardEvent<HTMLButtonElement>) {
    const step: Record<string, [number, number]> = {
      ArrowLeft: [-KEY_STEP, 0],
      ArrowRight: [KEY_STEP, 0],
      ArrowUp: [0, -KEY_STEP],
      ArrowDown: [0, KEY_STEP],
    }
    const delta = step[e.key]
    if (!delta) return
    e.preventDefault()
    move(...delta)
  }

  return (
    <div
      className={cn(
        "fixed right-4 z-sticky hidden h-12 items-center gap-3 rounded-xl border border-border bg-secondary pl-1 pr-2 md:flex",
        className,
      )}
      ref={pill}
      style={{ bottom, transform: `translate(${offset.x}px, ${offset.y}px)` }}
    >
      {movable && (
        <Button
          aria-label="Move session controls"
          className="h-8 w-6 cursor-grab touch-none text-muted-foreground active:cursor-grabbing"
          size="icon"
          title="Drag to move"
          variant="ghost"
          onKeyDown={onKeyDown}
          onPointerDown={onPointerDown}
          onPointerMove={onPointerMove}
          onPointerUp={() => (lastPointer.current = null)}
        >
          <GripVertical aria-hidden className="h-4 w-4" />
        </Button>
      )}
      {statusRef && (
        <>
          <div className="flex items-center empty:hidden" ref={statusRef} />
          <span aria-hidden className="h-5 w-px bg-border" />
        </>
      )}
      {children}
    </div>
  )
}
