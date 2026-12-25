import type { ITerminalOptions } from "@xterm/xterm"
import { getEditorSettings } from "@/lib/labs/editor-settings"

export function terminalOptions(): ITerminalOptions {
  return {
    screenReaderMode: true,
    fontFamily: "var(--font-mono)",
    fontSize: getEditorSettings().fontSize,
    lineHeight: 2.1,
    letterSpacing: 0.7,
    cursorBlink: true,
    cursorStyle: "bar",
    scrollback: 5000,
    theme: {
      background: "#0a0a0a",
      foreground: "#e5e7eb",
      cursor: "#F59E0B",
      cursorAccent: "#0a0a0a",
      selectionBackground: "#F59E0B40",
      black: "#1c1c1c",
      red: "#f87171",
      green: "#4ade80",
      yellow: "#F59E0B",
      blue: "#60a5fa",
      magenta: "#c084fc",
      cyan: "#22D3EE",
      white: "#e5e7eb",
      brightBlack: "#52525b",
      brightRed: "#fca5a5",
      brightGreen: "#86efac",
      brightYellow: "#fbbf24",
      brightBlue: "#93c5fd",
      brightMagenta: "#d8b4fe",
      brightCyan: "#67e8f9",
      brightWhite: "#f5f5f5",
    },
  }
}
