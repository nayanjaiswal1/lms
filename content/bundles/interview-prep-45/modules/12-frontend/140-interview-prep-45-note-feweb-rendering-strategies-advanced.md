---
kind: lesson
stable_key: interview-prep-45/note-feweb-rendering-strategies-advanced
course: interview-prep-45
section: frontend
section_title: Frontend
section_position: 12
title: 'Notes: Rendering Strategies Beyond the Basics'
position: 140
estimated_minutes: 25
source:
  - knowledge/frontend/rendering-strategies.md
---


"SSR and Next.js" already teaches the four strategies (CSR, SSR, SSG, ISR), hydration mismatches, Islands Architecture, streaming SSR, edge functions and where a Django backend sits. This lesson covers the follow-up questions that come after those basics: how each strategy tends to score on Core Web Vitals, how Server Components differ from SSR, Partial Prerendering, Qwik's resumability, the SSR data waterfall and how to debug it with `Server-Timing`, the gap between ISR and a CDN in front of SSR, A/B testing and i18n on static pages, framework defaults, and a 60-second spoken answer.

## One mental model: when is the HTML built?

Every strategy answers one question: when does the HTML get built? A restaurant analogy helps you keep them apart:

| Strategy | Kitchen analogy | HTML is built |
|---|---|---|
| CSR | You get the ingredients and a recipe and cook at your table | In the browser, at runtime |
| SSR | The dish is cooked fresh for each order | On the server, per request |
| SSG | Everything was cooked this morning and is plated on demand | On the server, once at build time |
| ISR | Cooked in batches, and the tray is quietly refreshed every so often | At build time, regenerated in the background after a window |

Hydration is the moment the plate becomes edible: the gap between "looks ready" and "is ready". Most advanced patterns (Islands, Server Components, streaming, selective hydration, resumability) exist to shrink that gap.

**Edge rendering is a different axis.** CSR/SSR/SSG/ISR answer *when*. Edge rendering answers *where* (a point of presence near the user rather than one origin region). You can run SSR at the edge, or serve SSG from the edge.

## Core Web Vitals, by strategy

These are typical patterns, not laws. A well-cached SSR endpoint can beat a badly configured SSG build, and a CSR app with a bloated bundle loses to all of them.

| Metric | CSR | SSR | SSG | ISR |
|---|---|---|---|---|
| TTFB | Fast (empty shell) | Variable (backend speed + caching) | Usually fastest (CDN edge) | Usually fastest (CDN, until stale) |
| FCP / LCP | Slow (waits for JS to download and run) | Fast | Fastest | Fastest |
| Time to interactive | Slow | Medium (hydration) | Medium (hydration) | Medium (hydration) |
| CLS risk | Higher (content pops in) | Lower | Lower | Lower |
| Origin compute per request | None | Highest unless cached | None | Low (only on regeneration) |
| Freshness | Always live | Always live | Stale until rebuild | Stale within the revalidate window |

**Why SSR can be slower than SSG:** SSG serves a prebuilt file from the nearest CDN edge, so you pay only network latency. SSR usually reaches an origin that fetches fresh data, so TTFB depends on that backend and its caches.

**If SEO did not matter, is there still a reason for SSR over CSR?** Yes: perceived performance. On slow networks and low-end phones, SSR paints real HTML right away instead of waiting for a bundle to download, parse and execute. For a mobile-heavy audience on slow connections, cut JavaScript first: prefer SSG/ISR plus islands over a heavy CSR app, because CSR's time-to-interactive penalty grows on weak devices.

**Why does a CSR app feel instant after the first load?** Once the bundle is cached, a client-side router swaps components in memory instead of making a full server round trip. Prefetching (Next.js `<Link>` prefetches routes that enter the viewport, `rel="prefetch"` hints, hover-triggered fetches) often has the next page's data in memory before the click.

## Server Components are not SSR

Interviewers often test this distinction.

- **SSR** is about *when* HTML is generated: per request, on the server. It says nothing about how much JavaScript ships. Classic SSR still hydrates the whole tree.
- **React Server Components (RSC)** are about *where* a component's logic runs and *whether any JS ships for it*. A Server Component renders only on the server, ships zero JS, never hydrates, and can read the database or file system directly with no API layer. Adding `"use client"` makes a component (and everything it imports) a Client Component: normal React with hooks, hydrated in the browser.

You can have SSR without RSC (the Next.js Pages Router, Nuxt, Remix). In the Next.js App Router, Server Components can be prerendered statically or rendered per request, so RSC and SSR/SSG combine freely.

**RSC vs Islands.** Islands is the general pattern (popularized by Astro): static HTML with independent interactive islands that hydrate on their own. RSC is React's framework-level take on a similar goal. It uses one unified tree with a server/client boundary inside it, and it can stream server output into that client tree. Islands are usually separate hydration roots with no shared tree.

