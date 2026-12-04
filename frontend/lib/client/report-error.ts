interface ReportableError {
  message: string
  stack?: string
  digest?: string
}

const ENDPOINT = "/api/client-errors"

const reported = new WeakSet<object>()

export function reportClientError(error: ReportableError): void {
  if (reported.has(error)) return
  reported.add(error)
  const body = JSON.stringify({
    message: error.message,
    stack: error.stack,
    digest: error.digest,
    route: window.location.pathname,
    release: process.env.NEXT_PUBLIC_APP_VERSION,
  })
  try {
    if (navigator.sendBeacon(ENDPOINT, new Blob([body], { type: "application/json" }))) return
  } catch {
  }
  void fetch(ENDPOINT, { method: "POST", headers: { "Content-Type": "application/json" }, body, keepalive: true }).catch(
    () => undefined,
  )
}
