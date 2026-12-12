---
kind: lesson
stable_key: interview-prep-45/note-fe60-lighthouse-tbt-critical-path
course: interview-prep-45
section: frontend
section_title: Frontend
section_position: 12
title: 'Notes: Lighthouse Scoring, TBT and the Critical Rendering Path'
position: 165
estimated_minutes: 15
source:
  - learning/interview-prep-60days/day42-frontend-performance.md
  - learning/interview-prep-60days/day38-react-performance.md
---


Network Performance and Web Vitals covers the request waterfall, the Performance API, the Core Web Vitals thresholds, preload vs prefetch and responsive images, and the page-load notes list the causes and fixes for each Web Vital. Code Splitting and Virtualization cover how to ship and render less. This lesson covers the lab side that interviewers use as a scenario ("our Lighthouse score is 45, what do you do?"): how the score is weighted, what Total Blocking Time measures and why it stands in for INP, how the CLS number is calculated, connection hints and the preload `as` trap, and why tricks from the HTTP/1.1 era now hurt. Critical CSS, `defer`/`async` and lab-versus-field data are covered in CSS and Rendering Performance and the page-load notes, so they are not repeated here.

## How the Lighthouse performance score is built

The score (0-100) is a weighted average of five lab metrics. Each metric is first mapped to 0-100 on a curve based on real-world data. The weights in Lighthouse 10+:

| Metric | Weight | What it measures |
|---|---|---|
| Total Blocking Time (TBT) | 30% | How long the main thread was blocked between FCP and Time to Interactive |
| Largest Contentful Paint (LCP) | 25% | When the largest element in the viewport was painted |
| Cumulative Layout Shift (CLS) | 25% | How much visible content moved unexpectedly |
| First Contentful Paint (FCP) | 10% | When the first text or image was painted |
| Speed Index (SI) | 10% | How quickly the visible area fills in, averaged over the load |

Score bands: 90-100 is good (green), 50-89 needs improvement (orange), 0-49 is poor (red).

From the weights: TBT, LCP and CLS make up 80% of the score. When asked to fix a low score, start with JavaScript (TBT) and the LCP element, not with small FCP improvements.

## Total Blocking Time

A **long task** is any main-thread task that takes more than 50 ms. TBT adds up the part of each long task **beyond** 50 ms, for tasks between First Contentful Paint and Time to Interactive:

```text
tasks after FCP:  120 ms, 40 ms, 70 ms, 300 ms
blocking parts:    70      0     20     250      -> TBT = 340 ms
```

Below 200 ms on a mid-range mobile device is good. TBT is the **lab stand-in for INP**: Lighthouse doesn't click anything, so it can't measure interaction latency directly. A main thread that is busy during load is the most common reason interactions feel slow. If field INP is bad while TBT is good, the slow work happens *after* load, inside event handlers. Use the Performance panel and record a real interaction.

What lowers TBT: ship less JavaScript (code splitting, removing unused dependencies), defer third-party scripts, split long tasks by yielding to the browser (`scheduler.yield()` or `setTimeout(0)` between chunks), move heavy computation to a Web Worker, and hydrate less (server components, islands, or delayed hydration for content below the fold).

## The "score is 45" runbook

1. **Measure the right build.** Use a production build. Development builds include extra checks and unminified code, so they are much slower and the numbers mean nothing. Run in an incognito window, because extensions add scripts. Use Lighthouse's mobile preset with throttling, and run it 3-5 times and take the median, because single runs vary.
2. **Read which metric is low,** not just the total. Then read the Opportunities and Diagnostics sections: "Reduce unused JavaScript", "Eliminate render-blocking resources", "Largest Contentful Paint element", "Avoid large layout shifts".
3. **Fix by weight.**
   - TBT: open the bundle analyzer, then split routes and remove heavy dependencies.
   - LCP: find the LCP element. If it's an image, make it discoverable in the HTML, don't lazy-load it, add `fetchpriority="high"`, and serve a modern format at the right size. Also fix slow TTFB on the server.
   - CLS: give images and embeds dimensions, reserve space for ads and banners, and use font fallbacks with matching metrics.
4. **Check field data** (CrUX, or your own RUM through the `web-vitals` library) before and after. Lighthouse is one simulated device. Users have the real ones.

## How the CLS number is computed

Each unexpected shift gets a score:

```text
layout shift score = impact fraction x distance fraction

impact fraction   = (area of the viewport touched by the moving element,
                     before and after the move, combined) / viewport area
distance fraction = (largest distance the element moved) / (larger viewport dimension)
```

