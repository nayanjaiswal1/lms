---
kind: lesson
stable_key: interview-prep-45/note-feweb-frontend-architecture-senior
course: interview-prep-45
section: frontend
section_title: Frontend
section_position: 12
title: 'Notes: Frontend Architecture Questions for Senior Rounds'
position: 141
estimated_minutes: 25
source:
  - knowledge/frontend/frontend-architecture.md
  - knowledge/frontend/interview-roadmap.md
---

"Micro-frontends" already covers composition strategies, Module Federation with `singleton: true`, shipping a shared component library, independent deployment, cross-remote communication and contract testing. "CSS Architecture and Theming" covers design tokens, and "HTTP and Caching" covers service workers. This lesson adds what senior and staff rounds ask on top of that: the browser's heavy-compute APIs (WebAssembly, Canvas, WebGL, Web Workers), micro-frontend auth, styling isolation, dependency sharing and monitoring, how to structure a React app with 100+ pages, how to run a component library used by many teams, and how to answer the production-incident and rate-limit questions.

## Heavy work in the browser: which API for which job

| API | What it is | Use it for |
|---|---|---|
| **WebAssembly (Wasm)** | A binary instruction format for a stack-based VM; a compile target for C, C++ and Rust | Near-native speed for CPU-heavy code: video/image codecs, cryptography, physics and game engines, CAD, porting existing native libraries |
| **Canvas 2D** | Immediate-mode pixel drawing on `<canvas>` from JS | Charts with many points, image editing, custom visualizations where thousands of DOM nodes would be too slow |
| **WebGL / WebGPU** | GPU-accelerated 2D/3D rendering (Three.js sits on WebGL) | 3D scenes, maps, large-scale data visualization |
| **Web Worker** | JS on a background thread with no DOM access; talks via `postMessage` | Parsing big files, sorting or filtering large datasets, diffing, anything that would block input |
| **Service Worker** | A worker that sits between the page and the network | Offline support (PWAs), programmable caching, push notifications |

Wasm does not replace JS, and it does not run off the main thread by itself. Wasm called from the main thread still blocks it. For heavy jobs, run the Wasm module inside a Web Worker.

```ts
// worker.ts
self.onmessage = (e: MessageEvent<{ rows: Row[]; query: string }>) => {
  const { rows, query } = e.data;
  const result = rows.filter((r) => r.name.toLowerCase().includes(query.toLowerCase()));
  self.postMessage(result);
};

// main thread
const worker = new Worker(new URL("./worker.ts", import.meta.url), { type: "module" });
worker.onmessage = (e: MessageEvent<Row[]>) => setResults(e.data);
worker.postMessage({ rows, query });
```

`postMessage` copies data with the structured clone algorithm. For very large binary data, pass an `ArrayBuffer` in the transfer list (`worker.postMessage(buf, [buf])`) so ownership moves without a copy.

## Micro-frontends: the follow-up questions

**More composition options.** Besides build-time packages, iframes, Module Federation and server-side composition, two more options come up. **Import maps** let the browser resolve bare module names to URLs at runtime. **single-spa** is a router-level orchestrator that mounts and unmounts each app by route and works with mixed frameworks. **Web Components** wrap each micro-frontend in a custom element, so the boundary is framework-agnostic.

**Shared state, and one gotcha.** The default is still custom events or a small typed event bus. Share only what is truly global (auth user, theme, locale). If you reach for browser storage, note that the `storage` event fires only in *other* tabs and windows of the same origin, never in the document that made the change. So two micro-frontends on the same page cannot use `storage` events to talk to each other.

```ts
// Fires in OTHER tabs only. Useful for cross-tab logout, not same-page messaging.
window.addEventListener("storage", (e) => {
  if (e.key === "auth:logout") redirectToLogin();
});
```

**Consistent styling.** Use a shared design-system package for components, global CSS custom properties for tokens (`--color-primary`, `--space-md`) so every app themes the same way, and scoped styles (CSS Modules or CSS-in-JS) so one team's `.button` cannot leak into another's. When you need hard isolation (for example, an embedded widget on third-party pages), use Shadow DOM. Add a style guide with an owner who reviews changes.

**Avoiding duplicate dependencies.** Module Federation `shared` with `singleton: true` is the main tool. Alternatives: `externals` that load React once from a CDN, a monorepo with shared workspace packages, and `peerDependencies` in shared libraries so they never bundle their own React. Verify with a bundle analyzer, because a silent duplicate React costs a lot of KB and breaks hooks.

**Authentication and authorization.**

- The **shell owns the auth flow**: login, SSO/OAuth redirects, token refresh. It exposes the current user to remotes through props or context.
- A **shared auth client package** (`getToken`, `getUser`, `logout`) plus one HTTP interceptor attaches credentials the same way everywhere. Prefer `HttpOnly` cookies over `localStorage` for tokens.
- The shell passes permissions down, and each remote hides UI it should not show (`permissions.includes("product:edit")`). That is UX only. **The server must enforce every permission**, because hiding a button stops no one.

**What to monitor, per micro-frontend.** Tag every signal with the micro-frontend name and version, or you cannot tell which team's deploy broke production.

| Category | Signals |
|---|---|
| Performance | Bundle size per remote (initial, total, shared, duplication), LCP/INP/CLS, remote load time |
| Errors | JS errors, **failed remote-entry loads**, API failures, error boundaries triggered |
| Operations | Deploy frequency, rollback rate, MTTR per remote |
| Business | Feature usage and conversion per remote |

