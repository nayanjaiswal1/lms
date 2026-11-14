"use client"

import { useEffect, useRef, useState } from "react"
import type { PathItem } from "@/lib/server/paths"
import { itemIdFromRowId, onRevealRow, ROW_PREFIX } from "@/lib/paths/row-id"

export interface RevealRequest {
  itemId: string
  n: number
}

// The grid's rows live in a shadow DOM, so getElementById can't reach them: take finder jumps (and #path-row-<id> on load)
// for items this view holds, run `onFocus` (highlight) and return a request the grid table scrolls to.
// The group's accordion opens itself through useRevealRow.
export function useGridRowReveal(items: PathItem[], onFocus: (itemId: string) => void): RevealRequest | null {
  const [reveal, setReveal] = useState<RevealRequest | null>(null)
  const latest = useRef({ items, onFocus })

  useEffect(() => {
    latest.current = { items, onFocus }
  })

  useEffect(() => {
    function take(rowId: string): boolean {
      const itemId = itemIdFromRowId(rowId)
      if (!latest.current.items.some((i) => i.id === itemId)) return false
      latest.current.onFocus(itemId)
      setReveal((r) => ({ itemId, n: (r?.n ?? 0) + 1 }))
      return true
    }
    const hash = window.location.hash.slice(1)
    if (hash.startsWith(ROW_PREFIX)) take(hash)
    return onRevealRow(take)
  }, [])

  return reveal
}