```tsx
// app/product/[id]/page.tsx: Server Component (default), ships no JS
import { AddToCart } from "./AddToCart";

export default async function ProductPage({ params }: { params: { id: string } }) {
  const product = await db.product.findUnique({ where: { id: params.id } }); // direct DB access
  return (
    <main>
      <h1>{product.name}</h1>
      <p>{product.description}</p>
      <AddToCart productId={product.id} /> {/* only this part hydrates */}
    </main>
  );
}

// AddToCart.tsx
"use client";
export function AddToCart({ productId }: { productId: string }) {
  const [pending, setPending] = useState(false);
  // ...
}
```

Props passed from a Server Component to a Client Component must be serializable. You cannot pass a function or a class instance across that boundary.

## Partial Prerendering and resumability

![Partial Prerendering static shell with dynamic holes](/course-media/interview-prep-45/partial-prerendering-shell.png "Partial Prerendering: a static shell with dynamic holes streamed in")

**Partial Prerendering (PPR)** removes the per-route choice between "static" and "dynamic". The static shell of a route is prerendered and served instantly from the CDN. Dynamic holes wrapped in `<Suspense>` (a cart count, a personalized greeting) are rendered per request and streamed into the same response. You get SSG speed for the static parts and SSR freshness for the dynamic parts, on one route, in one deploy.

**Resumability (Qwik)** is an alternative to hydration. Hydration re-executes component code on the client to rebuild state and reattach listeners. Resumability serializes state and listener bindings into the HTML itself, and the browser downloads the code for a handler only when the user actually interacts with it. Nothing replays up front, so the "looks ready but is not" window shrinks further than with Islands.

| Technique | What it fixes |
|---|---|
| Streaming SSR + Suspense | SSR blocking on the slowest data dependency |
| Selective hydration (React 18+) | Hydrates first whatever part of the tree the user touched |
| Islands / RSC | Paying the hydration cost for static content |
| Resumability | Replaying component code on the client at all |
| PPR | The binary "static or dynamic" choice per route |
| Code splitting | CSR's bundle size and time-to-interactive |
| Critical CSS | FCP/LCP problems unrelated to the rendering strategy |

**SSG vs static export.** SSG still assumes a framework build pipeline (resolving dynamic routes, fetching data at build time, and often a server for features such as ISR or image optimization). A static export flattens every route into plain files with zero server runtime, so you can deploy it to any static file host. You lose everything that needs a server.

## The SSR data waterfall

The most common real-world SSR performance bug is a set of sequential `await`s on calls that do not depend on each other.

```ts
// Waterfall: total time = sum of all four calls
async function loadPageSequential(id: string) {
  const user = await getUser(id);
  const orders = await getOrders(id);
  const recs = await getRecommendations(id);
  const promos = await getPromos();
  return { user, orders, recs, promos };
}

// Parallel: total time = the slowest call
const [user, orders, recs, promos] = await Promise.all([
  getUser(id),
  getOrders(id),
  getRecommendations(id),
  getPromos(),
]);
```

If the page needs data from four microservices, either fire them in parallel from the SSR process as above, or put a **Backend-for-Frontend (BFF)** in front. The BFF aggregates the calls next to the services and returns one payload shaped for this page, which fixes the waterfall at the architecture level. Only chain calls when one truly needs the previous result.

**Debugging a slow SSR page in production:** add a `Server-Timing` response header. DevTools shows it in the Network tab's Timing pane, broken down by phase:

```ts
const t0 = performance.now();
const data = await loadData();
const t1 = performance.now();
const html = renderPage(data);
const t2 = performance.now();

res.setHeader(
  "Server-Timing",
  `db;dur=${(t1 - t0).toFixed(1)};desc="data", render;dur=${(t2 - t1).toFixed(1)}`
);
```

The header tells you whether TTFB comes from the database, from render work, or from neither (in which case it is network or cold start).

## ISR vs a CDN in front of SSR

Both serve cached HTML, but they are not the same.

- **ISR** is framework-managed stale-while-revalidate tied to the page. The framework knows how to regenerate that page, serves a consistent static artifact, and supports on-demand revalidation (for example, revalidate a product page when its price changes in the CMS).
- **A CDN cache in front of SSR** is generic TTL caching of dynamic responses. The CDN does not know how to rebuild a page. You manage cache keys, purges and invalidation yourself, and you must be careful never to cache personalized responses (`Cache-Control: private`).

## Static pages with per-user variation

**A/B testing a static page.** Build both variants statically. Edge middleware reads (or assigns) a bucket cookie and *rewrites* the request to `/variant-a` or `/variant-b` before the CDN cache lookup. Each variant stays fully cacheable and users stay in their bucket.

