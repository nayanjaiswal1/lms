// Target of the k8s probes and compose healthchecks, excluded from proxy.ts's matcher. It answers only "is this
// Next.js server serving requests": no rendering and no backend call, so a slow or down backend cannot take frontend
// pods out of service or get them restarted.
export function GET(): Response {
  return new Response("ok", { headers: { "Cache-Control": "no-store" } });
}
