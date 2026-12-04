# frontend/app/(standalone)

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## layout.tsx

### `export default function StandaloneLayout({ children }: { children: React.ReactNode }) {`

Routes here (What Now?, Habits) are self-contained side-tools with their
own visual identity — deliberately outside the app shell, no sidebar/
bottom-nav chrome. Auth is still enforced by proxy.ts; each page does
its own server-side entitlement guard where needed.
