import type { RecordingEvent, TerminalScreen, TerminalSource } from "@/lib/labs/sharing"

const TICK_MS = 50

interface ReplayState {
  position: number
  playing: boolean
  speed: number
  terminal: string
}

export interface Replay extends TerminalSource {
  duration: number
  terminals: string[]
  getSnapshot: () => ReplayState
  subscribe: (listener: () => void) => () => void
  toggle: () => void
  seek: (ms: number) => void
  setSpeed: (speed: number) => void
  setTerminal: (terminal: string) => void
}

export function createReplay(events: RecordingEvent[], now: () => number = () => performance.now()): Replay {
  const terminals = [...new Set(events.map((event) => event[3]))]
  const duration = events.reduce((max, [ms]) => Math.max(max, ms), 0)
  let state: ReplayState = { position: 0, playing: false, speed: 1, terminal: terminals[0] ?? "" }
  let track = events.filter((event) => event[3] === state.terminal)
  let next = 0
  let screen: TerminalScreen | null = null
  let timer: ReturnType<typeof setInterval> | null = null
  let last = 0
  const listeners = new Set<() => void>()

  function update(patch: Partial<ReplayState>) {
    state = { ...state, ...patch }
    listeners.forEach((listener) => listener())
  }

  function show(position: number) {
    for (let event = track[next]; screen && event && event[0] <= position; event = track[++next]) {
      if (event[1] === "o") {
        screen.write(event[2])
        continue
      }
      const [cols, rows] = event[2].split("x").map(Number)
      if (cols && rows) screen.resize(cols, rows)
    }
  }

  function repaint(position: number) {
    next = 0
    screen?.reset()
    show(position)
  }

  function pause() {
    if (timer) clearInterval(timer)
    timer = null
  }

  function tick() {
    const at = now()
    const position = Math.min(state.position + (at - last) * state.speed, duration)
    last = at
    show(position)
    if (position >= duration) pause()
    update({ position, playing: position < duration })
  }

  function play() {
    if (state.position >= duration) {
      repaint(0)
      update({ position: 0 })
    }
    last = now()
    timer = setInterval(tick, TICK_MS)
    update({ playing: true })
  }

  return {
    duration,
    terminals,
    getSnapshot: () => state,
    subscribe: (listener) => {
      listeners.add(listener)
      return () => {
        listeners.delete(listener)
        if (listeners.size > 0) return
        pause()
        state = { ...state, playing: false }
      }
    },
    toggle: () => {
      if (!state.playing) {
        play()
        return
      }
      pause()
      update({ playing: false })
    },
    seek: (ms) => {
      if (ms < state.position) repaint(ms)
      else show(ms)
      last = now()
      update({ position: ms })
    },
    setSpeed: (speed) => update({ speed }),
    setTerminal: (terminal) => {
      track = events.filter((event) => event[3] === terminal)
      repaint(state.position)
      update({ terminal })
    },
    open: (opened) => {
      screen = opened
      repaint(state.position)
      return () => {
        if (screen === opened) screen = null
      }
    },
  }
}

export function formatClock(ms: number): string {
  const seconds = Math.floor(ms / 1000)
  return `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, "0")}`
}
