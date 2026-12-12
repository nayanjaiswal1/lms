---
kind: lesson
stable_key: interview-prep-45/note-feweb-page-load-caching-security-details
course: interview-prep-45
section: frontend
section_title: Frontend
section_position: 12
title: 'Notes: Page Load, Cache Headers and Browser Security in Detail'
position: 142
estimated_minutes: 25
source:
  - knowledge/frontend/web-networking-security.md
  - knowledge/frontend/performance.md
---


This lesson fills in details that the existing lessons mention only briefly. "The Event Loop and Browser Rendering Pipeline" and "CSS and Rendering Performance" cover the render pipeline and critical CSS. "HTTP and Caching" covers `Cache-Control`, ETag and CDNs. "Network Performance and Web Vitals" covers LCP/INP/CLS thresholds and preload. "Web Security" covers XSS types, CSRF, CORS, token storage and a baseline CSP. Here you get exact script-loading order, how CSS blocks scripts, the remaining `Cache-Control` directives and validator rules, the full list of Web Vitals with cause-and-fix pairs, what an XSS payload actually does, how to roll out CSP safely, and iframe and Subresource Integrity protections. (TCP, TLS, HTTP/2 and HTTP/3 are covered in the HLD networking lesson.)

## From bytes to pixels: the parsing details

![Critical rendering path overview](/course-media/interview-prep-45/critical-rendering-path-overview.png "The critical rendering path end to end: loading, scripting, rendering, painting")

![Step 1: parse the HTML into DOM nodes](/course-media/interview-prep-45/1-parse-html.png "Step 1: parse the HTML into DOM nodes")

![Step 2: fetch external resources (CSS blocks rendering, JS blocks the parser unless defer/async)](/course-media/interview-prep-45/2-fetch-external-resources.png "Step 2: fetch external resources (CSS blocks rendering, JS blocks the parser unless defer/async)")

![Step 3: parse the CSS and build the CSSOM](/course-media/interview-prep-45/3-build-cssom.png "Step 3: parse the CSS and build the CSSOM")

![Step 4: execute JavaScript (sync, async, deferred)](/course-media/interview-prep-45/4-execute-javascript.png "Step 4: execute JavaScript (sync, async, deferred)")

![Step 5: merge DOM and CSSOM into the render tree](/course-media/interview-prep-45/5-render-tree.png "Step 5: merge DOM and CSSOM into the render tree")

![Step 6: calculate layout, then paint](/course-media/interview-prep-45/6-layout-and-paint.png "Step 6: calculate layout, then paint")

1. **HTML → tokens → DOM nodes.** The parser streams: it builds the DOM while bytes are still arriving.
2. **CSS is render-blocking.** The CSSOM cannot be finished until every stylesheet has loaded, because a later rule can override an earlier one. Nothing paints until the CSSOM is ready.
3. **CSS also blocks scripts.** A classic script that comes after a `<link rel="stylesheet">` waits for that stylesheet, because the script might read computed styles (`getComputedStyle`, `offsetWidth`). A slow stylesheet therefore also delays the parser behind that script.
4. **Render tree = DOM + CSSOM, visible nodes only.** `<head>`, `<script>` and `<link>` are left out, and so is any element with `display: none`. `visibility: hidden` elements *are* in the render tree: they take up space but are not painted.
5. **Layout** computes geometry, then **paint** and **composite** produce pixels.

### Script loading order

```html
<script src="a.js"></script>          <!-- blocks parsing: download + execute now -->
<script defer src="b.js"></script>    <!-- downloads in parallel, runs after parsing, in document order -->
<script async src="c.js"></script>    <!-- downloads in parallel, runs as soon as it arrives, any order -->
<script type="module" src="d.js"></script> <!-- deferred by default -->
```

| | Blocks parser? | Execution order | Relative to `DOMContentLoaded` |
|---|---|---|---|
| classic | Yes | Document order | Before |
| `defer` | No | Document order | Before (DCL waits for deferred scripts) |
| `async` | Only while it executes | Arrival order | Before or after, unpredictable |
| `type="module"` | No | Document order (like `defer`) | Before |

`window.load` fires last, after images, iframes and other subresources. Rule of thumb: use `defer` for app code that needs the DOM or depends on other scripts, and `async` for independent scripts such as analytics.

