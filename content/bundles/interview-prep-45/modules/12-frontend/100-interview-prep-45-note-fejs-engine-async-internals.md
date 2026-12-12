---
kind: lesson
stable_key: interview-prep-45/note-fejs-engine-async-internals
course: interview-prep-45
section: frontend
section_title: Frontend
section_position: 12
title: 'Notes: Engine Internals, Memory Leaks, and Promise Microtask Mechanics'
position: 100
estimated_minutes: 30
source:
  - knowledge/frontend/javascript/01-runtime-event-loop.md
  - knowledge/frontend/javascript/03-promises-async.md
  - knowledge/frontend/javascript/08-language-reference.md
---


"The Event Loop and Browser Rendering Pipeline" gave you the micro/macrotask rule, and "Promises From Scratch" built a working promise. This note goes one level lower. It covers what the engine does before your first line runs, how V8 turns source into machine code, the four classic memory leaks, how a `.then` callback actually reaches the microtask queue, and how `async`/`await` breaks down into a generator plus a driver. It finishes with the harder promise-chain output puzzles that need all of that to answer.

## Execution context: creation phase, then execution phase

Every time code runs (the global script, a function call, or an `eval`), the engine builds an **execution context**. It holds three things: a lexical environment (`let`/`const`/functions), a variable environment (`var`), and the `this` binding.

A context goes through two passes:

1. **Creation.** The engine scans the code, sets up memory for every declaration (`var` gets `undefined`, function declarations get their full body, `let`/`const` are registered but left uninitialized), and decides `this`.
2. **Execution.** The code runs line by line and assigns values.

```js
console.log(a);    // undefined: memory for `a` exists after the creation pass
console.log(sum);  // [Function: sum]: declarations are stored whole
var a = 10;
function sum(x, y) { return x + y; }
```

"Hoisting" is just the visible effect of the creation pass. Nothing physically moves. Each function call pushes a new context onto the **call stack** (LIFO). Recursing too deep gives "Maximum call stack size exceeded".

> **Remember:** hoisting is the creation pass of an execution context. Declarations get memory before any line executes.

## How V8 runs your code

![V8 script streamer thread parsing off the main thread](/course-media/interview-prep-45/v8-script-streamer-thread.png "V8 parses scripts on a streamer thread while the main thread keeps working")

```text
Source -> Parser -> AST -> Ignition (interpreter, bytecode) -> TurboFan (optimizing JIT) -> machine code
```