```ts
// middleware.ts (Next.js): runs at the edge before the cache
import { NextResponse, type NextRequest } from "next/server";

export function middleware(req: NextRequest) {
  const bucket = req.cookies.get("ab-home")?.value ?? (Math.random() < 0.5 ? "a" : "b");
  const res = NextResponse.rewrite(new URL(`/home-${bucket}`, req.url));
  res.cookies.set("ab-home", bucket, { maxAge: 60 * 60 * 24 * 30 });
  return res;
}
export const config = { matcher: "/" };
```

**Internationalization.** Pure SSG multiplies build time by locales × pages: 50,000 pages in 20 locales means one million builds. Locale-heavy sites usually prebuild only the top locales and pages, then use ISR or on-demand generation for the rest.

**Offline support** is not a rendering strategy. It comes from a service worker that intercepts requests and serves cached responses. It works with any strategy.

**Several teams shipping independently** is also orthogonal. Micro-frontends compose a page from separately deployed fragments, and each fragment can use its own rendering strategy.

## Choosing per page section

Real pages mix strategies. On an e-commerce product page:

- Title, images and description must be crawlable, and the price changes a few times a day: **ISR** with a short revalidate window (or on-demand revalidation).
- Add-to-cart, review pagination and the recommendation carousel are the only interactive parts: **islands or Client Components**.
- Checkout sits behind login and search engines never see it: **CSR** is fine there.

Five questions decide most cases:

1. Must it rank in search? No → CSR is acceptable. Yes → SSR, SSG or ISR.
2. How often does content change? Rarely → SSG. Periodically → ISR. Every request → SSR.
3. Is it personalized? Yes → SSR or a CSR fragment inside a static shell. Fully public → SSG/ISR.
4. What does traffic look like? Huge spikes on static content → SSG. High traffic on dynamic content → SSR with edge caching, or ISR.
5. How much is interactive? Mostly static with a few widgets → islands or RSC, so you skip the hydration tax for the whole page.

## Framework defaults

Most frameworks now support most strategies. The real difference is the default, idiomatic path.

| Framework | Default leaning | Notes |
|---|---|---|
| Next.js | Per-route SSR/SSG/ISR/PPR | App Router adds RSC; the most configurable |
| Nuxt (Vue) | SSR-first | Feature set similar to Next.js |
| SvelteKit | SSR-first | Smaller runtime than React equivalents |
| Remix / React Router | SSR-first | Leans on web fundamentals (forms, HTTP caching) over client state |
| Astro | SSG / Islands-first | Zero JS by default; opt into hydration per component |
| Gatsby | SSG-first | Later added SSR and deferred static generation |

## The 60-second spoken answer

> "Rendering strategy is about when HTML is built. CSR builds it in the browser: great for app-like interactivity, weaker SEO and first paint by default. SSR builds it on the server per request: good SEO and fast paint, but every request needs fresh data and there is a hydration cost. SSG builds it once at build time: usually the fastest and cheapest, but content is stale until the next deploy. ISR is SSG with a revalidation window, so pages refresh without a full rebuild. On top of that, hydration makes server HTML interactive, and the gap between 'looks ready' and 'is ready' is what Islands, selective hydration and Server Components reduce, by hydrating only what needs JavaScript or by hydrating what the user touched first."

```knowledge-check
{ "questions": [
    { "id": "ip45-fe-feweb-rsc-vs-ssr-q1", "type": "mcq",
      "prompt": "Which statement correctly separates React Server Components from SSR?",
      "options": [
        {"id":"a","text":"They are two names for the same feature"},
        {"id":"b","text":"SSR is about when HTML is generated (per request on the server); Server Components are about where a component runs and whether any JS ships for it, so they can also be statically prerendered"},
        {"id":"c","text":"Server Components always run in the browser after hydration"},
        {"id":"d","text":"SSR ships zero JavaScript, while Server Components ship the full bundle"}
      ],
      "correct": "b",
      "explanation": "SSR is a timing decision. RSC is a boundary decision: server-only components ship no JS and never hydrate. You can have SSR without RSC, and RSC output can be static or dynamic." },
    { "id": "ip45-fe-feweb-waterfall-q1", "type": "mcq",
      "prompt": "An SSR page awaits four independent service calls one after another, and TTFB equals their sum. What is the first fix?",
      "options": [
        {"id":"a","text":"Switch the page to CSR"},
        {"id":"b","text":"Run the independent calls in parallel with Promise.all (or aggregate them in a BFF), so TTFB is bounded by the slowest call"},
        {"id":"c","text":"Add suppressHydrationWarning"},
        {"id":"d","text":"Increase the CDN TTL on the JavaScript bundle"}
      ],
      "correct": "b",
      "explanation": "This is the data waterfall. Independent calls should not wait on each other. Promise.all, or a BFF that fans out next to the services, removes the sequential latency." }
] }
```
