# frontend/app/(standalone)/now

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## page.tsx

### `import type { Metadata } from "next";`

What Now? — a single-question room inside the mindforge shell.
The feature carries its own type stack (Besley / Albert Sans / Fragment
Mono) and scene tokens, all scoped under .wn-scope in now.css.

### `<TaskSwitch />`

Rendered after wn-root, not before: .wn-scope creates its own
stacking context for the scene background, which paints over an
earlier sibling even when that sibling is absolutely positioned
with z-index:auto (z-raised resolves to no-op here — see
task-switch.tsx). Later DOM order wins without relying on it.
