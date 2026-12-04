# frontend/app/api/org-reports/export

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## route.ts

### `import { type NextRequest, NextResponse } from "next/server";`

GET /api/org-reports/export — the learner report as a CSV download. The
browser cannot reach the Go API with the session itself, so this forwards the
cookie and streams the backend's CSV through. Permission, rate limit and
tenant scope are all enforced by the backend; only known filters are passed.
