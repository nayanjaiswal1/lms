# Frontend Rules (Non-Negotiable)

Rationale for non-obvious rules (z-index, `min-w-0`): [docs/frontend-gotchas.md](../docs/frontend-gotchas.md). Read only when a rule is unclear.

UX skills (`/frontend-design`, `/ui-ux-pro-max`): use only for UX patterns, a11y, interaction timing, chart choice. Ignore their colors/typography; use tokens below.

## Design — Forge Palette

`--primary` amber (light `#B45309`, dark `#F59E0B`): buttons, progress, CTAs, streaks, focus rings. `--ai` cyan (light `#0E7490`, dark `#22D3EE`): AI panels, hints, generated content. Amber = human, cyan = AI. Never mix. AI content: `.ai-surface` panel, `.ai-badge` chip.

Banned (ESLint `no-restricted-syntax`; disabling needs inline reason):
- `text-/bg-amber-*` → `primary`; `text-/bg-cyan-*` → `ai`
- `text-gray-*`, `bg-zinc-*`, raw shades → `text-foreground`, `text-muted-foreground`, `bg-muted`
- `bg-white`, `text-black` → `bg-background`, `text-foreground`
- `bg-[#fff]`, `text-[#...]` → add CSS var in `globals.css`
- `dark:*` → never; `.dark` + CSS vars handle it
- `style={{ color }}` → CSS var; inline style only for dynamic `--var`

Spacing: card `p-6`; compact tiles `p-4`; input `px-3 py-2.5`; button `px-5 py-2.5`; page gutter `.page-container`. Radius: `--radius-sm` badge, `md` input, `lg` card, `xl` feature card. Contrast ≥4.5:1 pre-verified for `--primary`, `--ai`, `--muted-foreground`, `--success`; re-check before changing a token. Motion: `duration-fast/normal/slow` (120/200/350ms), `ease-smooth` hover, honor `prefers-reduced-motion`, no bounce/spring. Z-index: named layers only (`z-raised`10 < `z-sticky`200 < `z-overlay`300 < `z-modal`400 < `z-dropdown`450 < `z-toast`500), never `z-[N]`; popper components must out-rank `z-modal`.

## Theming

Tokens only in `app/globals.css` (`:root`/`.dark`, `next-themes`). New color: `:root` + `.dark` + `@theme`, then semantic class. Theme toggle only in Settings (`AppearanceSection`), never headers/layouts. Fonts: `--font-plus-jakarta` (UI), `--font-jetbrains-mono` (code), never `font-geist-*`. PWA: `app/manifest.ts` theme colors must match `--primary`; icons in `public/icons/` (maskable: logo in 80% safe zone).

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

## Reuse, don't reimplement (`globals.css`)

`.app-shell/-sidebar/-main/-header/-content` `.bottom-nav(-item)` `.touch-target` `.table-responsive` `.stack-sm/md/lg` `.grid-responsive(-2/-4)` `.grid-stats` `.modal-responsive` `.safe-top/-bottom/-left/-right/-x/-y/-inset` `.page-container(-sm)` `.page-header` `.page-title` `.section-title` `.card-base/-raised/-interactive` `.ai-surface` `.ai-badge` `.mastery-*` `.difficulty-*` `.progress-track/-fill` `.form-stack` `.card-grid` `.prose-content` `.empty-state` `.divider-label` `.kbd` `.skeleton`. Same multi-class string twice → named utility. `globals.css` = tokens/base/cross-feature only; component CSS stays local. Base `h1`–`h4`, `p`, `a`, `code`, `body` styled globally; never per component.

## Code Rules

