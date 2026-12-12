---
kind: lesson
stable_key: interview-prep-45/note-fereact-nextjs-app-router
course: interview-prep-45
section: frontend
section_title: Frontend
section_position: 12
title: 'Notes: Next.js App Router in Practice'
position: 123
estimated_minutes: 30
source:
  - knowledge/frontend/react/06-nextjs.md
  - knowledge/frontend/react/react-ecosystem.md
---


SSR and Next.js explains the rendering strategies (SSG, ISR, SSR, CSR), hydration, streaming and edge functions as concepts. This lesson is the hands-on part: how an App Router project is laid out, the special files and what each one does, how the old Pages Router APIs map onto the new model, server versus client components, `next/font` and `next/image`, avoiding fetch waterfalls, what makes a route dynamic, streaming with `loading.tsx` and route groups, search state in the URL, Server Actions, auth in middleware, and `error.tsx`.

## Project layout and special files

Every folder under `app/` is a URL segment. A folder becomes a route only when it contains a `page.tsx` (UI) or a `route.ts` (API). Everything else in the folder is private, so components, styles and tests can sit next to the route that uses them.

| File | Role |
|---|---|
| `page.tsx` | The UI for the segment; makes it routable |
| `layout.tsx` | Wraps the segment and everything below it. Persists across navigation, so only the page part re-renders |
| `template.tsx` | Like a layout, but remounts on every navigation (resets state, replays enter animations) |
| `loading.tsx` | Suspense fallback for the segment, shown while the page streams |
| `error.tsx` | Error boundary for the segment (must be a client component) |
| `not-found.tsx` | Rendered when `notFound()` is called below it |
| `route.ts` | HTTP handlers (`GET`, `POST`, ...). Can't sit in the same folder as a `page.tsx` |
| `[id]/`, `[...slug]/` | Dynamic segment, catch-all segment |
| `(group)/` | Route group: organises folders and layouts without adding a URL segment |

A common structure is `app/lib/` for data access and utilities, `app/ui/` for shared components, and the global stylesheet imported once in the root `app/layout.tsx`.

## Pages Router to App Router

Many codebases and interview questions still use the Pages Router. The equivalents:

| Pages Router | App Router |
|---|---|
| `pages/about.tsx` | `app/about/page.tsx` |
| `_app.tsx`, `_document.tsx` | Root `app/layout.tsx` |
| `getStaticProps` | `async` server component; data is static unless something makes the route dynamic |
| `getStaticProps` with `revalidate: 60` | `fetch(url, { next: { revalidate: 60 } })` or `export const revalidate = 60` |
| `getServerSideProps` | Dynamic rendering: `cache: "no-store"`, or reading `cookies()`, `headers()` or `searchParams` |
| `getStaticPaths` with `fallback` | `generateStaticParams()` plus `dynamicParams` (true = render unknown params on demand) |
| `pages/api/*.ts` (`req`, `res`) | `app/**/route.ts` using Web `Request` and `Response` |
| `next/head` | `export const metadata` or `generateMetadata()` |
| `useRouter` from `next/router` | `useRouter`, `usePathname`, `useSearchParams` from `next/navigation` |

Version notes that trip people up: in Next.js 15, `fetch` is **not cached by default** (in 14 it was), and `params` and `searchParams` are Promises you must `await`.

## Server and client components

In the App Router, components are **server components** by default. They run only on the server, can be `async`, can query a database directly, and send no JavaScript to the browser. Add `"use client"` at the top of a file when a component needs state, effects, event handlers or browser APIs. Everything that file imports becomes part of the client bundle.

```tsx
// app/dashboard/page.tsx: server component
import { db } from "@/app/lib/db";
import { RevenueChart } from "@/app/ui/revenue-chart"; // a "use client" component

export default async function Page() {
  const revenue = await db.revenue.findMany(); // runs on the server; no API route needed
  return <RevenueChart data={revenue} />;      // props must be serialisable
}
```

Push `"use client"` as far down the tree as possible: make the interactive leaf a client component, not the whole page. A client component can still render server components when they're passed in as `children`.

## Fonts and images

`next/font` downloads fonts at build time and serves them from your own domain. That avoids a request to a third-party font host and reserves the right space, so text doesn't shift when the font loads.

```ts
// app/ui/fonts.ts
import { Inter } from "next/font/google";
export const inter = Inter({ subsets: ["latin"] }); // only the glyph subset you need
// app/layout.tsx: <body className={inter.className}>
```

`<Image>` from `next/image` serves resized, modern-format images per device. It lazy-loads offscreen images and needs `width` and `height` (or `fill`) so the browser reserves space and the layout doesn't shift. Remote hosts must be allowlisted:

```js
// next.config.js
module.exports = {
  images: {
    remotePatterns: [{ protocol: "https", hostname: "images.example.com", pathname: "/products/**" }],
  },
};
```

## Fetching without waterfalls

Two `await`s in a row run one after the other, even when the requests don't depend on each other:

```tsx
// Waterfall: total time = a + b + c
const revenue = await fetchRevenue();
const invoices = await fetchLatestInvoices();
const cards = await fetchCardData();

// Parallel: total time = max(a, b, c)
const [revenue2, invoices2, cards2] = await Promise.all([
  fetchRevenue(), fetchLatestInvoices(), fetchCardData(),
]);
```

`Promise.all` rejects as soon as one request fails. Use `Promise.allSettled` when the page can still render without one of the results.

**Static or dynamic?** A route is rendered statically, at build time or on revalidation, unless something makes it per-request: reading `cookies()`, `headers()` or `searchParams`, a `fetch` with `cache: "no-store"`, or `export const dynamic = "force-dynamic"`. Static routes are served from a CDN cache. Dynamic routes can show per-user, real-time data, but a dynamic page without streaming is only as fast as its **slowest** fetch.

## Streaming with loading.tsx, Suspense and route groups

Two levels of streaming:

1. **The whole page:** add `loading.tsx` next to `page.tsx`. Next wraps the page in a Suspense boundary that uses it as the fallback, and the layout stays visible and interactive.
2. **One component at a time:** move the slow fetch *into* the component that needs it, and wrap that component in `<Suspense fallback={<Skeleton />}>`. The rest of the page arrives first.

```tsx
export default function Page() {
  return (
    <main>
      <Suspense fallback={<CardsSkeleton />}><CardWrapper /></Suspense>
      <Suspense fallback={<ChartSkeleton />}><RevenueChart /></Suspense>
    </main>
  );
}
```

Two practical problems come up.

- **The skeleton leaks into child routes.** `app/dashboard/loading.tsx` also applies to `app/dashboard/invoices/`. Move the overview page and its `loading.tsx` into a route group, `app/dashboard/(overview)/`. The URL stays `/dashboard`, but the loading file now only covers that page.
- **Popping.** Four cards that each stream separately appear one by one and jolt the layout. Wrap them in one component behind one Suspense boundary, so they arrive together.

Where to put boundaries depends on which content matters most and which components depend on slow data. Don't simply wrap everything.

**Partial Prerendering (PPR)**, experimental in recent versions, combines the two models in one route. The static shell is served instantly from the cache, and the Suspense-wrapped dynamic "holes" (a cart, recommendations) stream in during the same response. Without PPR, one dynamic read makes the whole route dynamic.

## Search, filters and pagination in the URL

Keep search state in the query string, not in `useState`. It can then be bookmarked and shared, survives a refresh, and the **server** page can read it to fetch the right data.

```tsx
"use client";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { useDebouncedCallback } from "use-debounce";

export function Search() {
  const searchParams = useSearchParams();
  const pathname = usePathname();
  const { replace } = useRouter();

  const handleSearch = useDebouncedCallback((term: string) => {
    const params = new URLSearchParams(searchParams);
    params.set("page", "1");                    // a new query starts at page 1
    term ? params.set("query", term) : params.delete("query");
    replace(`${pathname}?${params.toString()}`); // replace, so each keystroke isn't a history entry
  }, 300);

  return (
    <input
      defaultValue={searchParams.get("query") ?? ""} // uncontrolled: the URL is the source of truth
      onChange={(e) => handleSearch(e.target.value)}
    />
  );
}

// app/invoices/page.tsx (server)
export default async function Page({ searchParams }: { searchParams: Promise<{ query?: string; page?: string }> }) {
  const { query = "", page = "1" } = await searchParams;
  const invoices = await fetchFilteredInvoices(query, Number(page));
  // ...
}
```

## Server Actions

A Server Action is an `async` function marked `"use server"`. You call it from a form or a client component, and it runs on the server. Next creates a POST endpoint for it behind the scenes.

