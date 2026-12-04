# frontend/app/healthz

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## route.ts

### `export function GET(): Response {`

Target of the k8s probes and compose healthchecks, excluded from proxy.ts's matcher. It answers only "is this
Next.js server serving requests": no rendering and no backend call, so a slow or down backend cannot take frontend
pods out of service or get them restarted.
