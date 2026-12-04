"use client"

import { useQueryState } from "nuqs"
import { useHighlightFlow } from "@/hooks/use-highlight-flow"
import { captureContextFromSelection } from "@/lib/highlights/context"
import { HighlightPopup } from "./highlight-popup"
import { ExplanationPanel } from "./explanation-panel"
import type { Highlight, HighlightSourceType } from "@/lib/server/highlights"

interface HighlightProviderProps {
  children: React.ReactNode
  sourceType: HighlightSourceType
  sourceId: string
  initialHighlights?: Highlight[]
  moduleTitle: string
  lessonUrl: string
}

function findSegmentAnchor(range: Range, text: string): { segmentIndex: number; occurrence: number } | null {
  const startNode = range.startContainer
  const startEl = startNode.nodeType === Node.ELEMENT_NODE ? (startNode as Element) : startNode.parentElement
  const segmentEl = startEl?.closest("[data-segment-index]")
  if (!segmentEl) return null

  const segmentIndex = Number(segmentEl.getAttribute("data-segment-index"))
  if (Number.isNaN(segmentIndex)) return null

  const preRange = document.createRange()
  preRange.selectNodeContents(segmentEl)
  preRange.setEnd(range.startContainer, range.startOffset)
  const before = preRange.toString().toLowerCase()
  const needle = text.toLowerCase()

  let occurrence = 0
  let from = 0
  while (true) {
    const idx = before.indexOf(needle, from)
    if (idx === -1) break
    occurrence++
    from = idx + needle.length
  }

  return { segmentIndex, occurrence }
}

export function HighlightProvider({
  children,
  sourceType,
  sourceId,
  initialHighlights = [],
  moduleTitle,
  lessonUrl,
}: HighlightProviderProps) {
  const [lessonPanel] = useQueryState("lessonPanel")
  const {
    selection,
    existing,
    response,
    savedForRevision,
    note,
    isLoading,
    onTextSelected,
    onSaveRevision,
    onExplain,
    onToggleSaved,
    onClose,
  } = useHighlightFlow(sourceType, sourceId, initialHighlights)

  function handleMouseUp(e: React.MouseEvent) {
    if ((e.target as HTMLElement).closest('[role="dialog"]')) return
    if ((e.target as HTMLElement).closest("[data-no-highlight]")) return

    const sel = window.getSelection()
    if (!sel || sel.isCollapsed || sel.rangeCount === 0) return

    const text = sel.toString()
    if (text.trim().length < 3) return

    const range = sel.getRangeAt(0)
    const viewportRect = range.getBoundingClientRect()
    const rect = {
      top: viewportRect.top + window.scrollY,
      left: viewportRect.left + window.scrollX,
      width: viewportRect.width,
    }

    const contextSnippet = captureContextFromSelection(text.trim())
    const sourceUrl = window.location.pathname
    const anchor = findSegmentAnchor(range, text.trim())

    onTextSelected(text, rect, contextSnippet, sourceUrl, anchor?.segmentIndex ?? null, anchor?.occurrence ?? null)
  }

  function handleKeyDown(e: React.KeyboardEvent) {
    if (e.target !== e.currentTarget) return
    if (e.key === "Enter" || e.key === " ") {
      e.preventDefault()
    }
  }

  return (
    <div
      // eslint-disable-next-line jsx-a11y/prefer-tag-over-role -- wrapper exists to host free text selection (onMouseUp) over arbitrary lesson content that nests interactive panels/textarea; a native <button> would block text selection and nest interactive elements (invalid HTML)
      role="button"
      tabIndex={0}
      onKeyDown={handleKeyDown}
      onMouseUp={handleMouseUp}
    >
      {children}

      {selection && !response && !lessonPanel && (
        <HighlightPopup
          alreadySaved={existing?.saved_for_revision ?? false}
          anchor={selection}
          initialNote={existing?.note ?? ""}
          isLoading={isLoading}
          key={selection.text}
          onClose={onClose}
          onExplain={onExplain}
          onSave={onSaveRevision}
        />
      )}

      {response && !lessonPanel && (
        <ExplanationPanel
          initialNote={note}
          isLoading={isLoading}
          key={response.highlight_id}
          lessonUrl={lessonUrl}
          moduleTitle={moduleTitle}
          response={response}
          savedForRevision={savedForRevision}
          onClose={onClose}
          onToggleSaved={onToggleSaved}
        />
      )}
    </div>
  )
}
