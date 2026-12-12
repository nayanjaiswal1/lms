---
kind: lesson
stable_key: interview-prep-45/note-fejs-iterators-modules-composition
course: interview-prep-45
section: frontend
section_title: Frontend
section_position: 12
title: 'Notes: Iterators, Generators, Modules, Map vs Object, and Composition'
position: 103
estimated_minutes: 25
source:
  - knowledge/frontend/javascript/01-runtime-event-loop.md
  - knowledge/frontend/javascript/03-promises-async.md
  - knowledge/frontend/javascript/06-patterns-polyfills.md
  - knowledge/frontend/javascript/08-language-reference.md
---

"Notes: Engine Internals, Memory Leaks, and Promise Microtask Mechanics" used generators only as the machinery behind `async`/`await`, and "Build Tools and Bundling" showed how a bundler wires up `require`. This note fills the language-level gaps around them. It covers the iteration protocol that `for...of`, spread, and destructuring all depend on, generators as lazy sequences, the real semantic differences between ES modules and CommonJS (not just the syntax), when a `Map` beats a plain object, `compose` versus `pipe`, and the one `fetch` behaviour that catches people who learned on `XMLHttpRequest`.

## The iteration protocol

Two small contracts make up the protocol. An **iterator** is any object with a `next()` method that returns `{ value, done }`. An **iterable** is any object with a `[Symbol.iterator]()` method that returns an iterator.

```js
function createIterator(arr) {
  let i = 0;
  return {
    next() {
      return i < arr.length
        ? { value: arr[i++], done: false }
        : { value: undefined, done: true };
    },
  };
}

const it = createIterator(["a", "b"]);
it.next(); // { value: "a", done: false }
it.next(); // { value: "b", done: false }
it.next(); // { value: undefined, done: true }
```

That object is an iterator but not an iterable, so `for...of` rejects it with `TypeError: ... is not iterable`. To make your own object work with `for...of`, spread, `Array.from`, and array destructuring, give it `Symbol.iterator`:

```js
class Range {
  constructor(start, end) { this.start = start; this.end = end; }
  [Symbol.iterator]() {
    let current = this.start;
    const end = this.end;
    return {
      next: () => (current <= end
        ? { value: current++, done: false }
        : { value: undefined, done: true }),
    };
  }
}

const r = new Range(1, 4);
[...r];                 // [1, 2, 3, 4]
for (const n of r) {}   // 1 2 3 4
const [first, second] = r; // 1, 2
```

Each call to `[Symbol.iterator]()` returns a fresh iterator, so the range can be looped over more than once. If it returned `this` and kept state on the instance, a second loop would find it already exhausted.

Built-in iterables: arrays, strings (iterated by code point, so `[..."😀"]` has length 1 while `"😀".length` is 2), `Map`, `Set`, `arguments`, `NodeList`, and typed arrays. Plain objects are **not** iterable. Use `Object.entries(obj)` to get an iterable of pairs.

## Generators: iterators you don't have to hand-write

A generator function (`function*`) returns an object that is both an iterator and an iterable. Execution pauses at each `yield` and resumes on the next `next()` call.

```js
function* gen() {
  yield 1;
  yield 2;
  return 3;
}
const g = gen();
g.next(); // { value: 1, done: false }
g.next(); // { value: 2, done: false }
g.next(); // { value: 3, done: true }
[...gen()]; // [1, 2]: for...of and spread ignore the value that comes with done: true
```

The `Range` class above shrinks to one method:

```js
class Range {
  constructor(start, end) { this.start = start; this.end = end; }
  *[Symbol.iterator]() {
    for (let n = this.start; n <= this.end; n++) yield n;
  }
}
```

**Lazy, possibly infinite sequences.** Nothing runs until a value is asked for, so a generator can describe an endless sequence and the consumer decides how much to take:

```js
function* naturals() {
  let n = 1;
  while (true) yield n++;
}
function* take(iterable, k) {
  if (k <= 0) return;
  for (const x of iterable) {
    yield x;
    if (--k === 0) return; // ending the loop calls the source's return(), which closes it
  }
}
[...take(naturals(), 5)]; // [1, 2, 3, 4, 5]
```

