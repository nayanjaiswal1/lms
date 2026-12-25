"use client"

import { useEffect, useState } from "react"
import type { Terminal as XTerm } from "@xterm/xterm"
import type { TerminalSource } from "@/lib/labs/sharing"
import { terminalOptions } from "@/lib/labs/terminal-options"

export function useTerminalSource(source: TerminalSource) {
  const [container, setContainer] = useState<HTMLDivElement | null>(null)

  useEffect(() => {
    if (!container) return
    let disposed = false
    let term: XTerm | null = null
    let release: (() => void) | null = null

    void import("@xterm/xterm").then(({ Terminal }) => {
      if (disposed) return
      const opened = new Terminal(terminalOptions())
      term = opened
      opened.open(container)
      release = source.open({
        write: (data) => opened.write(data),
        resize: (cols, rows) => opened.resize(cols, rows),
        reset: () => opened.reset(),
        onInput: (listener) => void opened.onData(listener),
      })
    })

    return () => {
      disposed = true
      release?.()
      term?.dispose()
    }
  }, [container, source])

  return setContainer
}
