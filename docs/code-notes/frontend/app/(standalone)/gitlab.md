# frontend/app/(standalone)/gitlab

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## layout.tsx

### `import { Suspense } from "react";`

GitLab planning & tasks (Auto Expand Board) — carries its own Stitch
identity (Inter, slate/blue + Material issues palette) scoped under .ae in
planning.css, with its own sidebar (lg+) and bottom nav (<lg).
The shell renders synchronously (sidebar user streams in) so this route's
own loading.tsx shows inside it instead of the app-wide fallback. The
access guard lives in each page.tsx.
