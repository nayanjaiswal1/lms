import { LAB_PROXY_WS_URL } from "@/lib/labs/preview-url"
import type { TerminalScreen, TerminalSource } from "@/lib/labs/sharing"

const RECONNECT_MS = [1000, 2000, 4000, 8000] as const
const KEEP_BYTES = 256 * 1024
const ENDED_CLOSE_CODE = 4410

interface WatchMessage {
  kind: "state" | "output" | "resize" | "snapshot" | "closed"
  can_write?: boolean
  terminal?: string
  data?: string
  cols?: number
  rows?: number
}

interface SharedTerminal {
  cols: number
  rows: number
  chunks: Uint8Array[]
  bytes: number
}

export interface WatchState {
  status: "connecting" | "connected" | "ended" | "failed"
  canWrite: boolean
  terminals: string[]
  selected: string | null
}

export interface WatchConnection extends TerminalSource {
  getSnapshot: () => WatchState
  subscribe: (listener: () => void) => () => void
  select: (terminal: string) => void
  retry: () => void
}

const INITIAL: WatchState = { status: "connecting", canWrite: false, terminals: [], selected: null }

function decode(data: string | undefined): Uint8Array {
  return data ? Uint8Array.from(atob(data), (c) => c.charCodeAt(0)) : new Uint8Array()
}

export function createWatchConnection(mint: () => Promise<string | null>, onEnded: () => void): WatchConnection {
  let state = INITIAL
  let socket: WebSocket | null = null
  let timer: ReturnType<typeof setTimeout> | null = null
  let attempts = 0
  let run = 0
  let screen: TerminalScreen | null = null
  const terminals = new Map<string, SharedTerminal>()
  const listeners = new Set<() => void>()

  function update(patch: Partial<WatchState>) {
    state = { ...state, ...patch }
    listeners.forEach((listener) => listener())
  }

  function paint() {
    const terminal = state.selected ? terminals.get(state.selected) : undefined
    if (!screen || !terminal) return
    screen.reset()
    if (terminal.cols > 0) screen.resize(terminal.cols, terminal.rows)
    terminal.chunks.forEach((chunk) => screen?.write(chunk))
  }

  function select(selected: string) {
    update({ selected })
    paint()
  }

  function closeTerminal(id: string) {
    terminals.delete(id)
    const open = [...terminals.keys()]
    update({ terminals: open })
    const next = open.at(-1)
    if (state.selected === id && next) select(next)
  }

  function receive(message: WatchMessage) {
    if (message.kind === "state") {
      update({ status: "connected", canWrite: message.can_write ?? false })
      return
    }
    const id = message.terminal
    if (!id) return
    if (message.kind === "closed") {
      closeTerminal(id)
      return
    }
    const known = terminals.get(id)
    const terminal = known && message.kind !== "snapshot" ? known : { cols: 0, rows: 0, chunks: [], bytes: 0 }
    terminals.set(id, terminal)
    if (!known) update({ terminals: [...terminals.keys()] })

    const visible = state.selected === id
    const { cols = 0, rows = 0 } = message
    if (cols > 0 && (cols !== terminal.cols || rows !== terminal.rows)) {
      Object.assign(terminal, { cols, rows })
      if (visible) screen?.resize(cols, rows)
    }
    const data = decode(message.data)
    if (data.length > 0) {
      terminal.chunks.push(data)
      terminal.bytes += data.length
      while (terminal.bytes > KEEP_BYTES && terminal.chunks.length > 1) terminal.bytes -= terminal.chunks.shift()?.length ?? 0
    }
    if (!state.selected || !terminals.has(state.selected)) select(id)
    else if (visible && message.kind === "snapshot") paint()
    else if (visible && data.length > 0) screen?.write(data)
  }

  function lost() {
    const delay = RECONNECT_MS[attempts]
    attempts += 1
    update({ status: delay === undefined ? "failed" : "connecting", canWrite: false })
    if (delay !== undefined) timer = setTimeout(() => void connect(), delay)
  }

  async function connect() {
    const mine = ++run
    const token = await mint()
    if (mine !== run) return
    if (!token) {
      onEnded()
      lost()
      return
    }
    const ws = new WebSocket(`${LAB_PROXY_WS_URL}/attach`, ["mf-lab", token])
    socket = ws
    terminals.clear()
    update({ terminals: [], selected: null })
    ws.onmessage = (event: MessageEvent<string>) => {
      if (socket !== ws) return
      attempts = 0
      receive(JSON.parse(event.data) as WatchMessage)
    }
    ws.onclose = (event) => {
      if (socket !== ws) return
      socket = null
      if (event.code !== ENDED_CLOSE_CODE) {
        lost()
        return
      }
      update({ status: "ended", canWrite: false })
      onEnded()
    }
  }

  function retry() {
    attempts = 0
    update({ status: "connecting" })
    void connect()
  }

  return {
    getSnapshot: () => state,
    select,
    retry,
    subscribe: (listener) => {
      listeners.add(listener)
      if (listeners.size === 1) void connect()
      return () => {
        listeners.delete(listener)
        if (listeners.size > 0) return
        if (timer) clearTimeout(timer)
        run += 1
        const open = socket
        socket = null
        open?.close()
      }
    },
    open: (next) => {
      screen = next
      paint()
      next.onInput((data) => {
        if (state.canWrite && state.selected && socket?.readyState === WebSocket.OPEN) {
          socket.send(JSON.stringify({ terminal: state.selected, data }))
        }
      })
      return () => {
        if (screen === next) screen = null
      }
    },
  }
}