- **Ignition** interprets bytecode right away, so startup is fast.
- While the code runs, the engine profiles it. Hot functions that always see the same object shapes and types get compiled by **TurboFan** into optimized machine code.
- If an assumption breaks (a function that always got numbers suddenly gets a string, or an object's shape changes), the engine **deoptimizes** back to bytecode. This is why changing a prototype with `Object.setPrototypeOf` at runtime, or adding properties in a different order, can make code slower.

**Garbage collection: mark-and-sweep.** Starting from the roots (global object, current call stack), the collector marks every object it can reach. Everything left unmarked is unreachable and gets swept. "Reachable" is the only test. Being "unused" does not matter.

```js
let obj = { name: "js" };
obj = null; // nothing reaches the object any more -> eligible for collection
```

## The four classic memory leaks

Each leak below is the same problem: something reachable from a root still holds a reference you forgot about.

```js
// 1. Accidental global: assigning to an undeclared name in sloppy mode
function load() {
  cache = new Array(1e6); // no let/const -> becomes window.cache, lives forever
}

// 2. Forgotten timer: the callback (and everything it closes over) stays alive
const data = fetchHugeData();
const id = setInterval(() => render(data), 1000);
// fix: clearInterval(id) when the view is torn down

// 3. Closure holding more than it needs
function create() {
  const huge = new Array(1e6).fill("x");
  return () => huge[0]; // keeps the whole array alive, not just one element
}

// 4. Detached DOM node still referenced from JS
let btn = document.getElementById("btn");
btn.remove();  // gone from the page...
btn = null;    // ...but only collectable once JS lets go too
```

The fixes follow the same pattern. Use strict mode or modules so undeclared assignments throw. Clear timers and remove listeners in teardown (a `useEffect` cleanup, for example). Copy out only the value a closure needs. Drop references to removed nodes, or keep per-node data in a `WeakMap`.

> **Remember:** a leak is an object that is still reachable but no longer useful. Timers, listeners, closures and detached DOM nodes are the usual culprits.

```knowledge-check
{ "questions": [
    { "id": "ip45-fe-note-fejs-leak-q1", "type": "mcq",
      "prompt": "A component calls `el.remove()` on a large DOM subtree but keeps `this.el = el` on a long-lived object. What happens to the subtree?",
      "options": [
        {"id":"a","text":"It is garbage collected as soon as it leaves the document"},
        {"id":"b","text":"It stays in memory as a detached DOM tree, because it is still reachable through this.el"},
        {"id":"c","text":"The browser throws when the reference is read"},
        {"id":"d","text":"Only the root element is kept; its children are collected"}
      ],
      "correct": "b",
      "explanation": "Mark-and-sweep only collects unreachable objects. Removing a node from the document does not matter while a JS reference still reaches it, and that reference keeps all its descendants alive too." }
] }
```

## How a `.then` callback actually gets queued

A promise holds a state, a result, and two lists of pending reactions (fulfil and reject). What `.then` does depends on whether the promise has settled yet:

| You write | What the engine does (synchronously) |
|---|---|
| `p.then(cb)` on an already settled `p` | enqueues a reaction job for `cb` on the microtask queue right now |
| `p.then(cb)` on a pending `p` | only appends a reaction record to `p`'s list. Nothing is queued yet |
| `resolve(v)` / `reject(e)` later | sets state and result, then enqueues one job per reaction attached so far |
| `await x` | wraps `x` in a promise and attaches the rest of the function as a reaction, the same path as `.then` |

Three consequences come up in output-order questions:

- **Queuing is not running.** A job runs only at a microtask checkpoint, after the call stack empties. The checkpoint drains the whole queue, including jobs added during the drain.
- **A chain is not pre-queued.** `p.then(a).then(b)`: each `.then` returns a new derived promise. `b`'s job is queued only when `a` finishes and resolves that derived promise. So `a` and `b` run in separate microtasks, and other queued jobs can run between them.
- **Returning a promise from a handler costs extra ticks.** The engine has to call the returned promise's own `then` to adopt its state, which adds about two microtask hops. That's why such chains finish "late" in ordering puzzles.

`setTimeout` takes a completely different path. The callback goes to the host (the browser's timer system, or libuv in Node). The host waits out the delay and then posts a task to the macrotask queue. Even `setTimeout(fn, 0)` needs a full event-loop turn, so every queued microtask beats it. Browsers also clamp deeply nested timers to at least 4 ms.

```js
Promise.resolve()
  .then(function a() {
    Promise.resolve().then(function d() { console.log("d"); });
    Promise.resolve().then(function e() { console.log("e"); });
    throw new Error("boom");
  })
  .catch(function b() { console.log("b"); })
  .then(function c() { console.log("c"); });
// d, e, b, c
```

Trace: `a` runs as a microtask. It queues `d`, then `e` (both promises are already settled), then throws. The throw rejects `a`'s derived promise, which queues `b` *behind* `d` and `e`. `b` returns normally, so the promise after `.catch` is fulfilled and `c` is queued last.

> **Remember:** `.then` on a settled promise queues immediately. On a pending one, it only registers, and the job is queued when the promise settles.

## async/await is a generator plus a driver

An `async` function behaves like a generator whose `yield` points are the `await`s, driven by a small loop that resumes it through the microtask queue:

```js
// What you write
async function fetchUser(id) {
  const res = await fetch(`/api/users/${id}`);
  return res.json();
}

// Roughly what the engine does
function fetchUserDesugared(id) {
  return spawn(function* () {
    const res = yield fetch(`/api/users/${id}`);
    return res.json();
  });
}

function spawn(genFunc) {
  const gen = genFunc();
  return new Promise((resolve, reject) => {
    function step(nextFn, arg) {
      let result;
      try {
        result = nextFn.call(gen, arg);
      } catch (err) {
        return reject(err);            // a throw inside rejects the returned promise
      }
      const { value, done } = result;
      if (done) return resolve(value); // `return` resolves the returned promise
      Promise.resolve(value).then(
        (val) => step(gen.next, val),  // resume with the value
        (err) => step(gen.throw, err), // or throw into the generator at the await
      );
    }
    step(gen.next);
  });
}
```

This maps directly onto the rules you already use:

- Code before the first `await` runs synchronously when you call the function.
- `await` always suspends and resumes in a microtask, even when the value is not a promise (`await null`).
- An `async` function always returns a promise. A `throw` inside it does not throw at the call site. It rejects that promise. That's why `try/catch` around an un-awaited call catches nothing.
- A rejected `await` is delivered with `gen.throw`, which is why a normal `try/catch` around the `await` works.

For reference, a generator pauses at each `yield` and resumes on the next `next()`. The object it returns is an **iterator**: anything whose `next()` returns `{ value, done }`.

```js
function* count() { yield 1; yield 2; }
const g = count();
g.next(); // { value: 1, done: false }
g.next(); // { value: 2, done: false }
g.next(); // { value: undefined, done: true }
for (const v of count()) console.log(v); // 1 2
```

```knowledge-check
{ "questions": [
    { "id": "ip45-fe-note-fejs-asyncthrow-q1", "type": "mcq",
      "prompt": "`async function f() { throw new Error('x'); } try { f(); } catch (e) { console.log('caught'); }` What happens?",
      "options": [
        {"id":"a","text":"'caught' is logged"},
        {"id":"b","text":"Nothing is logged; f() returns a rejected promise, and since nobody awaits or catches it, it becomes an unhandled rejection"},
        {"id":"c","text":"A SyntaxError, async functions can't throw"},
        {"id":"d","text":"The error is thrown synchronously after a microtask"}
      ],
      "correct": "b",
      "explanation": "A throw inside an async function rejects the promise it returns instead of throwing at the call site. You need `await f()` inside try/catch, or `f().catch(...)`." }
] }
```

## Promise chain puzzles worth tracing out loud

Two rules decide all of these. A rejection skips every `.then` until it reaches a `.catch` (or a `.then` with a second argument). After a `.catch` returns normally, the chain is *fulfilled* again.

```js
function job(ok) {
  return new Promise((resolve, reject) => (ok ? resolve("success") : reject("error")));
}

job(true)
  .then((d) => { console.log(d); return job(true); })                     // "success"
  .then((d) => { if (d !== "victory") throw "Defeat"; return job(true); })
  .then((d) => console.log(d))                                            // skipped
  .catch((e) => { console.log(e); return job(false); })                   // "Defeat"
  .then((d) => { console.log(d); return job(true); })                     // skipped
  .catch((e) => { console.log(e); return "Error caught"; })               // "error"
  .then((d) => { console.log(d); return new Error("test"); })             // "Error caught"
  .then((d) => console.log("Success:", d.message))                        // "Success: test"
  .catch((d) => console.log("Error:", d.message));
// success, Defeat, error, Error caught, Success: test
```

The last step is the classic trap. **Returning** an `Error` object is just returning a value, so the chain stays fulfilled. To reject, `throw new Error("test")` or `return Promise.reject(new Error("test"))`.

Resolving with a promise adopts that promise's state, so nesting unwraps:

```js
const first = new Promise((r) => r("First!"));
const second = new Promise((r) => r(first));
second.then((v) => console.log(v)); // "First!", not a Promise object
```

**"Run these in order" is a common bug.** Creating a promise starts its work immediately, so an array of promises is already running in parallel:

```js
// Not sequential: all three timers started when the array was built
const tasks = [fetchA(), fetchB(), fetchC()];

// Sequential: store functions, and start each only after the previous one finishes
async function runInOrder(factories) {
  const results = [];
  for (const make of factories) results.push(await make());
  return results;
}
runInOrder([fetchA, fetchB, fetchC]);
```

If a "sequential" version prints in order only because the delays are equal, it isn't really sequential. Pass factories, not promises.

Three smaller output facts from the same family:

- A value returned from inside a `setTimeout` callback is lost. The outer function returned `undefined` long before. That is the original reason callbacks, and then promises, exist.
- Independent timers fire in order of expiry, not call order. `setTimeout(a, 1000); setTimeout(b, 500); setTimeout(c, 0); d();` logs `d, c, b, a`.
- A long synchronous loop (`while (Date.now() - start < 3000) {}`) freezes everything, timers included. A timer's delay is a *minimum*, never a guarantee.

> **Remember:** returning an `Error` doesn't reject, only `throw` or `Promise.reject` does. And a promise starts working the moment it is created, so sequence work with factories plus `await`.

```knowledge-check
{ "questions": [
    { "id": "ip45-fe-note-fejs-chain-q1", "type": "mcq",
      "prompt": "`Promise.resolve().then(() => new Error('x')).then(v => console.log('then', v.message)).catch(e => console.log('catch', e.message));` What is logged?",
      "options": [
        {"id":"a","text":"catch x"},
        {"id":"b","text":"then x, because returning an Error object is just returning a value, so the next promise is fulfilled with it"},
        {"id":"c","text":"Both lines"},
        {"id":"d","text":"Nothing"}
      ],
      "correct": "b",
      "explanation": "Only a throw (or returning a rejected promise) makes the derived promise reject. A returned Error instance is an ordinary fulfilment value." }
] }
```
