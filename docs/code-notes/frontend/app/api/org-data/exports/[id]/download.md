# frontend/app/api/org-data/exports/[id]/download

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## route.ts

### `import { type NextRequest, NextResponse } from "next/server";`

GET /api/org-data/exports/<id>/download — the org's export zip. The browser
cannot reach the Go API with the session itself, so this forwards the cookie
and streams the zip through. Owner permission, tenant scope, expiry and the
audit entry are all enforced by the backend.