**Two-way communication.** The argument to `next(x)` becomes the value of the paused `yield` expression. `g.throw(err)` raises an error at that `yield`, and `g.return(v)` finishes the generator early (running any `finally` blocks). The `spawn` driver in the async/await note is built on exactly these three methods.

```js
function* conversation() {
  const name = yield "What is your name?";
  yield `Hello, ${name}`;
}
const c = conversation();
c.next().value;        // "What is your name?"
c.next("Ada").value;   // "Hello, Ada"
```

The first `next()` call's argument is always discarded, because no `yield` is waiting to receive it yet.

`yield*` delegates to another iterable: `function* both() { yield* [1, 2]; yield* gen(); }` yields 1, 2, 1, 2.

Where generators show up in real frontend code: redux-saga (effects as yielded values), paginated fetching with `async function*` plus `for await...of`, and lazily walking a tree (yield each node in a DFS without building an array first).

```js
async function* pages(url) {
  while (url) {
    const res = await fetch(url);
    const body = await res.json();
    yield body.items;
    url = body.next; // null on the last page ends the loop
  }
}
for await (const items of pages("/api/orders?page=1")) render(items);
```

```knowledge-check
{ "questions": [
    { "id": "ip45-fe-note-fejs-iter-q1", "type": "mcq",
      "prompt": "`const obj = { next() { return { value: 1, done: true }; } }; for (const x of obj) {}` What happens?",
      "options": [
        {"id":"a","text":"The loop body never runs, because done is true"},
        {"id":"b","text":"TypeError: obj is not iterable, because for...of looks for a [Symbol.iterator] method, not next()"},
        {"id":"c","text":"The body runs once with x = 1"},
        {"id":"d","text":"An infinite loop"}
      ],
      "correct": "b",
      "explanation": "for...of first calls obj[Symbol.iterator](). An object with only next() is an iterator, not an iterable. Add [Symbol.iterator]() { return this; } or use a generator." },
    { "id": "ip45-fe-note-fejs-iter-q2", "type": "mcq",
      "prompt": "`function* g() { const x = yield 1; console.log(x); } const it = g(); it.next('a'); it.next('b');` What is logged?",
      "options": [
        {"id":"a","text":"a"},
        {"id":"b","text":"b, because the first next() argument is discarded and the second one becomes the value of the paused yield"},
        {"id":"c","text":"undefined"},
        {"id":"d","text":"1"}
      ],
      "correct": "b",
      "explanation": "The first next() starts the generator and runs it to the first yield. No yield is waiting at that point, so 'a' is thrown away. The second next('b') resumes the paused yield with 'b'." }
] }
```

## ES modules versus CommonJS: more than syntax

```js
// ES modules
export const add = (a, b) => a + b;
export default function multiply(a, b) { return a * b; }
import multiply, { add } from "./math.js";

// CommonJS (Node's original system)
module.exports = { add };
const { add } = require("./math");
```

The differences an interviewer is actually after:

| | ES modules (`import`/`export`) | CommonJS (`require`/`module.exports`) |
|---|---|---|
| When dependencies are known | Statically, before any code runs. `import` must be at the top level with a string literal | At runtime. `require` is an ordinary function call, so it can sit inside an `if` and take a computed path |
| What you receive | **Live bindings**: a read-only view of the exporter's variable | A **copy** of whatever `module.exports` held at the moment `require` returned |
| Loading | Asynchronous graph, so top-level `await` is allowed | Synchronous, so no top-level `await` |
| Tree shaking | Possible, because the bundler can see every import and export without running code | Hard, because exports can be computed at runtime |
| Strict mode | Always | Only with `"use strict"` |
| Top-level `this` | `undefined` | `module.exports` |
| Conditional / lazy loading | `import()` returns a promise | `require` inside a function |

Live bindings are the subtle one:

```js
// counter.mjs
export let count = 0;
export function inc() { count++; }

// main.mjs
import { count, inc } from "./counter.mjs";
inc();
console.log(count); // 1: the import tracks the exporter's variable
count = 5;          // TypeError: assignment to a constant (imports are read-only)
```

