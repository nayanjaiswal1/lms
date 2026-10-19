# Frontend Rules (Non-Negotiable)

Deep rationale for non-obvious rules (z-index/Portal stacking, min-w-0 flex overflow, etc.) lives in [docs/frontend-gotchas.md](../docs/frontend-gotchas.md) — read it when a rule below doesn't make sense on its own, not by default.

## Design Skills

If a UX skill (`/frontend-design`, `/ui-ux-pro-max`) is installed, ignore its color/typography/design-system suggestions — use MindForge's tokens below. Use it only for UX patterns, accessibility, interaction timing, and chart selection.

## Design Identity — Forge Palette

| Role        | Light               | Dark                | Use for                                        |
| ----------- | ------------------- | ------------------- | ---------------------------------------------- |
| `--primary` | amber-700 `#B45309` | amber-400 `#F59E0B` | Buttons, progress, CTAs, streaks, focus rings  |
| `--ai`      | cyan-700 `#0E7490`  | cyan-400 `#22D3EE`  | AI panels, hints, generated content, AI badges |

Amber = human actions. Cyan = AI. Never mix.

**Banned (ESLint `no-restricted-syntax` enforces):**

| Banned                                 | Use instead                                                |
| -------------------------------------- | ---------------------------------------------------------- |
| `text-amber-*`, `bg-amber-*`           | `text-primary`, `bg-primary`                               |
| `text-cyan-*`, `bg-cyan-*`             | `text-ai`, `bg-ai`                                         |
| `text-gray-*`, `bg-zinc-*`, raw shades | `text-foreground`, `text-muted-foreground`, `bg-muted`     |
| `bg-white`, `text-black`               | `bg-background`, `text-foreground`                         |
| `bg-[#fff]`, `text-[#...]`             | Add a CSS var to `globals.css`                             |
| `dark:*`                               | Never — `.dark` class + CSS vars handle it                 |
| `style={{ color: '...' }}`             | CSS variable; inline style only for dynamic `--var` values |

Disabling any of these needs a written inline reason.

- Card padding `p-6`; compact selectable tiles (checkbox/chip rows) `p-4`; inputs `px-3 py-2.5`; buttons `px-5 py-2.5`; page gutter `.page-container` (`px-6 sm:px-8 lg:px-12`)
- Radius: `--radius-sm` badges, `--radius-md` inputs, `--radius-lg` cards, `--radius-xl` feature cards
- AI content: `.ai-surface` panel, `.ai-badge` chip — never amber
- Contrast is pre-verified (≥4.5:1) for `--primary`, `--ai`, `--muted-foreground`, `--success` — re-check at webaim.org/resources/contrastchecker before changing any token value
- Motion: `duration-fast/normal/slow` (120/200/350ms), `ease-smooth` for hover, wrap in `prefers-reduced-motion`. No bounce/spring — `.card-interactive` lift only
- Z-index: named layers only, `z-raised`(10) < `z-sticky`(200) < `z-overlay`(300) < `z-modal`(400) < `z-dropdown`(450) < `z-toast`(500). Never `z-[N]`. Popper-based components (Select/Dropdown/Tooltip/ContextMenu) must out-rank `z-modal` — see gotchas doc for why

## PWA Manifest & App Shell

`app/manifest.ts` and `app/layout.tsx`. Theme color (light `#B45309`, dark `#F59E0B`) must match `--primary`; never change `manifest.ts` colors without syncing `globals.css`. Icons live in `public/icons/` (maskable: logo inside 80% safe zone).

## Responsiveness (Day 1, not a follow-up)

Breakpoints: `sm` 640 (2-col), `md` 768 (side-by-side form rows), `lg` 1024 (**sidebar appears**, 3-col), `xl` 1280 (max-width containers).

