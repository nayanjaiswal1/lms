"use client"

import { useRef, useState, useCallback, useEffect } from "react"
import type { Terminal as XTerm } from "@xterm/xterm"
import type { FitAddon as XFitAddon } from "@xterm/addon-fit"
import { useRouter } from "next/navigation"
import { mintWSTokenAction } from "@/app/(app)/labs/[labId]/actions"
import { isLabSessionGone } from "@/lib/labs"
import { useLabProvisioning } from "@/lib/labs/provisioning-context"
import { getEditorSettings, subscribeEditorSettings } from "@/lib/labs/editor-settings"
import { LAB_PROXY_WS_URL } from "@/lib/labs/preview-url"
import { finalCloseMessage, isFinalMintStatus } from "@/lib/labs/terminal-retry"

interface UseLabTerminalOptions {
 sessionId: string
}

interface UseLabTerminalReturn {
 containerRef: (node: HTMLDivElement | null) => void
 isConnected: boolean
 hasGivenUp: boolean
 giveUpReason: string | null
 reconnectManually: () => void
 sendText: (text: string) => void
}

const RECONNECT_DELAYS = [1000, 2000, 4000, 8000] as const

interface ConnState {
 connected: boolean
 gaveUp: boolean
 giveUpReason: string | null
}
const DISCONNECTED: ConnState = { connected: false, gaveUp: false, giveUpReason: null }

const MINT_FAILED_MESSAGE = "Couldn't start the terminal."

const TTYD_INPUT = "0"
const TTYD_RESIZE = "1"
const TTYD_OUTPUT = "0"
const TTYD_OUTPUT_BYTE = TTYD_OUTPUT.charCodeAt(0)

