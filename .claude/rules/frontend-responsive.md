---
paths:
  - "frontend/**/*.tsx"
  - "frontend/**/*.css"
---

## Responsive (day 1)

Breakpoints: `sm`640 2-col, `md`768 form rows, `lg`1024 sidebar + 3-col. Mobile-first (unprefixed first). `<lg`: 1-col + bottom-nav, sidebar = `.sidebar-drawer` (never icon rail). `lg+`: sidebar, no bottom-nav.
1. Touch targets ≥44px: `.touch-target` or `size="default"`
2. `h-dvh`/`min-h-dvh`, never `h-screen`; `w-full`, never `w-screen` (ESLint errors)
3. List tables (row = record) → `<ResponsiveTable>` (`components/ui/responsive-table.tsx`). Matrix/grid tables → `.table-responsive`. Every `<tr>` `whitespace-nowrap`; `whitespace-normal` only on specific `<td>`
4. Modals: `.modal-responsive` on `<DialogContent>`
5. Fixed-bottom elements need `env(safe-area-inset-bottom)` (`.bottom-nav`/`.app-header`/`.sidebar-drawer` already do). Never remove `viewport.viewportFit='cover'`
6. No bare `w-[Npx]`; use `w-full sm:w-[Npx]`
7. Grid/flex cell with code/slug/UUID/email: `min-w-0` on item + `truncate` or `break-all`
8. Banned: `overflow-x-hidden` on html/body, desktop-only styles, hand-written breakpoint grids duplicating `.grid-responsive*`
