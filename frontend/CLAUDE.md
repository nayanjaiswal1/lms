# Frontend Rules (Non-Negotiable)

Rationale for non-obvious rules (z-index, `min-w-0`): [docs/frontend-gotchas.md](../docs/frontend-gotchas.md). Read only when a rule is unclear.

UX skills (`/frontend-design`, `/ui-ux-pro-max`): use only for UX patterns, a11y, interaction timing, chart choice. Ignore their colors/typography; use tokens below.

## Design — Forge Palette

Cool slate surfaces, white cards. `--primary` blue (light `#2B4BAB`, dark `#93A8EA`): buttons, CTAs, links, progress. Focus ring `--ring` follows `--primary` (theme + accent setting), never a fixed colour. Base font 14px (`html` 87.5%). `--ai` cyan: AI panels, hints, generated content. Primary = human, cyan = AI. Never mix. Card, popover, secondary and sidebar text all use the page's slate ink; never add a warm grey.

Type scale (px at the 14px root; `@theme static` in `globals.css`): `text-xs` 12, `text-sm` 13, `text-base` 14 (body), `text-lg` 16, `text-xl` 18, `text-2xl` 22. 12px is the floor. Line height comes from the size; no fixed leading on `p`. Headings take a role class, never a size or weight utility:
- page title: `<PageHeader>` or `.page-title` (22, 18 on phones) = bare `h1`
- section or card title: `.section-title` (16) = bare `h2`
- item, sub-section or small-panel title: `.subsection-title` (14) = bare `h3`; bare `h4` is 13
- small uppercase label: `.section-label` (12); mono labels use `font-mono text-xs uppercase tracking-wider`
- marketing headings (`components/landing/`) and the Focus Wall wordmark have their own scale

AI content: `.ai-surface` panel, `.ai-badge` chip.

Banned (lint rules `design-system/heading-type` and `design-system/tokens-only` in `eslint-rules/design-system.mjs`, run by `bun run lint`; disabling needs a reason). They catch heading sizes and weights, raw palette classes, `dark:` and `text-[Npx]`; the hex and `style` items below are by review:
- `text-/bg-amber-*` → `primary`; `text-/bg-cyan-*` → `ai`
- `text-gray-*`, `bg-zinc-*`, raw shades → `text-foreground`, `text-muted-foreground`, `bg-muted`
- `bg-white`, `text-black` → `bg-background`, `text-foreground`
- `bg-[#fff]`, `text-[#...]` → add CSS var in `globals.css`
- `dark:*` → never; `.dark` + CSS vars handle it
- `style={{ color }}` → CSS var; inline style only for dynamic `--var`

Page intro: title and subtitle always go through `<PageHeader title description>` (element for inline links), never a loose `<p>` after it; the header groups them (`gap-1`) and its own padding separates them from the content, so the title-to-subtitle gap stays smaller than subtitle-to-content. Spacing: card `p-5`, already inside `.card-base/-raised/-interactive`, so add only `p-4` for compact tiles or `p-0` for edge-to-edge content, and no `rounded-*` on a card; input `px-3 py-2.5`; button `px-5 py-2.5`; page gutter `.page-container`. Radius: `--radius-sm` badge, `md` input, `lg` card, `xl` feature card. Contrast ≥4.5:1 on page, card, muted and own 10% tint verified for `--primary`, `--ai`, `--muted-foreground`, `--success`, `--warning`, `--destructive`, `--expert`; re-check before changing a token. A colour with a fixed meaning (status, difficulty) gets its own token, never `--primary`: the accent setting can make it white, like body text. Motion: `duration-fast/normal/slow` (120/200/350ms), `ease-smooth` hover, honor `prefers-reduced-motion`, no bounce/spring. Every switcher (segmented toggle, view/mode switch) animates its active indicator: a pill that slides to the active item (`.segmented` / `.segmented-pill` with `--i` / `.segmented-item`), never a static background swap. Z-index: named layers only (`z-raised`10 < `z-sticky`200 < `z-overlay`300 < `z-modal`400 < `z-dropdown`450 < `z-toast`500), never `z-[N]`; popper components must out-rank `z-modal`.

## Theming

Tokens only in `app/globals.css` (`:root`/`.dark`, `next-themes`). New color: `:root` + `.dark` + `@theme`, then semantic class. Theme toggle only in Settings (`AppearanceSection`), never headers/layouts. Fonts: `--font-plus-jakarta` (UI), `--font-jetbrains-mono` (code), never `font-geist-*`. PWA: `app/manifest.ts` `theme_color` must match `--primary`, the `themeColor` in `app/layout.tsx` must match `--background`; icons in `public/icons/` (maskable: logo in 80% safe zone).

Scoped rules (auto-load by path): `.claude/rules/frontend-responsive.md`, `frontend-data.md`, `frontend-gating.md`.

## Reuse, don't reimplement (`globals.css`)

