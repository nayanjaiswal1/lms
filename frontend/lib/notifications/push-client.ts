import { deletePushSubscriptionAction, savePushSubscriptionAction } from "@/app/(app)/settings/preferences/actions"

export type PushStatus = "unsupported" | "denied" | "on" | "off"

const SW_URL = "/sw.js"

function supported(): boolean {
  return typeof window !== "undefined" && "serviceWorker" in navigator && "PushManager" in window && "Notification" in window
}

async function existingSubscription(): Promise<PushSubscription | null> {
  const reg = await navigator.serviceWorker.getRegistration(SW_URL)
  return reg ? reg.pushManager.getSubscription() : null
}

let statusPromise: Promise<PushStatus> | null = null

export function pushStatus(): Promise<PushStatus> {
  statusPromise ??= (async () => {
    if (!supported()) return "unsupported"
    if (Notification.permission === "denied") return "denied"
    return (await existingSubscription()) ? "on" : "off"
  })().catch(() => "unsupported" as const)
  return statusPromise
}

function applicationServerKey(base64url: string): Uint8Array<ArrayBuffer> {
  const padded = (base64url + "=".repeat((4 - (base64url.length % 4)) % 4)).replace(/-/g, "+").replace(/_/g, "/")
  const raw = atob(padded)
  const bytes = new Uint8Array(new ArrayBuffer(raw.length))
  for (let i = 0; i < raw.length; i++) bytes[i] = raw.charCodeAt(i)
  return bytes
}

export async function turnOnPush(publicKey: string): Promise<{ status: PushStatus; error?: string }> {
  if (!supported()) return { status: "unsupported" }
  const permission = await Notification.requestPermission()
  if (permission !== "granted") return { status: permission === "denied" ? "denied" : "off" }
  const reg = await navigator.serviceWorker.register(SW_URL)
  await navigator.serviceWorker.ready
  const sub =
    (await reg.pushManager.getSubscription()) ??
    (await reg.pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: applicationServerKey(publicKey) }))
  const result = await savePushSubscriptionAction(sub.toJSON())
  if (!result.ok) {
    await sub.unsubscribe()
    return { status: "off", error: result.error }
  }
  statusPromise = Promise.resolve("on")
  return { status: "on" }
}

export async function turnOffPush(): Promise<{ status: PushStatus; error?: string }> {
  const sub = await existingSubscription()
  if (sub) {
    const result = await deletePushSubscriptionAction(sub.endpoint)
    if (!result.ok) return { status: "on", error: result.error }
    await sub.unsubscribe()
  }
  statusPromise = Promise.resolve("off")
  return { status: "off" }
}
