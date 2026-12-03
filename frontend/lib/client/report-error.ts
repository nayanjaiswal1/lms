// Sends a crash from an error boundary to POST /api/client-errors. The backend
// scrubs and bounds the payload again; this side only sends what is needed to
// find the failure: message, stack, Next's digest, the pathname (no query
// string) and the build. No user data, cookies or tokens are attached.
interface ReportableError {
  message: string
  stack?: string
  digest?: string
}

const ENDPOINT = "/api/client-errors"

// A boundary can re-render the same error several times; report each once.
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
  // Reporting must never throw into the page that is already broken.
  try {
    if (navigator.sendBeacon(ENDPOINT, new Blob([body], { type: "application/json" }))) return
  } catch {
    // fall through to fetch
  }
  void fetch(ENDPOINT, { method: "POST", headers: { "Content-Type": "application/json" }, body, keepalive: true }).catch(
    () => undefined,
  )
}
