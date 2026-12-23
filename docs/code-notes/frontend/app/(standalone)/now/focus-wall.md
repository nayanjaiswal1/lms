# frontend/app/(standalone)/now/focus-wall

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## page.tsx

### `import { FocusWallPageContent } from "@/components/focus-wall/focus-wall-page-content";`

/now/focus-wall: the Focus Wall inside the (standalone) shell, reached
from the TaskSwitch icon on /now. A real route (not an intercept of
/focus-wall), so a refresh or a shared link keeps the standalone view.
/focus-wall (app/(app)/focus-wall/page.tsx) stays the sidebar-shell entry
used from /plan.
