---
kind: lesson
stable_key: interview-prep-45/note-feweb-node-event-loop-vs-browser
course: interview-prep-45
section: frontend
section_title: Frontend
section_position: 12
title: 'Notes: The Node.js Event Loop vs the Browser'
position: 144
estimated_minutes: 20
source:
  - knowledge/frontend/interview-roadmap.md
---

"The Event Loop and Browser Rendering Pipeline" teaches the browser model: call stack, Web APIs, the macrotask queue, the microtask queue and rendering between tasks. "Notes: Engine Internals, Memory Leaks, and Promise Microtask Mechanics" shows exactly how `.then` callbacks are queued. Frontend interviews often add a follow-up that those lessons do not answer: "What runs first: `process.nextTick`, a Promise, `setTimeout` or `setImmediate`? Is Node's event loop the same as the browser's?" This lesson covers Node's libuv phases, the two microtask-style queues Node adds, the `setTimeout` vs `setImmediate` trap, where `fs.readFile` actually does its work, and the ES-module gotcha that changes the usual answer.

## The short answer to give first

They are not the same loop. Both run one callback to completion and both drain microtasks between callbacks. The differences:

| | Browser | Node.js |
|---|---|---|
| Loop implementation | defined by the HTML spec, implemented by the browser | libuv, with fixed **phases** |
| Extra queues | none | `process.nextTick` queue, which runs **before** promise microtasks |
| `setImmediate` | not available (only old IE had it) | runs in the **check** phase, right after I/O polling |
| Rendering | style, layout and paint can happen between tasks; `requestAnimationFrame` runs before paint | no rendering step at all |
| `setTimeout(fn, 0)` | at least 0 ms, clamped to 4 ms when nested deeply | coerced to 1 ms |

## The phases of one Node loop iteration

```text
   ┌──────────────────────────┐
┌─>│ timers                   │  expired setTimeout / setInterval callbacks
│  ├──────────────────────────┤
│  │ pending callbacks        │  some deferred system errors (e.g. TCP ECONNREFUSED)
│  ├──────────────────────────┤
│  │ idle, prepare            │  internal only
│  ├──────────────────────────┤
│  │ poll                     │  wait for I/O, run I/O callbacks (fs, sockets)
│  ├──────────────────────────┤
│  │ check                    │  setImmediate callbacks
│  ├──────────────────────────┤
│  │ close callbacks          │  'close' events, e.g. socket.on('close')
│  └────────────┬─────────────┘
└───────────────┘
```

Between **every single callback** in any phase (Node 11 and later), Node drains:

1. the whole `process.nextTick` queue, then
2. the whole promise microtask queue (`.then`, `await` continuations, `queueMicrotask`),

and repeats both until they are empty. The same drain happens once the main script finishes.

The poll phase is where Node "sleeps" when there is nothing to do. It blocks waiting for I/O, but no longer than the time until the nearest timer is due, and it does not block at all if `setImmediate` callbacks are waiting.

## The classic output question

```js
// CommonJS script (node app.js with a .js file and no "type": "module")
console.log("start");

setTimeout(() => console.log("timeout"), 0);

Promise.resolve()
  .then(() => console.log("promise1"))
  .then(() => console.log("promise2"));

process.nextTick(() => console.log("nextTick"));

console.log("end");
```

Output:

```text
start
end
nextTick
promise1
promise2
timeout
```

Trace: the two synchronous logs run first. When the script ends, Node drains the nextTick queue (`nextTick`), then the promise queue. `promise2` is queued only when `promise1` finishes, but it is still part of the same drain, so it runs before the loop moves to the timers phase. `timeout` runs last.

Interview phrasing: **sync code → `process.nextTick` → promise microtasks → timers / I/O / check**.

## Gotcha: ES modules flip nextTick and promises

Run the same code as an ES module (an `.mjs` file, or `"type": "module"` in `package.json`) and the output changes:

```text
start
end
promise1
promise2
nextTick
timeout
```

An ES module is evaluated inside a promise job. When the top-level code finishes, Node is still in the middle of draining the microtask queue, so the promise callbacks run before Node gets back to the nextTick queue. If an interviewer shows you the "nextTick first" answer, mention this: it shows you understand the mechanism and are not reciting a rule.

## `setTimeout(0)` vs `setImmediate`

From the main script, the order is **not deterministic**:

```js
setTimeout(() => console.log("timeout"), 0);
setImmediate(() => console.log("immediate"));
// either order, depending on how fast the process started
```

`setTimeout(fn, 0)` becomes a 1 ms timer. If the loop reaches the timers phase after more than 1 ms has passed, the timer fires first; otherwise the loop goes through poll to check, and `immediate` prints first.

Inside an I/O callback, the order is **always** `immediate` first:

```js
const fs = require("node:fs");

fs.readFile(__filename, () => {
  setTimeout(() => console.log("timeout"), 0);
  setImmediate(() => console.log("immediate"));
});
// immediate
// timeout
```

The callback runs in the poll phase. The next phase is check, so `setImmediate` runs before the loop wraps back to timers.

Rule of thumb: use `setImmediate` when you mean "after the current I/O work", and use `setTimeout` only when you actually need a delay.

## Starvation: why `nextTick` is dangerous

Because the nextTick queue is drained completely before anything else, a callback that keeps scheduling itself blocks the event loop forever:

```js
function spin() {
  process.nextTick(spin); // I/O, timers and setImmediate never run again
}
spin();
```