```ts
Sentry.init({
  dsn: SENTRY_DSN,
  initialScope: { tags: { microfrontend: "checkout", version: BUILD_VERSION } },
});
```

Put a bundle-size budget in CI (Lighthouse CI or a size-limit check) and alert on regressions.

**When not to use micro-frontends, and why not a monorepo.** A monorepo with clear module boundaries gives shared code, atomic refactors and one consistent toolchain without runtime composition. Choose micro-frontends only when teams truly need *independent deploy schedules* and cannot coordinate one release train.

## A React app with 100+ pages

Walk the interviewer through these layers in order:

1. **Feature-based folders** (`features/checkout/{components,hooks,api,routes}`) instead of `components/`, `hooks/` and `utils/` at the top level, so a feature is deleted or moved as a unit. Enforce import boundaries with lint rules: features import from `shared/`, never from each other's internals.
2. **Routing with code splitting per route** (`React.lazy` or framework routes) so page 87's code never ships with page 1.
3. **A shared component library and tokens**, never per-feature buttons.
4. **State split by kind.** Server state lives in a query cache (TanStack Query, RTK Query). URL state lives in the router. Global client state stays small (auth, theme). Everything else is local.
5. **One API layer**: a typed client with interceptors for auth, retries and error normalization. Components never call `fetch` directly.
6. **Auth and permissions** checked in route guards and enforced on the server.
7. **Error boundaries** at the route and widget level, so one broken widget does not blank the whole app.
8. **Testing pyramid**: unit tests for logic, integration tests for feature flows, a few E2E tests for critical journeys.
9. **Observability**: error tracking, real-user Web Vitals and feature flags for safe rollouts.

## A component library used by many teams

- **Design tokens** (color, spacing, typography, radius) as the single source, exported as CSS variables and TS constants. Theming means swapping token values.
- **Accessibility built in**: keyboard support, focus management and ARIA in the primitives, so every consumer gets it for free. Test with automated axe checks plus manual screen-reader passes.
- **Storybook** as documentation and a visual test bed. Run visual-regression tests on stories in CI.
- **Semantic versioning**: patch = fix, minor = new backward-compatible API, major = breaking. Ship deprecation warnings one minor version before removal, and provide codemods for big migrations.
- **Packaging**: tree-shakeable ESM output, `sideEffects` declared in `package.json`, React as a `peerDependency`, typed props.
- **Governance**: a changelog, a contribution process and an owner team, so the library does not fork into five slightly different buttons.

## Production questions

**"Tell me about a production bug that broke the UI."** Use this structure: Situation → Problem (user impact, how it was detected) → Investigation (logs, error tracking, reproduction, bisecting the deploy) → Fix (including the rollback decision) → Prevention (a test, a monitor, a lint rule) → Result (a measured improvement). Interviewers mostly score the investigation and prevention steps.

Know the usual suspects and how you would diagnose each: memory leaks (listeners, intervals or subscriptions not cleaned up; compare heap snapshots), infinite re-render loops (an effect that sets state it depends on, or an object or function dependency recreated each render), race conditions (out-of-order responses; fix with `AbortController` or a request id), stale closures, a large bundle (bundle analyzer), and slow pages (Performance panel long tasks, RUM data).

**"How do you handle API rate limits gracefully on the frontend?"**

- Do not trigger them: debounce search inputs, deduplicate identical in-flight requests and cache responses with a query library.
- On `429 Too Many Requests`, read `Retry-After`, back off with exponential delay plus jitter, and cap the number of retries.
- Tell the user ("Too many requests, retrying in 5 s") instead of failing silently, and disable the triggering action while you wait.
- Batch requests where the API allows it.

**"How do you design a frontend for over a million users a day?"** Most of the load never reaches your servers: static assets on a CDN with hashed filenames and long `immutable` caching, HTML cached at the edge where possible, code splitting and lazy loading to keep each page light, efficient API usage (pagination, caching, no waterfalls), and real-user monitoring to catch regressions.

```knowledge-check
{ "questions": [
    { "id": "ip45-fe-feweb-storage-event-q1", "type": "mcq",
      "prompt": "Two micro-frontends on the same page try to communicate by writing to localStorage and listening for the storage event. Why does the listener never fire?",
      "options": [
        {"id":"a","text":"localStorage is disabled inside Module Federation remotes"},
        {"id":"b","text":"The storage event fires only in other tabs or windows of the same origin, never in the document that made the change"},
        {"id":"c","text":"The event only fires for sessionStorage"},
        {"id":"d","text":"The listener must be registered on document, not window"}
      ],
      "correct": "b",
      "explanation": "The storage event is a cross-tab signal. Same-page micro-frontends should use custom events or an event bus instead." },
    { "id": "ip45-fe-feweb-wasm-q1", "type": "mcq",
      "prompt": "A Wasm image filter called from a click handler still freezes the UI for 800 ms. What is the fix?",
      "options": [
        {"id":"a","text":"Wasm always runs off the main thread, so the freeze must come from CSS"},
        {"id":"b","text":"Run the Wasm module inside a Web Worker and post the result back, because Wasm called from the main thread blocks it like JS does"},
        {"id":"c","text":"Rewrite it in plain JavaScript"},
        {"id":"d","text":"Wrap the call in useMemo"}
      ],
      "correct": "b",
      "explanation": "Wasm makes computation faster, but it runs on whichever thread calls it. Moving it into a worker keeps the main thread free for input and paint." }
] }
```