Modern engines also parse JS off the main thread: V8 can stream-parse a script on a background thread while it downloads, so only compiling and executing happen on the main thread.

## `Cache-Control`: the remaining directives

"HTTP and Caching" covered `max-age`, `no-cache`, `no-store` and `immutable`. Interviewers also ask about these:

| Directive | Meaning |
|---|---|
| `public` | Any cache (browser, CDN, proxy) may store it, even responses to authenticated requests |
| `private` | Only the user's browser may store it; CDNs and proxies must not. Use for personalized responses |
| `s-maxage=N` | Freshness lifetime for shared caches only (CDN); overrides `max-age` there |
| `must-revalidate` | Once stale, the response must not be served without successful revalidation. If the origin is down, the cache returns an error (504) rather than stale content |
| `stale-while-revalidate=N` | For N seconds after it goes stale, serve the stale copy immediately and refresh it in the background |
| `stale-if-error=N` | Serve stale content for N seconds if the origin returns an error |

```http
# Hashed static asset (app.3f9a1c.js): cache for a year, never revalidate
Cache-Control: public, max-age=31536000, immutable

# HTML shell: CDN keeps it 60 s, browsers always revalidate
Cache-Control: public, max-age=0, s-maxage=60, stale-while-revalidate=300

# Personalized API response
Cache-Control: private, no-cache
```

### Validators: ETag vs Last-Modified

The model has two phases. While a response is **fresh**, the browser skips the network entirely. Once it is **stale**, the browser **revalidates** with a conditional request, and a `304 Not Modified` (no body) is far cheaper than a full download.

- **ETag**: an opaque version identifier, often a content hash. The browser sends `If-None-Match: "abc123"`. If the resource is unchanged, the server returns `304`. Otherwise it returns `200` with the new body and a new ETag. A **strong** ETag (`"abc123"`) means byte-for-byte identical. A **weak** ETag (`W/"abc123"`) means semantically equivalent (for example, the same content with different compression or whitespace).
- **Last-Modified**: a timestamp. The browser sends `If-Modified-Since`. It has one-second precision, so two edits within the same second are missed. It also misses changes that do not update the modification time, and it cannot detect a revert to an older version, which a content hash would catch.
- **Precedence**: if a request carries both validators, the server uses `If-None-Match` and ignores `If-Modified-Since`. ETag wins because it is content-based.

## Web Vitals: the full set, with causes and fixes

| Metric | Measures | Good |
|---|---|---|
| **LCP** (Core) | When the largest visible element renders | ≤ 2.5 s |
| **INP** (Core) | Delay from any interaction to the next paint, across the whole visit | ≤ 200 ms |
| **CLS** (Core) | How much visible content moves unexpectedly | ≤ 0.1 |
| FCP | First pixel of any content | ≤ 1.8 s |
| TTFB | Request start to first response byte | ≤ 800 ms |
| FID (retired) | Delay before the *first* interaction began processing; replaced by INP as a Core Web Vital in March 2024 | ≤ 100 ms |

FID measured only the input delay of the first interaction. INP measures the full latency of every interaction (input delay + handler time + time to next paint) and reports roughly the worst one. That is why a page could pass FID and still feel sluggish.

**LCP.** Causes: slow TTFB, render-blocking CSS/JS, a large or late-discovered hero image, no CDN. Fixes: `fetchpriority="high"` on the hero `<img>` (or preload it if CSS or JS discovers it late), modern formats (AVIF/WebP) at the right size, a CDN, inlined critical CSS, deferred non-critical JS. Never put `loading="lazy"` on the LCP image.

```html
<img src="/hero.avif" width="1200" height="600" fetchpriority="high" alt="Spring sale">
```

**CLS.** Causes: images, ads and embeds without dimensions; content injected above what the user is reading (banners, cookie bars); web fonts swapping in with different metrics. Fixes: always set `width`/`height` or `aspect-ratio`; reserve fixed-size slots for ads and embeds; insert new content below the viewport or only in response to a user action; preload key fonts and use `font-display: optional` (no swap after the first render) or `swap` with a metric-matched fallback (`size-adjust`, `ascent-override`). Changes that happen within 500 ms of a user input do not count toward CLS.