```ts
// app/lib/actions.ts: every export in this file is a server action
"use server";
import { z } from "zod";
import { revalidatePath } from "next/cache";
import { redirect } from "next/navigation";

const InvoiceSchema = z.object({
  customerId: z.string().min(1),
  amount: z.coerce.number().positive(),       // form values arrive as strings
  status: z.enum(["pending", "paid"]),
});

export async function createInvoice(formData: FormData) {
  const session = await auth();                // actions are public endpoints: check auth inside
  if (!session) throw new Error("Unauthorised");

  const parsed = InvoiceSchema.safeParse(Object.fromEntries(formData));
  if (!parsed.success) return { errors: parsed.error.flatten().fieldErrors };

  try {
    await db.invoice.create({ data: { ...parsed.data, amount: parsed.data.amount * 100 } }); // store cents
  } catch {
    return { message: "Database error: failed to create invoice." };
  }

  revalidatePath("/dashboard/invoices");       // purge cached data and the client router cache for this path
  redirect("/dashboard/invoices");             // outside the try: redirect() works by throwing
}
```

```tsx
// Used from a server component: works even before JavaScript loads (progressive enhancement)
<form action={createInvoice}>...</form>
```

Three gotchas:

- `redirect()` and `notFound()` work by **throwing** a special error. Inside a `try/catch` they get swallowed, so call them after it.
- Anyone can POST to an action. Validate the input and check the user's permission inside every action, the same as you would for an API route.
- After a mutation, call `revalidatePath` (or `revalidateTag`), or users keep seeing cached data.

## Auth in middleware, not in a layout

![Next.js middleware between client and server](/course-media/interview-prep-45/middleware-client-server.png "Middleware runs between the client and the server, before any route renders")

Don't put the auth check only in `layout.tsx`. Layouts don't re-render when the user navigates between pages under them, so the check wouldn't run on each page. `middleware.ts` at the project root runs before every matching request. That covers pages, route handlers and server actions in one place:

```ts
// middleware.ts (Next.js 16 renames this convention to proxy.ts)
import { NextResponse, type NextRequest } from "next/server";

export function middleware(request: NextRequest) {
  const session = request.cookies.get("session")?.value;
  if (!session) {
    const url = new URL("/login", request.url);
    url.searchParams.set("next", request.nextUrl.pathname);
    return NextResponse.redirect(url);
  }
  return NextResponse.next();
}

export const config = { matcher: ["/dashboard/:path*", "/account/:path*"] };
```

Treat middleware as a fast first gate that redirects unauthenticated users, not the only check. Verify the session again where the data is read or written. A 2025 vulnerability let a crafted header skip Next.js middleware entirely, and apps that checked only there were exposed.

## Errors: error.tsx and not-found.tsx

```tsx
"use client"; // error boundaries must be client components
export default function Error({ error, reset }: { error: Error & { digest?: string }; reset: () => void }) {
  return (
    <div>
      <h2>Something went wrong.</h2>
      <button onClick={() => reset()}>Try again</button> {/* re-renders the segment */}
    </div>
  );
}
```

In production, Next hides the message of errors thrown in server components, so secrets don't leak to the browser. `error.digest` is a hash you can match against server logs. `error.tsx` doesn't catch errors in the `layout.tsx` of the same segment. For those you need a boundary one level up, or `global-error.tsx` for the root layout. For a missing record, call `notFound()` and add a `not-found.tsx`. That gives a proper 404 instead of a generic error.

```knowledge-check
{ "questions": [
    { "id": "ip45-fereact-next-redirect-q1", "type": "mcq",
      "prompt": "A Server Action calls redirect('/invoices') inside a try block, and the catch block returns { message: 'Failed' }. The insert succeeds, but the user is never redirected. Why?",
      "options": [
        {"id":"a","text":"redirect only works in client components"},
        {"id":"b","text":"redirect works by throwing a special error, and the catch block swallows it; call redirect after the try/catch"},
        {"id":"c","text":"revalidatePath must be called first or redirect is ignored"},
        {"id":"d","text":"Server Actions can't redirect"}
      ],
      "correct": "b",
      "explanation": "Next's redirect() and notFound() throw control-flow errors that the framework catches. A surrounding try/catch intercepts that error and returns normally instead." },
    { "id": "ip45-fereact-next-layout-auth-q1", "type": "mcq",
      "prompt": "Why is a session check placed only in app/dashboard/layout.tsx not enough to protect every dashboard page?",
      "options": [
        {"id":"a","text":"Layouts can't read cookies"},
        {"id":"b","text":"Layouts persist and don't re-render on client-side navigation between child pages, and the check doesn't cover route handlers or server actions"},
        {"id":"c","text":"Layouts run only at build time"},
        {"id":"d","text":"It is enough, as long as the layout is a server component"}
      ],
      "correct": "b",
      "explanation": "Partial rendering keeps the layout mounted while only the page changes, so the check doesn't re-run per page. Middleware (plus checks at the data layer) runs on every matching request." }
] }
```