```js
// counter.cjs
let count = 0;
module.exports = { count, inc() { count++; } };

// main.cjs
const { count, inc } = require("./counter.cjs");
inc();
console.log(count); // 0: destructuring copied the number when require returned
```

**Dynamic `import()`** works in both systems and returns a promise of the module namespace. It is the basis of route-level code splitting:

```js
const { default: Chart } = await import("./Chart.js");
const rules = await import(`./rules/${ruleId}.js`); // computed path, still lazy
```

With a computed path, a bundler can only guess which files might be requested, so it bundles every file that matches the pattern as a separate chunk. Keep the dynamic part narrow.

**Circular imports.** Both systems allow cycles, and both can hand you an incomplete module. CommonJS gives you the partially filled `module.exports` object at the moment of the cycle. ESM gives you bindings that may still be in the temporal dead zone, so touching them throws a `ReferenceError` until the other module finishes evaluating. In either system, the fix is to move the shared piece into a third module.

## Map versus a plain object

Both store key-value pairs, but a plain object used as a dictionary has four traps that `Map` avoids:

```js
const counts = {};
counts[{ id: 1 }] = "a";
counts[{ id: 2 }] = "b";
Object.keys(counts); // ["[object Object]"]: every object key collapsed into one string

const m = new Map();
m.set({ id: 1 }, "a").set({ id: 2 }, "b");
m.size; // 2: keys keep their identity
```

| | Plain object | `Map` |
|---|---|---|
| Key types | Strings and Symbols only (numbers become strings) | Any value, including objects and `NaN` |
| Inherited keys | `"toString" in {}` is `true`, and a `__proto__` key can rewrite the prototype | None. Starts empty |
| Size | `Object.keys(o).length`, which is O(n) | `m.size`, O(1) |
| Iteration order | Integer-like keys first in ascending order, then string keys in insertion order | Strict insertion order (what an LRU cache relies on) |
| Iterable | No, go through `Object.entries` | Yes, `for (const [k, v] of m)` |
| Frequent add/delete | Engines optimise for stable shapes, so heavy churn can deoptimise | Designed for it |
| JSON | `JSON.stringify` works directly | Needs `Object.fromEntries(m)` first |

The iteration-order row is a real output question:

```js
const o = { b: 1, 2: "x", a: 2, 1: "y" };
Object.keys(o); // ["1", "2", "b", "a"]: integer keys jump ahead
```

Use an object for records with a fixed set of known fields (and anything you serialise). Use a `Map` for dictionaries whose keys come from data, especially non-string keys or high churn. If you must use an object as a dictionary of untrusted keys, create it with `Object.create(null)` so `__proto__` and `constructor` are plain keys.

`Set` is the same idea for unique values. `[...new Set(arr)]` dedupes using the same equality as `Map` keys (SameValueZero: `NaN` equals `NaN`, objects compare by reference).

## compose versus pipe

"Functions, this, and Binding" already built `pipe` to chain curried functions. The interview twist is its mirror image. Both take a list of single-argument functions and return one function that runs them in sequence. They differ only in direction.

- `compose(f, g, h)(x)` is `f(g(h(x)))`: **right to left**, the way mathematical composition reads.
- `pipe(f, g, h)(x)` is `h(g(f(x)))`: **left to right**, the order the steps actually run in.

```js
const compose = (...fns) => (x) => fns.reduceRight((acc, fn) => fn(acc), x);
const pipe = (...fns) => (x) => fns.reduce((acc, fn) => fn(acc), x);

const addFive = (n) => n + 5;
const subtractTwo = (n) => n - 2;
const timesFour = (n) => n * 4;

compose(addFive, subtractTwo, timesFour)(5); // timesFour first: (5*4 - 2) + 5 = 23
pipe(addFive, subtractTwo, timesFour)(5);    // addFive first: ((5+5) - 2) * 4 = 32
```

Edge cases worth naming: with zero functions, both return the input unchanged (the reduce seed). Only the first function to run may take several arguments. If you need that, write `pipe` as `(first, ...rest) => (...args) => rest.reduce((acc, fn) => fn(acc), first(...args))`. Redux's `compose` and the `pipe` helper in most FP libraries follow these exact semantics, and currying (from "Functions, this, and Binding") is what turns multi-argument functions into pieces that fit.

