export const RESTART_COMMAND = "mf-svc restart-workspace"

export const RESTART_NOTE =
  "The app runs without auto-reload. After you edit code, restart it from the terminal with"

interface TicketMeta {
  severity: string | null
  reporter: string | null
  body: string
}

const META_LINE = /^\s*(?:[-*]\s+)?(?:\*\*|__)?(severity|reporter)(?:\*\*|__)?\s*:\s*(?:\*\*|__)?\s*(.+?)\s*$/i

export function parseTicketMeta(brief: string): TicketMeta {
  const meta: Record<string, string> = {}
  let inFence = false
  const kept = brief.split("\n").filter((line) => {
    if (line.trimStart().startsWith("```")) inFence = !inFence
    if (inFence) return true
    const match = META_LINE.exec(line)
    if (!match) return true
    meta[match[1].toLowerCase()] ??= match[2].replace(/\*\*|__/g, "")
    return false
  })
  return {
    severity: meta.severity ?? null,
    reporter: meta.reporter ?? null,
    body: kept.join("\n").trim(),
  }
}
