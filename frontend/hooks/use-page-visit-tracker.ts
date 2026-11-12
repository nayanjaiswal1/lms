"use client"

import { useEffect, useRef } from "react"
import { recordVisitsAction } from "@/lib/finder/visit-actions"
import { matchNavHref } from "@/lib/finder/visits"

const FLUSH_MS = 5000
const MAX_PAGES_PER_REQUEST = 20

// Counts opens of menu pages and reports them in one batched request: after a quiet FLUSH_MS, and when the tab hides.
// A failed report is dropped (ponytail: visit counts are best-effort, so no retry queue).
export function usePageVisitTracker(pathname: string, hrefs: readonly string[]) {
  const counts = useRef(new Map<string, number>())
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined)
  const hrefsRef = useRef(hrefs)

  useEffect(() => {
    hrefsRef.current = hrefs
  })

  const flush = useRef(() => {
    clearTimeout(timer.current)
    timer.current = undefined
    const visits = [...counts.current].slice(0, MAX_PAGES_PER_REQUEST).map(([path, count]) => ({ path, count }))
    counts.current.clear()
    if (visits.length > 0) void recordVisitsAction(visits)
  })

  useEffect(() => {
    const send = flush.current
    const onHide = () => {
      if (document.visibilityState === "hidden") send()
    }
    document.addEventListener("visibilitychange", onHide)
    return () => {
      document.removeEventListener("visibilitychange", onHide)
      send()
    }
  }, [])

  useEffect(() => {
    const href = matchNavHref(pathname, hrefsRef.current)
    if (!href) return
    counts.current.set(href, (counts.current.get(href) ?? 0) + 1)
    timer.current ??= setTimeout(flush.current, FLUSH_MS)
  }, [pathname])
}
