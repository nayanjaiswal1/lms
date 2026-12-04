"use client"

import { useEffect, useRef, useState } from "react"
import type { PathItem } from "@/lib/server/paths"
import { itemIdFromRowId, onRevealRow, ROW_PREFIX } from "@/lib/paths/row-id"

export interface RevealRequest {
  itemId: string
  n: number
}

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
