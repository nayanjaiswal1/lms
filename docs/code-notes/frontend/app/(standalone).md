# frontend/app/(standalone)

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## layout.tsx

### `export default async function StandaloneLayout({ children }: { children: React.ReactNode }) {`

Routes here (What Now?, Board, GitLab planning; Habits moved into the app shell in #816) are self-contained
side-tools with their own visual identity — deliberately outside the app
shell, no sidebar/bottom-nav chrome. They share one slim site header
(brand link back to the dashboard plus the user menu, one --header-height
tall) so no page is a dead end. Auth is still enforced by proxy.ts; each page does
its own server-side entitlement guard where needed. The header is not sticky
(each page has its own sticky toolbar at top-0); pages size themselves to
`100dvh - --header-height` (main, GitLab layout, What Now? `.wn-scope`, Focus
Wall) so short pages do not scroll by the header height.