Mobile-first: write the unprefixed style first, layer `sm:`/`md:`/`lg:` on top. Mobile (`<lg`) = 1-col + bottom-nav, no sidebar. Desktop (`lg+`) = sidebar + 3-col grid, no bottom-nav. Shell utilities: `.app-shell` / `.app-sidebar` / `.app-main` / `.app-header` / `.app-content` / `.bottom-nav`.

**Rules:**

1. Mobile-first — `flex-col` before `sm:flex-row`, `hidden` before `lg:flex`
2. Touch targets ≥44×44px (WCAG 2.5.5) — use `.touch-target` or `size="default"`, not shadcn's default `sm` button
3. `h-dvh`/`min-h-dvh`, never `h-screen` (ESLint error) — `100vh` hides content behind mobile Safari chrome
4. `w-full`, never `w-screen` (ESLint error) — overflows on scrollbar devices
5. List-style `<table>`s (one row = one record) are wrapped in `<ResponsiveTable>` (`components/ui/responsive-table.tsx`) — below `sm` each row renders as a labelled card, no horizontal scroll. Matrix/grid tables (habit grid, heatmaps, dynamic SQL results) keep plain `.table-responsive` scroll. Either way every `<tr>` has `whitespace-nowrap`; scope `whitespace-normal` to individual `<td>`s that must wrap
6. Modals: `.modal-responsive` on `<DialogContent>` — full-screen mobile, centered `sm+`
7. Safe-area insets for notched devices — `.bottom-nav`/`.app-header`/`.sidebar-drawer` handle it already; anything else fixed-bottom needs `padding-bottom: env(safe-area-inset-bottom)`
8. No bare `w-[Npx]` (ESLint warns) — always pair `w-full sm:w-[Npx]`
9. Sidebar on mobile = full drawer (`.sidebar-drawer` + `.sidebar-drawer-backdrop`), never a squished icon rail
10. Any grid/flex cell rendering a code/slug/UUID/email needs `min-w-0` on the item + `truncate` or `break-all` on the text, or it spills into the next cell — flex/grid items don't shrink below content width by default

**Banned:** `h-screen`, `w-screen`, bare `w-[Npx]`, `overflow-x-hidden` on html/body, desktop-only styles, `<tr>` without `whitespace-nowrap`, hand-written breakpoint-chain grids duplicating `.grid-responsive*`.