**INP.** Causes: long tasks (over 50 ms) on the main thread during interactions, heavy click handlers, large re-renders. Fixes: break up long tasks (`scheduler.yield()`, chunking with `setTimeout`), do urgent visual feedback first and defer the rest, move computation to a Web Worker, and use `startTransition` in React for non-urgent updates.

**Measure lab and field separately.** Lighthouse is a lab test on one simulated device. Real-user monitoring and CrUX show what real users get. Fix the worst field metric first.

**Telling a performance story.** Structure it as metric before → diagnosis tool → the specific cause → the change → metric after. For example: "Field INP was about 580 ms on the filter panel. The Performance panel showed a 600 ms long task per click from synchronous data processing. I chunked it with `scheduler.yield()` and moved the re-render into a transition. INP dropped to about 140 ms." Use numbers from your own work.

A related small detail: `<meta name="theme-color" content="#1a73e8">` tints the mobile browser's address bar to match your brand. Add a second tag with `media="(prefers-color-scheme: dark)"` for dark mode.

## What an XSS payload actually does

![XSS impacts with example payloads](/course-media/interview-prep-45/xss-impacts-payloads.png "What XSS can do: session hijacking, unauthorized actions, keylogging, phishing")

![XSS payload exfiltrating cookies and page HTML](/course-media/interview-prep-45/xss-steal-info-payload.png "An onerror payload that ships document.cookie and the page HTML to an attacker")

"Web Security" explains XSS types and sinks. Interviewers sometimes ask "so what is the worst that can happen?" Once attacker script runs in your origin, it has your user's full power on that page:

- **Session hijacking**: read any cookie that is not `HttpOnly` and send it out.
- **Unauthorized actions**: call your own APIs as the user (post, transfer, change email). `HttpOnly` does not stop this, because the script does not need to read the cookie; the browser attaches it automatically.
- **Keylogging**: add a `keydown` listener and send keystrokes out.
- **Data exfiltration**: read `document.body.innerHTML`, form values or app state.
- **Phishing**: draw a convincing "Session expired, log in again" form on your real domain.

The classic reflected demo: a page writes `?name=` into `innerHTML`, and the attacker sends a link with `name=<img src=x onerror="...">`. A `<script>` tag inserted through `innerHTML` does not execute, but event-handler attributes do. That is why "we strip `<script>` tags" is not a defense.

```js
// Vulnerable
greeting.innerHTML = `Hello ${new URLSearchParams(location.search).get("name")}`;

// Safe: treat input as text
greeting.textContent = `Hello ${new URLSearchParams(location.search).get("name") ?? ""}`;

// When you truly must render user HTML
container.innerHTML = DOMPurify.sanitize(userHtml);
```

## Rolling out CSP without breaking production

A strict CSP on an existing site usually breaks something: an inline script, a third-party widget, a font CDN. Roll it out in stages:

1. Ship the policy as **`Content-Security-Policy-Report-Only`**. Nothing is blocked, and every violation is reported.
2. Collect reports, then add the legitimate sources you missed or move inline code to files.
3. Switch to the enforcing `Content-Security-Policy` header once reports are quiet. Keep reporting enabled.

```http
Reporting-Endpoints: csp="https://example.com/csp-reports"
Content-Security-Policy-Report-Only: default-src 'self'; script-src 'self' 'nonce-R4nd0mPerResp'; report-to csp
```

`report-to` (with the `Reporting-Endpoints` header) is the current mechanism. `report-uri <url>` is older and deprecated, but still widely supported, so many sites send both.

Two common mistakes:

- **Concatenating directives without semicolons.** `"default-src 'self'" + "script-src 'self'"` produces `default-src 'self'script-src 'self'`, which is one broken directive. Every directive must end with `;`.
- **A fixed nonce.** The nonce must be freshly random per response. If it is hard-coded, an attacker can read it from your page and reuse it, and the protection is gone.

Remember that with `default-src 'self'`, *everything* from other origins is blocked, including images, fonts and media, unless a more specific directive (`img-src`, `font-src`, `media-src`) allows it.

## iframes in both directions