export function useLabTerminal({
 sessionId,
}: UseLabTerminalOptions): UseLabTerminalReturn {
 const router = useRouter()
 const { clear: clearSession } = useLabProvisioning()
 const [connState, setConnState] = useState<ConnState>(DISCONNECTED)
 const [containerNode, setContainerNode] = useState<HTMLDivElement | null>(null)
 const containerRef = useCallback((node: HTMLDivElement | null) => {
 setContainerNode(node)
 }, [])
 const reconnectFnRef = useRef<(() => void) | null>(null)
 const reconnectCountRef = useRef(0)
 const wsRef = useRef<WebSocket | null>(null)
 const termRef = useRef<XTerm | null>(null)

 const reconnectManually = useCallback(() => {
 reconnectCountRef.current = 0
 setConnState((prev) => ({ ...prev, gaveUp: false, giveUpReason: null }))
 reconnectFnRef.current?.()
 }, [])

 const sendText = useCallback((text: string) => {
 if (wsRef.current?.readyState === WebSocket.OPEN) {
 wsRef.current.send(TTYD_INPUT + text)
 }
 }, [])

 useEffect(() => {
 if (!containerNode) return

 let disposed = false
 let reconnectTimeout: ReturnType<typeof setTimeout> | null = null
 let resizeDebounce: ReturnType<typeof setTimeout> | null = null
 let resizeObserver: ResizeObserver | null = null

 let term: XTerm | null = null
 let fit: XFitAddon | null = null

 const unsubscribeSettings = subscribeEditorSettings(() => {
 if (!term || disposed) return
 term.options.fontSize = getEditorSettings().fontSize
 fit?.fit()
 if (wsRef.current?.readyState === WebSocket.OPEN) {
 wsRef.current.send(
 TTYD_RESIZE + JSON.stringify({ columns: term.cols, rows: term.rows }),
 )
 }
 })

 const scheduleReconnect = () => {
 if (disposed) return
 const delay = RECONNECT_DELAYS[reconnectCountRef.current]
 if (delay === undefined) {
 setConnState({ connected: false, gaveUp: true, giveUpReason: null })
 return
 }
 reconnectCountRef.current += 1
 reconnectTimeout = setTimeout(connectWS, delay)
 }

 const connectWS = () => {
 if (disposed) return

 void mintWSTokenAction(sessionId).then((res) => {
 if (disposed) return
 if (!res.ok || !res.data) {
 if (isLabSessionGone(res.code)) {
 clearSession(sessionId)
 router.refresh()
 return
 }
 if (isFinalMintStatus(res.status)) {
 setConnState({ connected: false, gaveUp: true, giveUpReason: res.error ?? MINT_FAILED_MESSAGE })
 return
 }
 scheduleReconnect()
 return
 }

 const ws = new WebSocket(`${LAB_PROXY_WS_URL}/ws`, ["mf-lab", res.data.session_token])
 wsRef.current = ws
 ws.binaryType = "arraybuffer"
 attachWSHandlers(ws)
 })
 }

 const attachWSHandlers = (ws: WebSocket) => {
 const isCurrent = () => !disposed && wsRef.current === ws

 ws.onopen = () => {
 if (!isCurrent()) {
 ws.close()
 return
 }
 setConnState({ connected: true, gaveUp: false, giveUpReason: null })

 ws.send(
 JSON.stringify({
 AuthToken: "",
 columns: term?.cols ?? 80,
 rows: term?.rows ?? 24,
 }),
 )
 }

 ws.onmessage = (e: MessageEvent) => {
 if (!isCurrent()) return
 reconnectCountRef.current = 0
 if (e.data instanceof ArrayBuffer) {
 const bytes = new Uint8Array(e.data)
 if (bytes.length > 0 && bytes[0] === TTYD_OUTPUT_BYTE) {
 term?.write(bytes.subarray(1))
 }
 return
 }
 const data = e.data as string
 if (data.length > 0 && data[0] === TTYD_OUTPUT) {
 term?.write(data.slice(1))
 }
 }

 ws.onclose = (e: CloseEvent) => {
 if (!isCurrent()) return
 const finalMessage = finalCloseMessage(e.code)
 if (finalMessage) {
 setConnState({ connected: false, gaveUp: true, giveUpReason: finalMessage })
 return
 }
 setConnState((prev) => ({ ...prev, connected: false }))
 scheduleReconnect()
 }

 ws.onerror = () => {
 ws.close()
 }
 }

 reconnectFnRef.current = () => {
 reconnectCountRef.current = 0
 wsRef.current?.close()
 if (reconnectTimeout) {
 clearTimeout(reconnectTimeout)
 reconnectTimeout = null
 }
 connectWS()
 }

 const init = async () => {
 if (!containerNode || disposed) return

 const { Terminal } = await import("@xterm/xterm")
 const { FitAddon } = await import("@xterm/addon-fit")
 const { WebLinksAddon } = await import("@xterm/addon-web-links")

 if (disposed || !containerNode) return

 term = new Terminal({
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
 })

 termRef.current = term
 fit = new FitAddon()
 term.loadAddon(fit)
 term.loadAddon(new WebLinksAddon())
 term.open(containerNode)
 fit.fit()

 term.onData((data) => {
 if (wsRef.current?.readyState === WebSocket.OPEN) {
 wsRef.current.send(TTYD_INPUT + data)
 }
 })

 term.attachCustomKeyEventHandler((e) => {
 if (e.type === "keydown" && (e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "v") {
 return false
 }
 return true
 })

 resizeObserver = new ResizeObserver(() => {
 if (resizeDebounce) clearTimeout(resizeDebounce)
 resizeDebounce = setTimeout(() => {
 if (!fit || !term || disposed) return
 fit.fit()
 if (wsRef.current?.readyState === WebSocket.OPEN) {
 wsRef.current.send(
 TTYD_RESIZE + JSON.stringify({ columns: term.cols, rows: term.rows }),
 )
 }
 }, 150)
 })

 resizeObserver.observe(containerNode)

 connectWS()
 }

 void init()

 return () => {
 disposed = true
 unsubscribeSettings()
 reconnectFnRef.current = null
 if (reconnectTimeout) clearTimeout(reconnectTimeout)
 if (resizeDebounce) clearTimeout(resizeDebounce)
 resizeObserver?.disconnect()
 wsRef.current?.close()
 termRef.current?.dispose()
 termRef.current = null
 setConnState(DISCONNECTED)
 }
 }, [sessionId, containerNode, clearSession, router])

 return {
 containerRef,
 isConnected: connState.connected,
 hasGivenUp: connState.gaveUp,
 giveUpReason: connState.giveUpReason,
 reconnectManually,
 sendText,
 }
}
