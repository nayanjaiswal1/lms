"use client"

import "@xterm/xterm/css/xterm.css"
import { useTerminalSource } from "@/hooks/use-terminal-source"
import type { TerminalSource } from "@/lib/labs/sharing"

interface TerminalScreenProps {
  source: TerminalSource
  label: string
}

export function TerminalScreen({ source, label }: TerminalScreenProps) {
  const attach = useTerminalSource(source)
  return (
    <section aria-label={label} className="overflow-auto rounded-lg bg-terminal p-4">
      <div className="w-max" ref={attach} />
    </section>
  )
}
