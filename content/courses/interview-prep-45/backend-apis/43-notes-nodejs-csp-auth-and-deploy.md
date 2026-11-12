---
kind: lesson
id_key: interview-prep-45/note-nodejs-csp-auth-and-deploy
course: interview-prep-45
section: backend-apis
section_title: "APIs, Security & Deployment"
section_position: 11
section_group: "Backend"
title: "Notes: Express, CSP, Auth Basics and Deploying a SPA"
position: 43
estimated_minutes: 25
source:
    - backend-deploy.md
---

Notes from learning the Node side of the web stack: a minimal Express server, a Content-Security-Policy experiment, API and auth fundamentals, build tooling, and how a React single-page app gets deployed. CSP theory is in the web security lesson and token auth in the API security lesson; this lesson keeps the hands-on experiment and the deployment steps.

## Express basics

```bash
npm init
npm install express
npm install nodemon     # restart on file change
```

```js
const express = require("express");
const app = express();

app.get("/", (req, res) => {
  res.send("Hello");
});

app.listen(3000);
```

```knowledge-check
{ "questions": [
    { "id": "backend-apis-n43-express-q1", "type": "mcq",
      "prompt": "What is `nodemon` for?",
      "options": [
        {"id":"a","text":"Restarting the Node server automatically when files change during development"},
        {"id":"b","text":"Minifying production bundles"},
        {"id":"c","text":"Terminating TLS"},
        {"id":"d","text":"Running database migrations"}
      ], "correct": "a",
      "explanation": "nodemon watches files and restarts the process; it is a dev tool." }
] }
```

## Content-Security-Policy experiment

A middleware sets the header on every response, and `express.static` serves a `public` folder:

```js
const express = require("express");
const app = express();

app.use((req, res, next) => {
  res.setHeader(
    "Content-Security-Policy",
    "default-src 'self';" + "script-src 'self' https://unpkg.com;"
  );
  next();
});

app.use(express.static(__dirname + "/public"));
app.get("/", (req, res) => res.sendFile(__dirname + "/public/index.html"));
app.listen(3000);
```

Results of the experiment:
- A page loading the React UMD build from `https://unpkg.com` works, because unpkg is allow-listed in `script-src`.
- An inline `<script>` is blocked. (The test page's inline script was a short-polling stub: `getDataFromApi = async () => {}`.)
- Adding `'unsafe-inline'` makes it run, but weakens XSS protection because injected inline scripts run too.

Safer options than `'unsafe-inline'`: move the code to an external `.js` file, or use a per-request nonce (`script-src 'nonce-<random>'` with `<script nonce="...">`) or a hash. In production use the `helmet` package (`helmet.contentSecurityPolicy`) rather than hand-writing headers. See the web security lesson for the full threat model.

```knowledge-check
{ "questions": [
    { "id": "backend-apis-n43-csp-q1", "type": "mcq",
      "prompt": "With `script-src 'self' https://unpkg.com`, what happens to an inline `<script>` block?",
      "options": [
        {"id":"a","text":"It is blocked unless you add a nonce, hash or 'unsafe-inline'"},
        {"id":"b","text":"It runs because it is on the same origin"},
        {"id":"c","text":"It runs only on HTTPS"},
        {"id":"d","text":"It is rewritten by the browser"}
      ], "correct": "a",
      "explanation": "Inline scripts need explicit permission; a nonce or hash is the safe way." },
    { "id": "backend-apis-n43-csp-q2", "type": "mcq",
      "prompt": "Why avoid `'unsafe-inline'`?",
      "options": [
        {"id":"a","text":"It lets any injected inline script run, undoing XSS protection"},
        {"id":"b","text":"It slows down Express"},
        {"id":"c","text":"It blocks unpkg"},
        {"id":"d","text":"It disables caching"}
      ], "correct": "a",
      "explanation": "CSP's value is refusing unknown inline code; unsafe-inline removes that." }
] }
```

## APIs, endpoints and JSON in Node

- **API**: a contract for programs to talk to each other.
- **Endpoint**: a URL path with its parameters and authentication requirements.
- **JSON**: the usual data format. `JSON.parse` turns a string into an object; `JSON.stringify` turns an object into a string.

```js
const https = require("https");

