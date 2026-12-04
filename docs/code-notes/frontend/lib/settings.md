# frontend/lib/settings

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## mcp-setup-prompt.ts

### `export function sanitizeBrandName(raw: string | null): string {`

The doc route is public and has no org context, so the brand name travels in
the query string; keep it to a short, plain label before it reaches the doc.

### `export function buildSetupPrompt(origin: string, brandName: string): string {`

The one line the user pastes into their AI tool.

### `export function buildAgentSetupDoc(connectorUrl: string, isLocalConnector: boolean, bra...`

Instructions an AI coding tool fetches (app/agent-setup.md) to register the
connector itself. The OAuth approval stays a manual browser step.
