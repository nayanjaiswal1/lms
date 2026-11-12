"use client"

import { useEffect, useRef } from "react"
import type { ItemGroup } from "@/lib/paths/group-items"
import { onRevealRow, pathRowId, scrollToRow } from "@/lib/paths/row-id"

// Opens the group that holds a requested row, then scrolls to it. Handles both the finder asking while on the page
// and arriving with #path-row-<id> in the URL (a collapsed group has no row in the DOM for the browser to jump to).
export function useRevealRow(groups: ItemGroup[], openGroup: (label: string) => void) {
  const latest = useRef({ groups, openGroup })

  useEffect(() => {
    latest.current = { groups, openGroup }
  })

  useEffect(() => {
    function reveal(rowId: string): boolean {
      const { groups: gs, openGroup: open } = latest.current
      const group = gs.find((g) => g.items.some((i) => pathRowId(i.id) === rowId))
      if (!group) {
        // Not grouped (a flat list): the row is simply on the page, or this view has none.
        if (!document.getElementById(rowId)) return false
        requestAnimationFrame(() => scrollToRow(rowId))
        return true
      }
      open(group.label)
      // The group's rows mount on the next paint; a second pass settles rows that size themselves as they render.
      requestAnimationFrame(() => {
        scrollToRow(rowId)
        requestAnimationFrame(() => document.getElementById(rowId)?.scrollIntoView({ block: "center" }))
      })
      return true
    }
    const hash = window.location.hash.slice(1)
    if (hash.startsWith("path-row-")) reveal(hash)
    return onRevealRow(reveal)
  }, [])
}