https.get("https://api.example.com/data", (response) => {
  let body = "";
  response.on("data", (chunk) => (body += chunk));
  response.on("end", () => console.log(JSON.parse(body)));
});
```

Node apps can be written in JavaScript or TypeScript.

```knowledge-check
{ "questions": [
    { "id": "backend-apis-n43-json-q1", "type": "mcq",
      "prompt": "You receive a response body as a string and need an object. Which call?",
      "options": [
        {"id":"a","text":"JSON.parse"},
        {"id":"b","text":"JSON.stringify"},
        {"id":"c","text":"Object.freeze"},
        {"id":"d","text":"String.split"}
      ], "correct": "a",
      "explanation": "parse: string to object; stringify: object to string." }
] }
```

## Authentication: sessions vs tokens

Why authenticate: the server must know who is calling. Basic flow: the client sends credentials and the server answers yes or no.

A bare "yes" cannot be cached and reused, because a client could fake it. So the server gives back something verifiable:
- **Server-side session**: the server stores an identifier (and state) and the client sends the identifier back on each request.
- **Token**: the server issues a signed token without storing permission state, and the client sends it on every request.

The client stores it in `localStorage` or a cookie. See the API security lesson for JWT and cookie trade-offs (httpOnly cookies resist XSS theft; `localStorage` does not).

```knowledge-check
{ "questions": [
    { "id": "backend-apis-n43-auth-q1", "type": "mcq",
      "prompt": "What is the main difference between a session and a token approach?",
      "options": [
        {"id":"a","text":"Sessions keep state on the server; tokens carry verifiable claims so the server need not store them"},
        {"id":"b","text":"Sessions need HTTPS, tokens do not"},
        {"id":"c","text":"Tokens cannot be stored in cookies"},
        {"id":"d","text":"Sessions never expire"}
      ], "correct": "a",
      "explanation": "Server-side sessions are stateful; tokens are self-contained and stateless to the server." }
] }
```

## Build tools: Babel and Parcel

- **Babel** compiles modern JS/JSX to code older environments run.
- **HMR** (hot module replacement) swaps changed modules in the browser without a full reload.
- **Parcel** is a zero-config bundler: watching, caching, bundling, minification, compression, consistent hashing, code splitting, differential bundling, older-browser support and tree shaking.

```bash
npx parcel build index.html
```

The bundling lesson in the frontend section covers bundlers in more depth.

```knowledge-check
{ "questions": [
    { "id": "backend-apis-n43-build-q1", "type": "mcq",
      "prompt": "What does tree shaking do?",
      "options": [
        {"id":"a","text":"Removes unused exports from the bundle"},
        {"id":"b","text":"Restarts the dev server"},
        {"id":"c","text":"Compiles JSX to JS"},
        {"id":"d","text":"Encrypts the bundle"}
      ], "correct": "a",
      "explanation": "Dead code that nothing imports is dropped to shrink the bundle." }
] }
```

## Deploying a React SPA

Checklist: test, optimize, build, upload, configure the server.

Lazy-load routes so users download a page only when they visit it:

```jsx
const NewQuote = React.lazy(() => import("./pages/NewQuote"));

<Suspense fallback={<div>Loading...</div>}>
  <Switch>
    <Route path="/new-quote" component={NewQuote} />
  </Switch>
</Suspense>
```

`npm run build` produces a `build` folder: a static site (HTML, CSS, JS) you can put on any static host such as Google Firebase, AWS or GitHub Pages.

Firebase Hosting:

```bash
npm install -g firebase-tools
firebase login
firebase init
# choose Hosting -> pick the project -> public directory: build
# configure as a single-page app: yes -> GitHub integration: skip
firebase deploy
```

The single-page-app answer rewrites all routes to `index.html` so client-side routing survives a refresh.

```knowledge-check
{ "questions": [
    { "id": "backend-apis-n43-spa-q1", "type": "mcq",
      "prompt": "Why configure Firebase Hosting as a single-page app?",
      "options": [
        {"id":"a","text":"So every path serves index.html and client-side routes work on refresh"},
        {"id":"b","text":"To enable server-side rendering"},
        {"id":"c","text":"To compile the app"},
        {"id":"d","text":"To enable a database"}
      ], "correct": "a",
      "explanation": "Without the rewrite, a deep link returns 404 because no such file exists." },
    { "id": "backend-apis-n43-spa-q2", "type": "mcq",
      "prompt": "What does `React.lazy` with `Suspense` achieve?",
      "options": [
        {"id":"a","text":"Loads a route's code on demand, showing a fallback while it loads"},
        {"id":"b","text":"Caches API responses"},
        {"id":"c","text":"Pre-renders on the server"},
        {"id":"d","text":"Removes unused CSS"}
      ], "correct": "a",
      "explanation": "Dynamic import splits the bundle; Suspense renders the fallback until the chunk arrives." }
] }
```

## AWS deployment services

- **Elastic Beanstalk**: a managed platform that provisions EC2, load balancing, auto-scaling groups, CloudWatch monitoring and S3 for you.
- Related building blocks: load balancer (LB), SNS (notifications), S3 (storage).
- CI/CD toolchain: **CodePipeline** (orchestrates stages), **CodeBuild** (builds and tests), **CodeDeploy** (rolls out to targets), plus EBS volumes for instance storage (the source says EBS here, but in a CI/CD toolchain it most likely means **Elastic Beanstalk**, the deployment target; EBS proper is block storage attached to EC2).
- Still to learn from the notes: Route 53 (DNS), cron jobs, and architecture patterns.

```knowledge-check
{ "questions": [
    { "id": "backend-apis-n43-aws-q1", "type": "mcq",
      "prompt": "Which AWS service builds and tests code inside a CI/CD pipeline?",
      "options": [
        {"id":"a","text":"CodeBuild"},
        {"id":"b","text":"CodeDeploy"},
        {"id":"c","text":"Route 53"},
        {"id":"d","text":"SNS"}
      ], "correct": "a",
      "explanation": "CodeBuild compiles and tests; CodeDeploy ships; CodePipeline connects the stages." }
] }
```

## Key takeaways

- Express: `app.get`, `app.listen`, `express.static`; nodemon for dev restarts.
- CSP: allow-list sources, block inline scripts; use a nonce or hash (not `'unsafe-inline'`); `helmet` in production.
- JSON: `parse` vs `stringify`; sessions are server-state, tokens are self-contained.
- A React build is a static site: lazy-load routes, `npm run build`, host on Firebase/S3/Pages with an SPA rewrite.
- AWS: Beanstalk for managed hosting; CodePipeline, CodeBuild and CodeDeploy for CI/CD.
