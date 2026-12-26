import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test"
import { createWatchConnection } from "@/lib/labs/watch-connection"

class FakeSocket {
  static OPEN = 1
  static opened: FakeSocket[] = []
  readyState = 1
  sent: string[] = []
  onmessage?: (event: { data: string }) => void
  onclose?: (event: { code: number }) => void
  constructor() {
    FakeSocket.opened.push(this)
  }
  send(data: string) {
    this.sent.push(data)
  }
  close() {
    this.readyState = 3
  }
  receive(message: Record<string, unknown>) {
    this.onmessage?.({ data: JSON.stringify(message) })
  }
}

async function rig() {
  const onEnded = vi.fn()
  const mint = vi.fn(async () => "token")
  const connection = createWatchConnection(mint, onEnded)
  let text = ""
  let type: (data: string) => void = () => undefined
  connection.open({
    write: (data) => (text += new TextDecoder().decode(data as Uint8Array)),
    resize: () => undefined,
    reset: () => (text = ""),
    onInput: (listener) => (type = listener),
  })
  const unsubscribe = connection.subscribe(() => undefined)
  await vi.advanceTimersByTimeAsync(0)
  return { connection, mint, onEnded, unsubscribe, text: () => text, type: (d: string) => type(d) }
}

const latest = () => {
  const socket = FakeSocket.opened.at(-1)
  if (!socket) throw new Error("no socket")
  return socket
}

describe("createWatchConnection", () => {
  beforeEach(() => {
    FakeSocket.opened = []
    vi.useFakeTimers()
    vi.stubGlobal("WebSocket", FakeSocket)
  })
  afterEach(() => {
    vi.useRealTimers()
    vi.unstubAllGlobals()
  })

  it("keeps each terminal's output and shows it on switching", async () => {
    const r = await rig()
    latest().receive({ kind: "snapshot", terminal: "a", data: btoa("one "), cols: 80, rows: 24 })
    latest().receive({ kind: "snapshot", terminal: "b", data: btoa("two ") })
    latest().receive({ kind: "output", terminal: "b", data: btoa("more") })
    expect(r.text()).toBe("one ")
    r.connection.select("b")
    expect(r.text()).toBe("two more")
    latest().receive({ kind: "closed", terminal: "b" })
    expect(r.connection.getSnapshot()).toMatchObject({ terminals: ["a"], selected: "a" })
    expect(r.text()).toBe("one ")
  })

  it("sends keys only while typing is allowed", async () => {
    const r = await rig()
    latest().receive({ kind: "snapshot", terminal: "a", data: "" })
    r.type("x")
    latest().receive({ kind: "state", can_write: true })
    r.type("y")
    latest().receive({ kind: "state", can_write: false })
    r.type("z")
    expect(latest().sent).toEqual([JSON.stringify({ terminal: "a", data: "y" })])
  })

  it("reconnects after a drop but not after the learner ends it", async () => {
    const r = await rig()
    latest().onclose?.({ code: 1006 })
    await vi.advanceTimersByTimeAsync(1000)
    expect(r.mint).toHaveBeenCalledTimes(2)
    latest().onclose?.({ code: 4410 })
    await vi.advanceTimersByTimeAsync(60_000)
    expect(r.mint).toHaveBeenCalledTimes(2)
    expect(r.onEnded).toHaveBeenCalledOnce()
    expect(r.connection.getSnapshot().status).toBe("ended")
  })

  it("opens one socket when it is subscribed again while a token is on its way", async () => {
    const connection = createWatchConnection(async () => "token", () => undefined)
    connection.subscribe(() => undefined)()
    connection.subscribe(() => undefined)
    await vi.advanceTimersByTimeAsync(0)
    expect(FakeSocket.opened).toHaveLength(1)
  })
})