- Lint: `bun run lint:strict` (zero warnings). Bans `fetch()` in `useEffect`; flags arbitrary Tailwind values
- Forms: react-hook-form + zod, no `useState` for fields. Schema above component, `z.infer` type, errors `<FormMessage />`, pending `useFormStatus()`. Repeated Field/Item/Label/Control/Message → `<FormInputField />` (`components/ui/`) for text/email/password; new control shape → new typed primitive. No config-driven forms for fixed API contracts
- Structure: `components/<feature>/`, `app/(app)/<feature>/`, `lib/<feature>/`. Promote to `components/shared/` only when unrelated feature reuses (`<CodeEditor>`, `<AccessGate>`, `<BrandMark>`, `<WithFeature>`). `eslint-plugin-boundaries`: cross-feature import needs commented allow-listed edge in `boundaries/dependencies`
- UI: `components/ui/` shadcn primitives only (no raw `<input>/<button>/<select>/<textarea>`). Variants via `cva()`, callers pass `variant`/`size`. `cn()` for classNames. Extract shared component before global utility
- Components: ≤300 lines, ≤2 `useState` (else hook/URL params), no `useEffect` (use server components, `use()`, SWR/React Query, URL state), one per file, props interface above
- `"use client"` only for browser APIs/handlers/hooks; leaf-level, never whole layout/page
- TS: no `any` (`unknown` + narrow / zod infer), no `!` unless provably non-null, named exports except Next pages/layouts
- URL state (search/filters/sort/page/open modal) via `nuqs`; refresh restores UI
- Files: `kebab-case.tsx`, PascalCase components, `@/` alias only, no barrel `index.ts`, route paths in `lib/routes.ts`
- Next: `next/image` (with `sizes`), `next/link`, `next/font`, `notFound()`, `redirect()`. Monaco/React Flow/TipTap/Recharts via `dynamic(..., {ssr:false})`. Toasts: Sonner only
- Options: no hardcoded option lists in components. Static → `lib/constants.ts`; per-org/user → fetch server-side, pass `options: {label, value}[]` as props
- A11y: semantic HTML, `aria-label` on icon-only buttons, never override shadcn focus ring/keyboard nav

## Data & Mutations

Fetch in Server Components, pass props. Loading/error: `<Suspense>` + `error.tsx` + hand-authored `<Skeleton>` in `loading.tsx`; no `isLoading` booleans/spinners. Mutations: server actions only, `<verb><Noun>Action`, errors returned not thrown, consumed by `useActionState`.

`lib/server/api.ts` (never raw `fetch()` with manual auth headers):
- `apiGet<T>(path)`, `apiPost<T>(path, payload)`: throw to `error.tsx`
- `apiAction<T>(method, path, payload?, extraHeaders?)`: returns `ActionResult<T>`, never throws. One-off headers (`Idempotency-Key`) go in `extraHeaders`, not new params
- `apiUpload<T>(path, formData)`: multipart, returns `ActionResult<T>`
- Client components: `apiFetch<T>()` from `lib/client/api.ts`; never redeclare
- Hand-built `Cookie` header is ESLint-flagged; exceptions (pre-session bootstrap, `forwardSetCookies`, Edge middleware) need inline `eslint-disable-next-line` + reason (see `lib/server/api.ts`, `middleware.ts`, `app/login/actions.ts`)
- Never `export type { ActionResult }` in a `"use server"` file (type erases, server reference missing, page crashes). Import from `@/lib/server/api`

## Feature Gating

Gated feature uses `<AccessGate>` from day 1. Two server-resolved axes: org toggle and user entitlement, via `<FeatureFlagProvider>`, `useIsEntitled()`, `useIsOrgFeatureEnabled()`, `useLockedInfo()`. Modes: `lock` (org ON, not entitled; default; blur + lock + CTA from `lockedInfo`), `badge` (nav item user lacks), `hide` (must stay unknown; rare). Org OFF renders nothing. CTA text only from `lockedInfo.unlock_via`.
Also guard `page.tsx` server-side (UI gate is UX, not security): `requireAccess(FEATURES.X)` / `requireOrgFeature()` / `requireEntitlement()`.
Call sites: single-feature component → `withFeature(Base, FEATURES.X)`; nav → `feature`/`mode` on nav-item config; whole page → server guard only; mixed section → inline `<AccessGate>`.
Banned: `user.plan === 'pro'` in components, hardcoded plan/feature strings (use `PLANS.*`/`FEATURES.*`), client-side CTA text, client-side feature-config fetch (root layout fetches once).

<!-- BEGIN:nextjs-agent-rules -->

# This is NOT the Next.js you know

This version has breaking changes — APIs, conventions, and file structure may all differ from your training data. Read the relevant guide in `node_modules/next/dist/docs/` (resolved from this file's directory; in monorepos the `next` package may not be visible from the repo root) before writing any code. Heed deprecation notices.

This block is written and re-added by `next dev` — verify at `node_modules/next/dist/server/lib/generate-agent-files.js`. Removing it from a diff only re-creates the uncommitted change; committing it with your work keeps the tree clean.

<!-- END:nextjs-agent-rules -->

<!--VITE PLUS START-->

# Vite+

Toolchain CLI is `vp` (`vp help`). `vp <name>` is a built-in; `vp run <name>` runs a `package.json` script / `vite.config.ts` task. Run `vp install` after pulling, then `vp check` and `vp test`. Docs: `node_modules/vite-plus/docs`.

<!--VITE PLUS END-->