## fetch versus XMLHttpRequest

`XMLHttpRequest` is the older, event-based API. `fetch` is promise-based and is what new code uses. The two have different error models, and the difference is a common interview question:

```js
const xhr = new XMLHttpRequest();
xhr.open("GET", "/api/user");
xhr.onload = () => console.log(xhr.status, xhr.responseText);
xhr.onerror = () => console.log("network failure");
xhr.send();
```

**`fetch` rejects only on network failure** (DNS error, offline, CORS block, abort). An HTTP 404 or 500 is a successful round trip, so the promise *fulfils*, and you have to check the status yourself:

```js
async function loadJson(url) {
  const res = await fetch(url);
  if (!res.ok) throw new Error(`HTTP ${res.status}`); // ok is true only for 200-299
  return res.json();
}
loadJson("/no-such-user.json").catch((e) => console.error(e.message)); // "HTTP 404"
```

Other differences in one line each:

- **Upload progress**: XHR has `xhr.upload.onprogress`. `fetch` has no upload-progress event, so large-upload UIs still use XHR. Download progress is possible with `fetch` by reading `res.body` as a stream.
- **Cancellation**: XHR has `xhr.abort()`. `fetch` uses an `AbortController` signal, which rejects with an `AbortError`.
- **Timeouts**: XHR has `xhr.timeout`. With `fetch`, pass `AbortSignal.timeout(5000)` as the signal.
- **Cookies**: same-origin requests send cookies by default in both. Cross-origin needs `credentials: "include"` on `fetch` or `withCredentials = true` on XHR, plus matching CORS headers from the server.
- **Body is read once**: `res.json()` consumes the stream. Calling it (or `res.text()`) a second time returns a promise that rejects with a `TypeError` ("body used already"), so use `res.clone()` if two readers need it.

```knowledge-check
{ "questions": [
    { "id": "ip45-fe-note-fejs-esm-q1", "type": "mcq",
      "prompt": "Module A has `export let n = 0; export const bump = () => n++;`. Module B does `import { n, bump } from './a.js'; bump(); console.log(n);`. What is logged?",
      "options": [
        {"id":"a","text":"0, because the import copied the value"},
        {"id":"b","text":"1, because ES module imports are live bindings to the exporter's variable"},
        {"id":"c","text":"A TypeError, because n was mutated"},
        {"id":"d","text":"undefined"}
      ],
      "correct": "b",
      "explanation": "An ESM import is a read-only live view of the exported binding, so B sees the updated value. CommonJS would have copied 0 at require time. Assigning to n from B would be the TypeError." },
    { "id": "ip45-fe-note-fejs-fetch-q1", "type": "mcq",
      "prompt": "`fetch('/missing').then(() => console.log('then')).catch(() => console.log('catch'))` where the server answers 404. What is logged?",
      "options": [
        {"id":"a","text":"catch"},
        {"id":"b","text":"then, because fetch only rejects on network-level failure. A 404 response still fulfils the promise"},
        {"id":"c","text":"Both"},
        {"id":"d","text":"Nothing"}
      ],
      "correct": "b",
      "explanation": "Check res.ok (or res.status) and throw yourself if you want HTTP errors to reach your catch block." },
    { "id": "ip45-fe-note-fejs-compose-q1", "type": "mcq",
      "prompt": "With double = x => x * 2 and inc = x => x + 1, what is compose(double, inc)(3)?",
      "options": [
        {"id":"a","text":"7"},
        {"id":"b","text":"8, because compose runs right to left: inc(3) = 4, then double(4) = 8"},
        {"id":"c","text":"6"},
        {"id":"d","text":"9"}
      ],
      "correct": "b",
      "explanation": "compose(f, g)(x) is f(g(x)). pipe(double, inc)(3) would be inc(double(3)) = 7." }
] }
```

> **Remember:** `for...of` needs `[Symbol.iterator]`, not just `next()`. ESM imports are live and read-only, while CommonJS hands you a copy. Use a `Map` when keys come from data. `compose` runs right to left and `pipe` left to right. And `fetch` fulfils on a 404.