**When others frame you (clickjacking).** An attacker loads your page in a transparent iframe over a decoy button, so the user's click lands on your "Delete account" button. Defense: `Content-Security-Policy: frame-ancestors 'self'` (or `'none'`). The legacy equivalent is `X-Frame-Options: DENY` or `SAMEORIGIN`. Send both for older browsers. `SameSite` cookies also help, because a cross-site frame does not get the user's `SameSite=Strict`/`Lax` cookies.

**When you frame others.** Restrict embedded content with the `sandbox` attribute, which starts with everything disabled, and grant only what the content needs:

```html
<iframe
  src="https://widgets.example.net/poll"
  sandbox="allow-scripts allow-forms"
  referrerpolicy="no-referrer"
  loading="lazy"></iframe>
```

Never combine `allow-scripts` with `allow-same-origin` for content served from your own origin: the framed page could then remove its own sandbox. Use `postMessage` for communication, and always check `event.origin` on the receiving side.

## Subresource Integrity for third-party files

If you load a script from a CDN and that CDN is compromised, the attacker's code runs on your page. **Subresource Integrity (SRI)** pins the exact file contents by hash:

```html
<script
  src="https://cdn.example.com/lib@4.2.0/lib.min.js"
  integrity="sha384-oqVuAfXRKap7fdgcCY5uykM6+R9GqQ8K/uxy9rx7HNQlGYl1kPzQho1wx4JwY8wC"
  crossorigin="anonymous"></script>
```

If the downloaded bytes do not match the hash, the browser refuses to run the file. SRI only works with versioned, immutable URLs. A "latest" URL whose content changes breaks the hash.

## The full frontend security checklist

XSS · CSRF · authentication vs authorization (enforce roles on the server, not only by hiding UI) · input validation (client side for UX, server side for security) and output encoding · security headers (CSP, `frame-ancestors`, HSTS, `X-Content-Type-Options: nosniff`) · iframe protection · dependency security (audit, lockfiles, SRI) · client storage (no tokens in `localStorage`; know when to use `sessionStorage` and when to use cookies) · PII and GDPR (do not log personal data, minimize what you store on the client) · CORS · HTTPS everywhere.

```knowledge-check
{ "questions": [
    { "id": "ip45-fe-feweb-defer-async-q1", "type": "mcq",
      "prompt": "Two scripts must run in order after the DOM is parsed: vendor.js, then app.js. Which loading attributes fit?",
      "options": [
        {"id":"a","text":"async on both"},
        {"id":"b","text":"defer on both: they download in parallel and run after parsing, in document order"},
        {"id":"c","text":"No attribute, placed in <head>"},
        {"id":"d","text":"async on vendor.js, defer on app.js"}
      ],
      "correct": "b",
      "explanation": "async scripts run in arrival order, so app.js might run before vendor.js. defer keeps document order and waits for parsing to finish." },
    { "id": "ip45-fe-feweb-csp-rollout-q1", "type": "mcq",
      "prompt": "You want to add a strict CSP to a large existing site without breaking it. What is the safe first step?",
      "options": [
        {"id":"a","text":"Ship the enforcing header and fix whatever breaks"},
        {"id":"b","text":"Ship it as Content-Security-Policy-Report-Only with a reporting endpoint, fix the reported violations, then switch to enforcement"},
        {"id":"c","text":"Add 'unsafe-inline' and 'unsafe-eval' permanently"},
        {"id":"d","text":"Use a fixed nonce so inline scripts keep working"}
      ],
      "correct": "b",
      "explanation": "Report-only mode blocks nothing and reports every violation, so you find legitimate sources before enforcement. A fixed nonce or unsafe-inline would defeat the purpose of CSP." },
    { "id": "ip45-fe-feweb-etag-q1", "type": "mcq",
      "prompt": "A request carries both If-None-Match and If-Modified-Since. Which one does the server use?",
      "options": [
        {"id":"a","text":"If-Modified-Since, because timestamps are more precise"},
        {"id":"b","text":"If-None-Match; the ETag check takes precedence because it is content-based"},
        {"id":"c","text":"Both must match, otherwise 412"},
        {"id":"d","text":"Neither; the server always returns 200"}
      ],
      "correct": "b",
      "explanation": "When both validators are present, If-None-Match wins. Last-Modified has one-second precision and cannot detect reverts." }
] }
```