The same recursion with `setImmediate` is safe. Each new `setImmediate` call queued during the check phase runs on the **next** iteration, so timers and I/O still get their turn. Recursive promise chains (`Promise.resolve().then(loop)`) starve the loop in the same way `nextTick` does, in both Node and the browser.

`process.nextTick` still has a valid use: letting a constructor or function finish, so the caller can attach event listeners, before an event is emitted:

```js
const { EventEmitter } = require("node:events");

class Conn extends EventEmitter {
  constructor() {
    super();
    // emitting synchronously here would fire before the caller's .on("ready")
    process.nextTick(() => this.emit("ready"));
  }
}

new Conn().on("ready", () => console.log("ready")); // prints "ready"
```

## Node before version 11

Older Node ran microtasks only **between phases**, not between each callback. Two timers that each schedule a promise:

```js
setTimeout(() => {
  console.log("t1");
  Promise.resolve().then(() => console.log("p1"));
}, 0);
setTimeout(() => {
  console.log("t2");
  Promise.resolve().then(() => console.log("p2"));
}, 0);
```

| Runtime | Output |
|---|---|
| Browser, Node 11+ | `t1 p1 t2 p2` |
| Node 10 and earlier | `t1 t2 p1 p2` |

Node 11 changed this to match browsers. If you see `t1 t2 p1 p2` in an old blog post, this is the reason.

## Where `fs.readFile` actually does its work

JavaScript in Node runs on one thread, but the I/O does not:

- **Network I/O** (TCP, HTTP sockets) uses the operating system's async APIs (epoll on Linux, kqueue on macOS, IOCP on Windows). No extra threads are needed.
- **File system calls, `dns.lookup`, `crypto.pbkdf2`/`scrypt`, and `zlib`** run on the **libuv thread pool**, which has 4 threads by default (`UV_THREADPOOL_SIZE` changes it, up to 1024).

`fs.readFile(path, cb)` hands the read to a pool thread. When it finishes, libuv queues `cb`, and the main thread runs it during a poll phase. Consequence: if you start eight slow `crypto.pbkdf2` calls at once, the first four run in parallel and the other four wait for a free thread, even though your code "looks" fully async. Truly CPU-heavy JavaScript belongs in `worker_threads`, not the thread pool.

## Answer template

> "Node's loop is built on libuv and runs in phases: timers, pending callbacks, poll for I/O, check for `setImmediate`, then close callbacks. After every callback it drains `process.nextTick` first, then promise microtasks. So in a CommonJS script the order is sync code, nextTick, promises, then timers. In an ES module promises come before nextTick, because the module itself runs inside a microtask. `setTimeout(0)` vs `setImmediate` is random from the main script but `setImmediate` always wins inside an I/O callback. The browser has no nextTick or setImmediate, but it does have a rendering step between tasks that Node doesn't have."

```knowledge-check
{ "questions": [
    { "id": "ip45-fe-feweb-node-loop-q1", "type": "mcq",
      "prompt": "In a CommonJS Node script, which order does this print? `setTimeout(()=>log('T'),0); Promise.resolve().then(()=>log('P')); process.nextTick(()=>log('N')); log('S');`",
      "options": [
        {"id":"a","text":"S P N T"},
        {"id":"b","text":"S N P T"},
        {"id":"c","text":"S T N P"},
        {"id":"d","text":"N S P T"}
      ],
      "correct": "b",
      "explanation": "Synchronous code runs first. When the script ends, Node drains the nextTick queue, then the promise microtask queue, and only then enters the timers phase." },
    { "id": "ip45-fe-feweb-node-loop-q2", "type": "mcq",
      "prompt": "Inside an fs.readFile callback you call setTimeout(f, 0) and then setImmediate(g). What happens?",
      "options": [
        {"id":"a","text":"f always runs first"},
        {"id":"b","text":"g always runs first"},
        {"id":"c","text":"The order is random"},
        {"id":"d","text":"Both run in the same phase, in call order"}
      ],
      "correct": "b",
      "explanation": "The I/O callback runs in the poll phase. The check phase (setImmediate) comes next, before the loop wraps around to timers. The order is random only when both are scheduled from the main script." },
    { "id": "ip45-fe-feweb-node-loop-q3", "type": "mcq",
      "prompt": "A function reschedules itself forever. Which version keeps the server answering HTTP requests?",
      "options": [
        {"id":"a","text":"process.nextTick(loop)"},
        {"id":"b","text":"Promise.resolve().then(loop)"},
        {"id":"c","text":"setImmediate(loop)"},
        {"id":"d","text":"queueMicrotask(loop)"}
      ],
      "correct": "c",
      "explanation": "nextTick and microtask queues are drained completely before the loop moves on, so self-rescheduling starves I/O. A setImmediate added during the check phase runs on the next iteration, so the poll phase still gets its turn." },
    { "id": "ip45-fe-feweb-node-loop-q4", "type": "mcq",
      "prompt": "You start 8 crypto.pbkdf2 calls at the same time with default Node settings. Why do they finish in two batches?",
      "options": [
        {"id":"a","text":"The event loop runs only one callback per phase"},
        {"id":"b","text":"pbkdf2 runs on the libuv thread pool, which has 4 threads by default"},
        {"id":"c","text":"The OS limits each process to 4 concurrent syscalls"},
        {"id":"d","text":"V8 limits concurrent promises to 4"}
      ],
      "correct": "b",
      "explanation": "File system, dns.lookup, crypto and zlib work uses the libuv thread pool, size 4 by default (UV_THREADPOOL_SIZE). Network sockets use OS async APIs instead and do not take pool threads." }
] }
```