Example: a banner pushes an element that covers 50% of the viewport down by 25% of the viewport height. The combined before-and-after area is 75%, so the shift scores 0.75 × 0.25 ≈ **0.19**. That alone is over the 0.1 "good" threshold.

CLS isn't a sum over the whole visit. Shifts are grouped into **session windows**: a window collects shifts that are less than 1 s apart and lasts at most 5 s in total. CLS is the score of the **worst window**. Shifts within 500 ms of a user input (a click that opens an accordion) are expected and don't count.

## Connection hints

| Hint | What the browser does | Use for |
|---|---|---|
| `<link rel="dns-prefetch" href="https://cdn.example.com">` | DNS lookup only | Many third-party origins you might use; very cheap |
| `<link rel="preconnect" href="https://cdn.example.com" crossorigin>` | DNS + TCP + TLS handshake | 2-4 critical origins you **will** use soon (the font host, the image CDN, the API) |
| `<link rel="preload" href="/hero.avif" as="image">` | Fetches one specific resource at high priority | A resource the browser would find late (a font referenced only from CSS, an LCP image set from JS) |

Preconnect costs sockets and CPU, and connections that aren't used close after about 10 s, so don't preconnect to everything. `crossorigin` has to match how the resource is fetched later. Fonts are always fetched in CORS mode, so a font preconnect or preload without `crossorigin` opens a connection or fetch that is then thrown away.

The `as` attribute on preload is required. It sets the priority and the request type. Without it, or with the wrong value, the preloaded response doesn't match the real request, so the browser downloads the file **twice** and logs a console warning.

## Tricks from the HTTP/1.1 era that now hurt

Under HTTP/1.1, browsers opened about 6 connections per host, so teams used **domain sharding** (static1, static2, ... subdomains), **sprite sheets** and **concatenating** every file into one bundle. HTTP/2 and HTTP/3 send many requests in parallel over **one** connection per origin (multiplexing), so:

- **Sharding hurts**: every extra domain costs another DNS + TCP + TLS setup and splits the priority handling across connections.
- **One giant bundle hurts caching**: a one-line change invalidates the whole file. Several medium-sized chunks with content-hashed names cache better.
- Keep critical assets on the **same origin** as the HTML where you can, so they reuse the connection that is already open.

```knowledge-check
{ "questions": [
    { "id": "ip45-fe60-lh-tbt-q1", "type": "mcq",
      "prompt": "After FCP, the main thread runs tasks of 90 ms, 30 ms and 260 ms. What is the Total Blocking Time?",
      "options": [
        {"id":"a","text":"380 ms"},
        {"id":"b","text":"250 ms: only the part of each task beyond 50 ms counts (40 + 0 + 210)"},
        {"id":"c","text":"350 ms"},
        {"id":"d","text":"260 ms, the longest task"}
      ],
      "correct": "b",
      "explanation": "Tasks of 50 ms or less contribute nothing. For longer tasks only the excess over 50 ms counts: 90 gives 40, 30 gives 0, and 260 gives 210, for a total of 250 ms." },
    { "id": "ip45-fe60-lh-weights-q1", "type": "mcq",
      "prompt": "A page scores 45. FCP is good, Speed Index is good, TBT is 1.8 s, LCP is 4.5 s and CLS is 0.02. Where should you start?",
      "options": [
        {"id":"a","text":"Inline more CSS to improve FCP further"},
        {"id":"b","text":"JavaScript execution (TBT, 30% of the score) and the LCP element (25%): split and defer JS, then make the LCP resource discoverable and high priority"},
        {"id":"c","text":"Add width and height to every image"},
        {"id":"d","text":"Add dns-prefetch for all origins"}
      ],
      "correct": "b",
      "explanation": "TBT and LCP are the poor metrics and together make up 55% of the score. CLS is already good, and FCP and SI are worth only 10% each." },
    { "id": "ip45-fe60-lh-preload-q1", "type": "mcq",
      "prompt": "`<link rel=\"preload\" href=\"/fonts/inter.woff2\">` is in the head, and DevTools shows the font downloaded twice. What fixes it?",
      "options": [
        {"id":"a","text":"Use prefetch instead"},
        {"id":"b","text":"Add as=\"font\" type=\"font/woff2\" crossorigin: without a matching type and CORS mode, the preloaded response can't be reused by the real font request"},
        {"id":"c","text":"Move the link to the end of body"},
        {"id":"d","text":"Add async"}
      ],
      "correct": "b",
      "explanation": "Preload needs `as` to set the request type and priority. Fonts are always fetched in CORS mode, so the preload must also have crossorigin. Otherwise the cached response doesn't match and the font is downloaded a second time." }
] }
```
