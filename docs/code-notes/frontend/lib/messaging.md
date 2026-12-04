# frontend/lib/messaging

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function getSimilarFAQsAction(`

Thin server-action wrapper: client components cannot call "server-only"
read helpers directly, so this bridges the client-side debounced search
in ask-question.tsx to lib/server/messaging.ts's getSimilarFAQs.
