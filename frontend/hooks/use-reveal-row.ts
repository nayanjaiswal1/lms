"use client"

import { useEffect, useRef } from "react"
import type { ItemGroup } from "@/lib/paths/group-items"
import { onRevealRow, pathRowId, scrollToRow } from "@/lib/paths/row-id"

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
        if (!document.getElementById(rowId)) return false
        requestAnimationFrame(() => scrollToRow(rowId))
        return true
      }
      open(group.label)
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
