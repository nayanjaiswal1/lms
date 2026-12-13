# frontend/app/last-visited/reset

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## route.ts

### `export async function GET(): Promise<never> {`

Target of the "Back to home" button on the error panel (the 404 page links home directly). The proxy records a page
before it renders, so a 404/403 page can become the "last visited" landing.
Forget it here (this browser's cookie and the synced copy for other devices)
so the next landing falls back to the dashboard instead of the same error.

### `await apiAction("PATCH", "/api/profile/me", { last_page: ROUTES.DASHBOARD });`

Best effort: the cookie is already cleared; a failed sync only matters on another device.
