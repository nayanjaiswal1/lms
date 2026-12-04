import type { Highlight } from "@/lib/server/highlights"

function escapeAttr(value: string): string {
  return value
    .replace(/&/g, "&amp;")
    .replace(/"/g, "&quot;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
}

function findOccurrences(text: string, needle: string): number[] {
  const lowerText = text.toLowerCase()
  const lowerNeedle = needle.toLowerCase()
  const indices: number[] = []
  let from = 0
  while (true) {
    const idx = lowerText.indexOf(lowerNeedle, from)
    if (idx === -1) return indices
    indices.push(idx)
    from = idx + lowerNeedle.length
  }
}

function wrapOccurrence(text: string, highlight: Highlight, idx: number): string {
  const before = text.slice(0, idx)
  const match = text.slice(idx, idx + highlight.selected_text.length)
  const after = text.slice(idx + highlight.selected_text.length)
  const titleAttr = highlight.note ? ` title="${escapeAttr(highlight.note)}"` : ""

  return `${before}<mark data-mf-highlight class="bg-primary/20 text-foreground rounded-sm px-px cursor-help"${titleAttr}>${match}</mark>${after}`
}

export function markHighlightsInHtml(html: string, highlights: Highlight[], segmentIndex: number): string {
  const targets = highlights
    .filter((h) => h.saved_for_revision && h.selected_text.trim().length > 0)
    .filter((h) => h.position_start === null || h.position_start === segmentIndex)
    .map((h) => ({ highlight: h, occurrence: h.position_start === segmentIndex ? (h.position_end ?? 0) : 0 }))
    .sort((a, b) => b.highlight.selected_text.length - a.highlight.selected_text.length)

  if (targets.length === 0) return html

  const consumed = new Map<Highlight, number>()

  return html
    .split(/(<[^>]+>)/g)
    .map((token) => {
      if (token.startsWith("<")) return token

      let marked: string | null = null
      for (const { highlight, occurrence } of targets) {
        const seen = consumed.get(highlight) ?? 0
        const positions = findOccurrences(token, highlight.selected_text)
        const localIndex = occurrence - seen
        if (marked === null && localIndex >= 0 && localIndex < positions.length) {
          marked = wrapOccurrence(token, highlight, positions[localIndex])
        }
        consumed.set(highlight, seen + positions.length)
      }
      return marked ?? token
    })
    .join("")
}
