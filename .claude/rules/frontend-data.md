---
paths:
  - "frontend/app/**"
  - "frontend/lib/**"
  - "frontend/components/**/*.tsx"
---

## Data & Mutations

Fetch in Server Components, pass props. Loading/error: `<Suspense>` + `error.tsx` + hand-authored `<Skeleton>` in `loading.tsx`; no `isLoading` booleans/spinners. Mutations: server actions only, `<verb><Noun>Action`, errors returned not thrown, consumed by `useActionState`.

`lib/server/api.ts` (never raw `fetch()` with manual auth headers):
- `apiGet<T>(path)`, `apiPost<T>(path, payload)`: throw to `error.tsx`
- `apiAction<T>(method, path, payload?, extraHeaders?)`: returns `ActionResult<T>`, never throws. One-off headers (`Idempotency-Key`) go in `extraHeaders`, not new params
- `apiUpload<T>(path, formData)`: multipart, returns `ActionResult<T>`
- Client components: `apiFetch<T>()` from `lib/client/api.ts`; never redeclare
- Hand-built `Cookie` header is ESLint-flagged; exceptions (pre-session bootstrap, `forwardSetCookies`, Edge middleware) need inline `eslint-disable-next-line` + reason (see `lib/server/api.ts`, `middleware.ts`, `app/login/actions.ts`)
- Never `export type { ActionResult }` in a `"use server"` file (type erases, server reference missing, page crashes). Import from `@/lib/server/api`
