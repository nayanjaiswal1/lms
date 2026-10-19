---
paths:
  - "frontend/**/*.ts"
  - "frontend/**/*.tsx"
---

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