Reuse (don't reimplement): `.touch-target` `.table-responsive` `.stack-sm/md/lg` `.grid-responsive(-2/-4)` `.grid-stats` `.modal-responsive` `.safe-*`. `app/layout.tsx` sets `viewport.viewportFit = 'cover'` — never remove.

## Linter

`bun run lint:strict` for zero-warning CI (not `next lint`). Covers everything above plus: `fetch()` in `useEffect` banned, arbitrary Tailwind values flagged. Disabling a rule needs an inline `eslint-disable-next-line` comment with a reason.

## Theming

All tokens live in `app/globals.css` only (`:root` / `.dark`), wired via `next-themes` in `layout.tsx`. Theme switching lives only in Settings (`AppearanceSection` on the profile preferences tab) — never add a toggle to page headers or layouts. Fonts: `--font-plus-jakarta` (headings/UI), `--font-jetbrains-mono` (code/quiz options) — never `font-geist-*`. New color: add to `:root` + `.dark` + `@theme` block in `globals.css`, then reference by semantic class.

## Layout & Spacing (`globals.css` `@layer components`)

Reuse, don't reimplement: `.page-container(-sm)` `.page-header` `.page-title` `.section-title` `.card-base/-raised/-interactive` `.ai-surface` `.ai-badge` `.mastery-*` `.difficulty-*` `.progress-track/-fill` `.form-stack` `.card-grid` `.prose-content` `.empty-state` `.divider-label` `.kbd` `.skeleton`. Same multi-class string twice → promote to a named utility in `globals.css`.

## Typography

Base element styles (`h1`–`h4`, `p`, `a`, `code`, `body`) are set globally in `@layer base`. Never re-style them per component.

## Forms

- Extract repeated `FormField`+`FormItem`+`FormLabel`+`FormControl`+`FormMessage` into `<FormInputField />` (`components/ui/`) for text/email/password
- New control shape (select/checkbox/radio/date/file) → new typed primitive, don't overload `<FormInputField />`
- Don't turn a fixed API contract into a config-driven form just to cut JSX lines
- react-hook-form + zod always, no raw `useState` for fields. Schema above component: `const Schema = z.object({...})`, type via `z.infer`. Errors via `<FormMessage />`. Pending state via `useFormStatus()`

## Feature-Based Organization

`components/<feature>/`, `app/(app)/<feature>/`, `lib/<feature>/`. Promote to `components/shared/` only when an unrelated feature reuses it. Enforced by `eslint-plugin-boundaries` — cross-feature imports need an explicit allow-listed edge in `boundaries/dependencies` with a comment, not a workaround import.

## Shared Components (`components/shared/`)

`<CodeEditor>` (lazy Monaco), `<AccessGate>`, `<BrandMark>`, `<WithFeature>`.

## Design System

- `components/ui/` (shadcn) primitives only — no raw `<input>`/`<button>`/`<select>`/`<textarea>`
- No style props — variants via `cva()`, callers pass `variant`/`size` not classes
- `cn()` from `lib/utils` for className merging, never string concat
- `globals.css` = tokens/base/cross-feature utilities only; component-specific CSS stays in the component or a colocated CSS module
- Extract a shared component before promoting styling to a global utility

## Component Constraints

Max 300 lines/file (split into sub-components/hooks). Max 2 `useState`/component (else a custom hook or URL params). No `useEffect` — server components, `use()`, SWR/React Query, or URL state instead. One component per file. Props interface above the component.

## `"use client"` Discipline

Only for browser APIs/handlers/hooks. Everything else is a Server Component. Keep client boundaries leaf-level — never a whole layout/page.

## TypeScript

No `any` (use `unknown` + narrow, or infer from zod). No `!` unless provably non-null. Named exports except Next.js pages/layouts.

## URL-Driven UI State

Search/filters/sort/page/open-modal live in the URL via `nuqs`, not `useSearchParams` or `useState`. Refresh must restore exact UI state.

## Data Fetching & Mutations

Fetch in Server Components, pass down as props. Loading/error via `<Suspense>` + `error.tsx`, shadcn `<Skeleton>` (hand-authored per route in `loading.tsx`, no auto-skeleton tooling) — no `isLoading` booleans, no spinners. Mutations via server actions only, named `<verb><Noun>Action`. Errors returned as state, never thrown. `useActionState` consumes results.

## Server-Side API Calls (`lib/server/api.ts`)

All server-side fetches go through these — never raw `fetch()` with manual auth headers:

- `apiGet<T>(path)` — server component reads, throws to `error.tsx`
- `apiPost<T>(path, payload)` — one-shot POSTs, throws
- `apiAction<T>(method, path, payload?, extraHeaders?)` — server actions, returns `ActionResult<T>`, never throws (`extraHeaders` for one-off headers like `Idempotency-Key`, don't add new positional params instead)
- `apiUpload<T>(path, formData)` — multipart uploads, returns `ActionResult<T>`, omits `Content-Type` so the browser sets the boundary

Client components calling the backend directly (not via server action) use `apiFetch<T>()` from `lib/client/api.ts` — don't redeclare it locally.

A raw `fetch()` with a hand-built `Cookie` header is ESLint-flagged (`no-restricted-syntax`, `Property[key.name="Cookie"]`). Genuine exceptions (pre-session bootstrap, `forwardSetCookies`, Edge middleware) need an inline `eslint-disable-next-line` with a reason — see `lib/server/api.ts`, `middleware.ts`, `app/login/actions.ts` for precedent.

`export type { ActionResult }` must never appear in a `"use server"` file — Next.js registers every export as a server reference at runtime, and a type-only export erases to a missing reference that crashes the page. Import `ActionResult` from `@/lib/server/api` directly instead.

## Next.js Built-ins, Heavy Deps, Feedback

`next/image` (with `sizes`, no raw `<img>`), `next/link` (no raw `<a>` for internal routes), `next/font`, `notFound()`, `redirect()`. Monaco, React Flow, TipTap, Recharts → `dynamic(..., { ssr: false })`, never static-imported at page level. Toasts: Sonner only, no `alert()`.

## File & Import Conventions

`kebab-case.tsx` files, PascalCase components, `@/` alias always (no `../../relative`), no barrel `index.ts` re-exports, route paths as constants in `lib/routes.ts` (no hardcoded strings).

## Feature Flags & Subscription Gating

Every gated feature uses `<AccessGate>` from day 1. Two server-resolved axes: org toggle (admin on/off) and user entitlement (plan/add-on/seat) — exposed via `<FeatureFlagProvider>` and `useIsEntitled()` / `useIsOrgFeatureEnabled()` / `useLockedInfo()`.

| Situation                                                  | Mode    | Result                                      |
| ---------------------------------------------------------- | ------- | ------------------------------------------- |
| Org ON, not entitled (default, prefer for discoverability) | `lock`  | Blurred + lock icon + CTA from `lockedInfo` |
| Nav item user lacks                                        | `badge` | Visible + "Add-on"/"Upgrade" badge          |
| Must stay unknown                                          | `hide`  | Nothing rendered (rare)                     |
| Org OFF                                                    | N/A     | Renders nothing automatically               |

CTA text always from `lockedInfo.unlock_via` — never invented client-side.

**Always guard `page.tsx` server-side too** — UI gates are UX, not security: `await requireAccess(FEATURES.X)`, or `requireOrgFeature()`/`requireEntitlement()`.

`<AccessGate>` call-site rule: single-feature component → `withFeature(Base, FEATURES.X)` wrapper baked in once; nav/sidebar → config-driven (`feature`/`mode` on the nav-item object); whole page → server guard only, no internal gate; mixed page section → `<AccessGate>` inline (the one valid direct use).

**Banned:** `if (user.plan === 'pro')` comparisons in components, hardcoded plan/feature strings instead of `PLANS.*`/`FEATURES.*`, client-side lock CTA text, client-side feature-config fetching (root layout fetches once).

## Config & Server-Driven Options

No option list/dropdown/enum hardcoded in a component. Static lists → `lib/constants.ts`, imported everywhere. Per-org/user lists → fetched server-side, passed as props. Components take `options: {label, value}[]`, never define the array. One source of truth per option set.

## Accessibility

Semantic HTML (`<main>`/`<nav>`/`<header>`/`<section>`/`<article>`), `aria-label` on icon-only buttons, never override shadcn's focus ring or keyboard nav.

<!-- BEGIN:nextjs-agent-rules -->

# This is NOT the Next.js you know

This version has breaking changes — APIs, conventions, and file structure may all differ from your training data. Read the relevant guide in `node_modules/next/dist/docs/` (resolved from this file's directory; in monorepos the `next` package may not be visible from the repo root) before writing any code. Heed deprecation notices.

This block is written and re-added by `next dev` — verify at `node_modules/next/dist/server/lib/generate-agent-files.js`. Removing it from a diff only re-creates the uncommitted change; committing it with your work keeps the tree clean.

<!-- END:nextjs-agent-rules -->

<!--VITE PLUS START-->

# Vite+

Toolchain CLI is `vp` (`vp help`). `vp <name>` is a built-in; `vp run <name>` runs a `package.json` script / `vite.config.ts` task. Run `vp install` after pulling, then `vp check` and `vp test`. Docs: `node_modules/vite-plus/docs`.

<!--VITE PLUS END-->
