# frontend/app/agent-setup.md

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## route.ts

### `export function GET(request: Request) {`

Public, cookie-less (listed in proxy.ts PUBLIC_EXACT_PATHS): the instructions an
AI coding tool fetches when the user pastes the one-line prompt from
Settings -> Integrations. Holds only the public connector URL, no user data.

### `headers: { "Content-Type": "text/plain; charset=utf-8" },`

text/plain, not text/markdown: ChatGPT's page reader rejects text/markdown.