`.app-shell/-sidebar/-main/-header/-content` `.bottom-nav(-item)` `.touch-target` `.table-responsive` `.stack-sm/md/lg` `.grid-responsive(-2/-4)` `.grid-stats` `.modal-responsive` `.safe-top/-bottom/-left/-right/-x/-y/-inset` `.page-container(-sm)` `.page-header` `.page-title` `.section-title` `.subsection-title` `.section-label` `.card-base/-raised/-interactive` `.ai-surface` `.ai-badge` `.mastery-*` `.difficulty-*` `.progress-track/-fill` `.segmented(-pill/-item)` `.form-stack` `.card-grid` `.prose-content` `.empty-state` `.divider-label` `.kbd` `.skeleton`. Same multi-class string twice → named utility. `globals.css` = tokens/base/cross-feature only; component CSS stays local. Base `h1`–`h4`, `p`, `a`, `code`, `body` styled globally; never per component.

## Code Rules

- Lint: `bun run lint:strict` (zero warnings). Bans `fetch()` in `useEffect`; flags arbitrary Tailwind values
- Forms: react-hook-form + zod, no `useState` for fields. Schema above component, `z.infer` type, errors `<FormMessage />`, pending `useFormStatus()`. Repeated Field/Item/Label/Control/Message → `<FormInputField />` (`components/ui/`) for text/email/password; new control shape → new typed primitive. No config-driven forms for fixed API contracts
- Structure: `components/<feature>/`, `app/(app)/<feature>/`, `lib/<feature>/`. Promote to `components/shared/` only when unrelated feature reuses (`<CodeEditor>`, `<AccessGate>`, `<BrandMark>`, `<WithFeature>`). `eslint-plugin-boundaries`: cross-feature import needs commented allow-listed edge in `boundaries/dependencies`
- UI: `components/ui/` shadcn primitives only (no raw `<input>/<button>/<select>/<textarea>`). Variants via `cva()`, callers pass `variant`/`size`. `cn()` for classNames. Extract shared component before global utility
- Components: ≤300 lines, ≤2 `useState` (else hook/URL params), no `useEffect` (use server components, `use()`, SWR/React Query, URL state), one per file, props interface above
- `"use client"` only for browser APIs/handlers/hooks; leaf-level, never whole layout/page
- TS: no `any` (`unknown` + narrow / zod infer), no `!` unless provably non-null, named exports except Next pages/layouts
- URL state (search/filters/sort/page/open modal) via `nuqs`; refresh restores UI
- Tabs / section switchers / kind filters are path segments (`/settings/profile/preferences`, `/paths/new/generate`), never `?tab=` / `?kind=`: one `page.tsx` per tab (or `[[...tab]]` validated against a list, `notFound()` otherwise), links from `ROUTES`, old query links `redirect()` to the path. Query params are only for search, sort, filters inside a tab, pagination cursors and modals
- Saving user changes: queue them, never fire a request per click. `lib/paths/save-queue.ts` (batches of progress changes → one `POST /api/progress/bulk`) and `lib/debounced-saver.ts` (merges a settings-like record; skips values already saved) debounce ~400-500 ms, keep one request in flight, flush when the tab hides. Show the result at once from a function that mirrors the backend rules (`lib/paths/progress-ops.ts`), keep the server's answer on screen until fresh page data arrives (no flicker), and on failure toast and roll back. Remembered choices (view, grouping) are saved on the account, not `localStorage`
- `vendor/notion-table` is a copy of the component's own source repo: fix it there, then copy it in; never edit only the vendored file
- Tests: only for logic that can break (state/date rules, queue ordering, failure paths); skip trivial rendering and duplicate cases
- Files: `kebab-case.tsx`, PascalCase components, `@/` alias only, no barrel `index.ts`, route paths in `lib/routes.ts`
- Next: `next/image` (with `sizes`), `next/link`, `next/font`, `notFound()`, `redirect()`. Monaco/React Flow/TipTap/Recharts via `dynamic(..., {ssr:false})`. Toasts: Sonner only
- Options: no hardcoded option lists in components. Static → `lib/constants.ts`; per-org/user → fetch server-side, pass `options: {label, value}[]` as props
- A11y: semantic HTML, `aria-label` on icon-only buttons, never override shadcn focus ring/keyboard nav


## Anonymous-viewable routes

One address serves signed-in and signed-out visitors (e.g. `/paths`, `/paths/<slug>`); never a separate `/public/...` copy. To open a route: (1) add it to `PUBLIC_VIEW_ROUTES` in `lib/public-view.ts` (the proxy then lets cookie-less visitors in and `AdaptiveShell` in the layout gives them the slim public shell: no sidebar, breadcrumb or search); (2) make the page `<ViewerSwitch anonymous={...} member={...} />` (`components/shared/viewer-switch.tsx`, session via `getCurrentUser()`); (3) in the anonymous body do the real access check with `apiGetPublic` (Data Cache) and `redirect` to `/login?next=` or `notFound()` when the item is not public. Authorization stays server-side; the list only skips the login wall.

<!-- BEGIN:nextjs-agent-rules -->

# This is NOT the Next.js you know

This version has breaking changes — APIs, conventions, and file structure may all differ from your training data. Read the relevant guide in `node_modules/next/dist/docs/` (resolved from this file's directory; in monorepos the `next` package may not be visible from the repo root) before writing any code. Heed deprecation notices.

This block is written and re-added by `next dev` — verify at `node_modules/next/dist/server/lib/generate-agent-files.js`. Removing it from a diff only re-creates the uncommitted change; committing it with your work keeps the tree clean.

<!-- END:nextjs-agent-rules -->
