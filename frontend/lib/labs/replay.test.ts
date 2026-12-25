import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test"
import { createReplay } from "@/lib/labs/replay"
import type { RecordingEvent } from "@/lib/labs/sharing"

const EVENTS: RecordingEvent[] = [
  [0, "r", "90x20", "a"],
  [100, "o", "one ", "a"],
  [150, "o", "other terminal", "b"],
  [900, "o", "two ", "a"],
]

function rig() {
  let text = ""
  let size = ""
  let clock = 0
  const replay = createReplay(EVENTS, () => clock)
  replay.subscribe(() => undefined)
  replay.open({
    write: (data) => (text += String(data)),
    resize: (cols, rows) => (size = `${cols}x${rows}`),
    reset: () => (text = ""),
    onInput: () => undefined,
  })
  const pass = (ms: number) => {
    clock += ms
    vi.advanceTimersByTime(50)
  }
  return { replay, pass, text: () => text, size: () => size }
}

describe("createReplay", () => {
  beforeEach(() => void vi.useFakeTimers())
  afterEach(() => void vi.useRealTimers())

  it("shows only what had happened by each moment, forwards and backwards", () => {
    const r = rig()
    r.replay.seek(500)
    expect(r.text()).toBe("one ")
    expect(r.size()).toBe("90x20")
    r.replay.seek(900)
    expect(r.text()).toBe("one two ")
    r.replay.seek(50)
    expect(r.text()).toBe("")
  })

  it("plays at the chosen speed, stops at the end and starts over", () => {
    const r = rig()
    r.replay.setSpeed(4)
    r.replay.toggle()
    r.pass(100)
    expect(r.replay.getSnapshot()).toMatchObject({ position: 400, playing: true })
    expect(r.text()).toBe("one ")
    r.pass(1000)
    expect(r.replay.getSnapshot()).toMatchObject({ position: 900, playing: false })
    expect(r.text()).toBe("one two ")
    r.replay.toggle()
    expect(r.replay.getSnapshot()).toMatchObject({ position: 0, playing: true })
    expect(r.text()).toBe("")
  })

  it("keeps the terminals of one session apart", () => {
    const r = rig()
    r.replay.seek(900)
    r.replay.setTerminal("b")
    expect(r.replay.terminals).toEqual(["a", "b"])
    expect(r.text()).toBe("other terminal")
  })
})
