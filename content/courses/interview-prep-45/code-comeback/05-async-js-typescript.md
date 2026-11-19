---
kind: quiz
id_key: interview-prep-45/code-comeback/async-js-typescript
course: interview-prep-45
section: code-comeback
section_title: 100-Day Code Comeback
section_position: 100
section_group: Personal practice
title: Code Comeback — Async JS & TypeScript
position: 5
estimated_minutes: 180
source:
- 100-Day Coding Comeback Plan (user supplied)
pass_percentage: 70
duration_minutes: 180
questions:
- id_key: d22-order-basic
  type: mcq
  difficulty: intermediate
  points: 2
  prompt: |-
    **Day 22.** Predict the output (space separated).

    ```js
    console.log('A');
    setTimeout(() => console.log('B'), 0);
    Promise.resolve().then(() => console.log('C'));
    queueMicrotask(() => console.log('D'));
    console.log('E');
    ```
  multiple: false
  options:
  - text: A E B C D
    correct: false
  - text: A E C D B
    correct: true
  - text: A B C D E
    correct: false
  - text: A C D E B
    correct: false
  explanation: Synchronous code runs first (A, E). Then the microtask queue drains in order (the promise callback C, then queueMicrotask D). The timer callback is a macrotask and runs last (B), even with a 0 ms delay.
- id_key: d22-order-nested
  type: mcq
  difficulty: advanced
  points: 3
  prompt: |-
    **Day 22.** Predict the output (space separated).

    ```js
    Promise.resolve()
      .then(() => { console.log('P1'); setTimeout(() => console.log('T2'), 0); })
      .then(() => console.log('P2'));
    setTimeout(() => console.log('T1'), 0);
    setTimeout(() => console.log('T3'), 0);
    ```
  multiple: false
  options:
  - text: P1 P2 T1 T2 T3
    correct: false
  - text: P1 P2 T1 T3 T2
    correct: true
  - text: T1 T3 P1 P2 T2
    correct: false
  - text: P1 T1 T3 P2 T2
    correct: false
  explanation: The whole microtask chain (P1 then P2) finishes before any timer. T1 and T3 were registered during the script; T2 is registered later, inside P1, so it queues behind them.
- id_key: d22-order-async
  type: mcq
  difficulty: advanced
  points: 3
  prompt: |-
    **Day 22.** Predict the output (space separated).

    ```js
    async function f() {
      console.log('0');
      await null;
      console.log('2');
    }
    f();
    Promise.resolve().then(() => console.log('3'));
    console.log('1');
    console.log('4');
    ```
  multiple: false
  options:
  - text: 0 2 1 3 4
    correct: false
  - text: 0 1 4 2 3
    correct: true
  - text: 0 1 2 3 4
    correct: false
  - text: 0 1 4 3 2
    correct: false
  explanation: 'An async function runs synchronously until its first `await`: it prints 0 and suspends. The script continues (1, 4). Then microtasks run in queue order: the continuation of `f` (2) was queued before the `.then` callback (3).'
- id_key: d22-order-tick
  type: mcq
  difficulty: advanced
  points: 3
  prompt: |-
    **Day 22.** Predict the output in a CommonJS Node script (space separated).

    ```js
    Promise.resolve().then(() => console.log('promise'));
    process.nextTick(() => console.log('tick'));
    setTimeout(() => console.log('timeout'), 0);
    ```
  multiple: false
  options:
  - text: promise tick timeout
    correct: false
  - text: tick promise timeout
    correct: true
  - text: tick timeout promise
    correct: false
  - text: timeout tick promise
    correct: false
  explanation: After the main script, Node drains the `process.nextTick` queue before the promise microtask queue, and both before timers.
- id_key: d22-scheduler
  type: coding
  difficulty: expert
  points: 6
  prompt: '**Day 22 — Event loop simulator.** Model the Node event loop. Input is a list of items that make up the main script, in order. Each item is `{id, kind, delay, then}`, where `kind` is `sync`, `tick` (nextTick), `micro` (promise/queueMicrotask) or `timeout`; `delay` (ms, timeouts only) and `then` (child items, optional) may be missing. Running an item records its `id`, then schedules its children: a `sync` child runs immediately inline, `tick` and `micro` children join their queues, and a `timeout` child fires `delay` ms after the current virtual time. Rules: after the script (and after every timer) drain all ticks, then all microtasks, repeating until both queues are empty; ticks queued during a microtask run after the microtask queue drains. Timers fire ordered by (due time, creation order). Return the array of ids in execution order; the harness prints it as JSON.'
  languages:
  - javascript
  starter_code:
    javascript: |
      // ===== YOUR CODE (edit only this block) =====
      function simulate(script) {
        // return the ids in execution order
      }
      // ===== END YOUR CODE =====

      // ===== harness: do not edit below this line =====
      const input = JSON.parse(require('fs').readFileSync(0, 'utf8'));
      console.log(JSON.stringify(simulate(input)));
  test_cases:
  - stdin: '[{"id":"A","kind":"sync"},{"id":"B","kind":"timeout","delay":0},{"id":"C","kind":"micro"},{"id":"D","kind":"tick"},{"id":"E","kind":"sync"}]'
    expected: '["A","E","D","C","B"]'
    hidden: false
    weight: 1
  - stdin: '[{"id":"T1","kind":"timeout","delay":10,"then":[{"id":"m1","kind":"micro"},{"id":"T3","kind":"timeout","delay":0}]},{"id":"T2","kind":"timeout","delay":10},{"id":"T0","kind":"timeout","delay":5}]'
    expected: '["T0","T1","m1","T2","T3"]'
    hidden: true
    weight: 1
  - stdin: '[{"id":"p1","kind":"micro","then":[{"id":"t1","kind":"tick"},{"id":"p2","kind":"micro"}]},{"id":"p3","kind":"micro"}]'
    expected: '["p1","p3","p2","t1"]'
    hidden: true
    weight: 1
  - stdin: '[{"id":"x","kind":"tick","then":[{"id":"y","kind":"micro","then":[{"id":"z","kind":"tick"}]},{"id":"w","kind":"tick"}]},{"id":"m","kind":"micro"}]'
    expected: '["x","w","m","y","z"]'
    hidden: true
    weight: 1
  - stdin: '[{"id":"s","kind":"sync","then":[{"id":"inner","kind":"sync","then":[{"id":"deep","kind":"micro"}]},{"id":"later","kind":"timeout","delay":20}]},{"id":"end","kind":"sync"}]'
    expected: '["s","inner","end","deep","later"]'
    hidden: true
    weight: 1
  explanation: Ticks have priority over microtasks, and the pair is drained completely after the script and after every timer callback. A tick queued from inside a microtask waits until the microtask queue is empty, then the loop restarts at the tick queue.
- id_key: d23-sleep
  type: coding
  difficulty: beginner
  points: 2
  prompt: '**Day 23 — sleep(ms).** Implement `sleep(ms, setTimeoutFn)` returning a promise that resolves (with no value) after `ms` using the injected `setTimeoutFn(fn, ms)`. The harness uses a fake clock so no real time passes. It starts every `parallel` sleep at once, runs `seq` as sequential `await sleep(ms)` calls, advances the clock by `total`, then prints the log of `"<id>@<time>"` entries in resolution order, as JSON.'
  languages:
  - javascript
  starter_code:
    javascript: |
      // Fake clock (read-only): time only moves when the harness calls advance().
      function makeClock() {
        let now = 0;
        let seq = 0;
        const timers = [];
        const flush = async () => { for (let i = 0; i < 50; i++) await Promise.resolve(); };
        const next = (end) => timers
          .filter((t) => !t.off && !t.done && t.at <= end)
          .sort((a, b) => a.at - b.at || a.seq - b.seq)[0];
        return {
          now: () => now,
          setTimeout(fn, ms) { const t = { at: now + ms, seq: seq++, fn, off: false, done: false }; timers.push(t); return t; },
          clearTimeout(t) { if (t) t.off = true; },
          pending: () => timers.filter((t) => !t.off && !t.done).length,
          advanceTo(end) {
            for (let t = next(end); t; t = next(end)) { now = t.at; t.done = true; t.fn(); }
            now = end;
          },
          async advance(ms) {
            const end = now + ms;
            await flush();
            for (let t = next(end); t; t = next(end)) { now = t.at; t.done = true; t.fn(); await flush(); }
            now = end;
            await flush();
          },
        };
      }
      const clock = makeClock();
      // ===== YOUR CODE (edit only this block) =====
      function sleep(ms, setTimeoutFn) {
        // return a promise
      }
      // ===== END YOUR CODE =====

      // ===== harness: do not edit below this line =====
      const input = JSON.parse(require('fs').readFileSync(0, 'utf8'));
      const log = [];
      const st = (fn, ms) => clock.setTimeout(fn, ms);
      (async () => {
        input.parallel.forEach((p) => sleep(p.ms, st).then(() => log.push(p.id + '@' + clock.now())));
        (async () => {
          for (let i = 0; i < input.seq.length; i++) {
            await sleep(input.seq[i], st);
            log.push('s' + i + '@' + clock.now());
          }
        })();
        await clock.advance(input.total);
        console.log(JSON.stringify(log));
      })();
  test_cases:
  - stdin: '{"parallel":[{"id":"a","ms":30},{"id":"b","ms":10}],"seq":[],"total":100}'
    expected: '["b@10","a@30"]'
    hidden: false
    weight: 1
  - stdin: '{"parallel":[],"seq":[10,20,5],"total":100}'
    expected: '["s0@10","s1@30","s2@35"]'
    hidden: true
    weight: 1
  - stdin: '{"parallel":[{"id":"p","ms":25}],"seq":[10,10,10],"total":28}'
    expected: '["s0@10","s1@20","p@25"]'
    hidden: true
    weight: 1
  - stdin: '{"parallel":[{"id":"z","ms":0}],"seq":[],"total":0}'
    expected: '["z@0"]'
    hidden: true
    weight: 1
  explanation: '`new Promise` plus the injected timer is the whole function. Injecting the timer is what makes it testable: the harness controls when it fires.'
- id_key: d23-promisify
  type: coding
  difficulty: intermediate
  points: 3
  prompt: '**Day 23 — promisify.** Implement `promisify(fn)` for Node-style functions whose last argument is a callback `(err, value)`. The returned function returns a promise that rejects with `err` when it is truthy, otherwise resolves with `value`. It must forward arguments, keep the caller''s `this`, and turn a synchronous throw inside `fn` into a rejection. The harness prints a JSON array with `ok:<json value>` or `err:<message>` per case.'
  languages:
  - javascript
  starter_code:
    javascript: |
      // ===== YOUR CODE (edit only this block) =====
      function promisify(fn) {
        // return a function that returns a promise
      }
      // ===== END YOUR CODE =====

      // ===== harness: do not edit below this line =====
      const input = JSON.parse(require('fs').readFileSync(0, 'utf8'));
      const fns = {
        add: (a, b, cb) => cb(null, a + b),
        fail: (cb) => cb(new Error('boom')),
        thrower: (cb) => { throw new Error('sync'); },
        later: (x, cb) => Promise.resolve().then(() => cb(null, x * 2)),
        getK: function (cb) { cb(null, this.k); },
        none: (cb) => cb(null),
      };
      (async () => {
        const out = [];
        for (const c of input) {
          try {
            out.push('ok:' + JSON.stringify(await promisify(fns[c.fn]).call({ k: 5 }, ...c.args)));
          } catch (e) {
            out.push('err:' + e.message);
          }
        }
        console.log(JSON.stringify(out));
      })();
  test_cases:
  - stdin: '[{"fn":"add","args":[2,3]},{"fn":"fail","args":[]},{"fn":"later","args":[21]}]'
    expected: '["ok:5","err:boom","ok:42"]'
    hidden: false
    weight: 1
  - stdin: '[{"fn":"thrower","args":[]},{"fn":"getK","args":[]},{"fn":"none","args":[]}]'
    expected: '["err:sync","ok:5","ok:undefined"]'
    hidden: true
    weight: 1
  - stdin: '[{"fn":"add","args":[0,0]},{"fn":"later","args":[0]}]'
    expected: '["ok:0","ok:0"]'
    hidden: true
    weight: 1
  explanation: The executor already converts a synchronous throw into a rejection, so no extra try/catch is needed. Use `fn.call(this, ...)` to keep the receiver.
- id_key: d23-chain
  type: coding
  difficulty: intermediate
  points: 4
  prompt: '**Day 23 — Sequential chain with recovery.** Implement `async chain(initial, fns, recover)`. Run `fns` one after another, feeding each the previous result (a function may return a value or a promise). If one throws or rejects, the remaining functions are skipped and, when `recover` is given, its return value (which may be a promise) becomes the result; when `recover` is absent, or throws, the returned promise rejects. The harness prints `{"called":[names run],"ok":value}` or `{"called":[...],"error":message}`.'
  languages:
  - javascript
  starter_code:
    javascript: |
      // ===== YOUR CODE (edit only this block) =====
      async function chain(initial, fns, recover) {
        // ...
      }
      // ===== END YOUR CODE =====

      // ===== harness: do not edit below this line =====
      const input = JSON.parse(require('fs').readFileSync(0, 'utf8'));
      (async () => {
        const called = [];
        const make = (s) => async (v) => {
          called.push(s.n);
          if (s.n === 'fail') throw new Error(s.msg);
          return s.n === 'mul' ? v * s.k : v + s.k;
        };
        const recovers = { zero: () => 0, async: async (e) => 'rec:' + e.message, rethrow: (e) => { throw new Error('re:' + e.message); } };
        try {
          const ok = await chain(input.initial, input.steps.map(make), recovers[input.recover]);
          console.log(JSON.stringify({ called, ok }));
        } catch (e) {
          console.log(JSON.stringify({ called, error: e.message }));
        }
      })();
  test_cases:
  - stdin: '{"initial":1,"steps":[{"n":"add","k":2},{"n":"mul","k":10}],"recover":null}'
    expected: '{"called":["add","mul"],"ok":30}'
    hidden: false
    weight: 1
  - stdin: '{"initial":1,"steps":[{"n":"add","k":2},{"n":"fail","msg":"bad"},{"n":"mul","k":10}],"recover":null}'
    expected: '{"called":["add","fail"],"error":"bad"}'
    hidden: true
    weight: 1
  - stdin: '{"initial":1,"steps":[{"n":"fail","msg":"bad"},{"n":"add","k":1}],"recover":"zero"}'
    expected: '{"called":["fail"],"ok":0}'
    hidden: true
    weight: 1
  - stdin: '{"initial":5,"steps":[{"n":"add","k":1},{"n":"fail","msg":"x"}],"recover":"async"}'
    expected: '{"called":["add","fail"],"ok":"rec:x"}'
    hidden: true
    weight: 1
  - stdin: '{"initial":5,"steps":[{"n":"fail","msg":"x"}],"recover":"rethrow"}'
    expected: '{"called":["fail"],"error":"re:x"}'
    hidden: true
    weight: 1
  - stdin: '{"initial":7,"steps":[],"recover":"zero"}'
    expected: '{"called":[],"ok":7}'
    hidden: true
    weight: 1
  explanation: '`await` in a loop gives strictly sequential execution, and a single try/catch around it skips everything after the first failure. `return recover(err)` inside an async function adopts its promise.'
- id_key: d24-all
  type: coding
  difficulty: intermediate
  points: 4
  prompt: '**Day 24 — Promise.all from scratch.** Implement `myAll(items)` without `Promise.all`, `allSettled`, `any` or `race`. It returns a promise for an array of the results in input order; plain (non-promise) values count as already resolved; it rejects with the first rejection; an empty input resolves to `[]`. The harness creates promises that settle at given fake-clock times and prints `{"status":..,"value"|"error":..,"at":settle time}` after advancing the clock (`pending` if it never settled).'
  languages:
  - javascript
  starter_code:
    javascript: |
      // Fake clock (read-only): time only moves when the harness calls advance().
      function makeClock() {
        let now = 0;
        let seq = 0;
        const timers = [];
        const flush = async () => { for (let i = 0; i < 50; i++) await Promise.resolve(); };
        const next = (end) => timers
          .filter((t) => !t.off && !t.done && t.at <= end)
          .sort((a, b) => a.at - b.at || a.seq - b.seq)[0];
        return {
          now: () => now,
          setTimeout(fn, ms) { const t = { at: now + ms, seq: seq++, fn, off: false, done: false }; timers.push(t); return t; },
          clearTimeout(t) { if (t) t.off = true; },
          pending: () => timers.filter((t) => !t.off && !t.done).length,
          advanceTo(end) {
            for (let t = next(end); t; t = next(end)) { now = t.at; t.done = true; t.fn(); }
            now = end;
          },
          async advance(ms) {
            const end = now + ms;
            await flush();
            for (let t = next(end); t; t = next(end)) { now = t.at; t.done = true; t.fn(); await flush(); }
            now = end;
            await flush();
          },
        };
      }
      const clock = makeClock();
      // ===== YOUR CODE (edit only this block) =====
      function myAll(items) {
        // return a promise
      }
      // ===== END YOUR CODE =====

      // ===== harness: do not edit below this line =====
      const input = JSON.parse(require('fs').readFileSync(0, 'utf8'));
      const REPL = (k, v) => (v instanceof Error ? v.message : v);
      (async () => {
        const items = input.items.map((it) => {
          if (it.kind === 'value') return it.v;
          return new Promise((res, rej) => clock.setTimeout(() => (it.kind === 'ok' ? res(it.v) : rej(new Error(it.v))), it.at));
        });
        const rec = { status: 'pending' };
        myAll(items).then(
          (v) => Object.assign(rec, { status: 'fulfilled', value: v, at: clock.now() }),
          (e) => Object.assign(rec, { status: 'rejected', error: e, at: clock.now() })
        );
        await clock.advance(input.advance);
        console.log(JSON.stringify(rec, REPL));
      })();
  test_cases:
  - stdin: '{"items":[{"kind":"ok","v":"a","at":30},{"kind":"ok","v":"b","at":10},{"kind":"value","v":5}],"advance":100}'
    expected: '{"status":"fulfilled","value":["a","b",5],"at":30}'
    hidden: false
    weight: 1
  - stdin: '{"items":[{"kind":"ok","v":"a","at":10},{"kind":"fail","v":"x","at":20},{"kind":"ok","v":"c","at":30}],"advance":100}'
    expected: '{"status":"rejected","error":"x","at":20}'
    hidden: true
    weight: 1
  - stdin: '{"items":[],"advance":100}'
    expected: '{"status":"fulfilled","value":[],"at":0}'
    hidden: true
    weight: 1
  - stdin: '{"items":[{"kind":"ok","v":1,"at":50}],"advance":10}'
    expected: '{"status":"pending"}'
    hidden: true
    weight: 1
  - stdin: '{"items":[{"kind":"fail","v":"e1","at":40},{"kind":"fail","v":"e2","at":15}],"advance":100}'
    expected: '{"status":"rejected","error":"e2","at":15}'
    hidden: true
    weight: 1
  explanation: Count remaining items, store each result at its own index (not push order), and pass `reject` straight through; later settlements are ignored automatically. Wrap values with `Promise.resolve`.
- id_key: d24-allsettled
  type: coding
  difficulty: intermediate
  points: 4
  prompt: '**Day 24 — Promise.allSettled from scratch.** Implement `myAllSettled(items)` without the built-in combinators. It never rejects: it resolves, after every item has settled, with an array in input order of `{status:''fulfilled'', value}` or `{status:''rejected'', reason}`; plain values count as fulfilled; an empty input resolves to `[]`. The harness prints the same JSON record as in the `myAll` question, with rejection reasons shown by their message.'
  languages:
  - javascript
  starter_code:
    javascript: |
      // Fake clock (read-only): time only moves when the harness calls advance().
      function makeClock() {
        let now = 0;
        let seq = 0;
        const timers = [];
        const flush = async () => { for (let i = 0; i < 50; i++) await Promise.resolve(); };
        const next = (end) => timers
          .filter((t) => !t.off && !t.done && t.at <= end)
          .sort((a, b) => a.at - b.at || a.seq - b.seq)[0];
        return {
          now: () => now,
          setTimeout(fn, ms) { const t = { at: now + ms, seq: seq++, fn, off: false, done: false }; timers.push(t); return t; },
          clearTimeout(t) { if (t) t.off = true; },
          pending: () => timers.filter((t) => !t.off && !t.done).length,
          advanceTo(end) {
            for (let t = next(end); t; t = next(end)) { now = t.at; t.done = true; t.fn(); }
            now = end;
          },
          async advance(ms) {
            const end = now + ms;
            await flush();
            for (let t = next(end); t; t = next(end)) { now = t.at; t.done = true; t.fn(); await flush(); }
            now = end;
            await flush();
          },
        };
      }
      const clock = makeClock();
      // ===== YOUR CODE (edit only this block) =====
      function myAllSettled(items) {
        // return a promise
      }
      // ===== END YOUR CODE =====

      // ===== harness: do not edit below this line =====
      const input = JSON.parse(require('fs').readFileSync(0, 'utf8'));
      const REPL = (k, v) => (v instanceof Error ? v.message : v);
      (async () => {
        const items = input.items.map((it) => {
          if (it.kind === 'value') return it.v;
          return new Promise((res, rej) => clock.setTimeout(() => (it.kind === 'ok' ? res(it.v) : rej(new Error(it.v))), it.at));
        });
        const rec = { status: 'pending' };
        myAllSettled(items).then(
          (v) => Object.assign(rec, { status: 'fulfilled', value: v, at: clock.now() }),
          (e) => Object.assign(rec, { status: 'rejected', error: e, at: clock.now() })
        );
        await clock.advance(input.advance);
        console.log(JSON.stringify(rec, REPL));
      })();
  test_cases:
  - stdin: '{"items":[{"kind":"ok","v":"a","at":30},{"kind":"fail","v":"x","at":10},{"kind":"value","v":5}],"advance":100}'
    expected: '{"status":"fulfilled","value":[{"status":"fulfilled","value":"a"},{"status":"rejected","reason":"x"},{"status":"fulfilled","value":5}],"at":30}'
    hidden: false
    weight: 1
  - stdin: '{"items":[],"advance":100}'
    expected: '{"status":"fulfilled","value":[],"at":0}'
    hidden: true
    weight: 1
  - stdin: '{"items":[{"kind":"fail","v":"e1","at":5},{"kind":"fail","v":"e2","at":25}],"advance":100}'
    expected: '{"status":"fulfilled","value":[{"status":"rejected","reason":"e1"},{"status":"rejected","reason":"e2"}],"at":25}'
    hidden: true
    weight: 1
  - stdin: '{"items":[{"kind":"ok","v":1,"at":500}],"advance":100}'
    expected: '{"status":"pending"}'
    hidden: true
    weight: 1
  explanation: Both handlers funnel into one `done` helper that fills the slot and decrements the counter, so the promise resolves exactly when the last item settles.
- id_key: d24-race
  type: coding
  difficulty: intermediate
  points: 3
  prompt: '**Day 24 — Promise.race from scratch.** Implement `myRace(items)` without the built-in combinators: the returned promise settles like the first item to settle (fulfilled or rejected); plain values count as already settled; an empty input stays pending forever. The harness prints the same JSON record as in the `myAll` question.'
  languages:
  - javascript
  starter_code:
    javascript: |
      // Fake clock (read-only): time only moves when the harness calls advance().
      function makeClock() {
        let now = 0;
        let seq = 0;
        const timers = [];
        const flush = async () => { for (let i = 0; i < 50; i++) await Promise.resolve(); };
        const next = (end) => timers
          .filter((t) => !t.off && !t.done && t.at <= end)
          .sort((a, b) => a.at - b.at || a.seq - b.seq)[0];
        return {
          now: () => now,
          setTimeout(fn, ms) { const t = { at: now + ms, seq: seq++, fn, off: false, done: false }; timers.push(t); return t; },
          clearTimeout(t) { if (t) t.off = true; },
          pending: () => timers.filter((t) => !t.off && !t.done).length,
          advanceTo(end) {
            for (let t = next(end); t; t = next(end)) { now = t.at; t.done = true; t.fn(); }
            now = end;
          },
          async advance(ms) {
            const end = now + ms;
            await flush();
            for (let t = next(end); t; t = next(end)) { now = t.at; t.done = true; t.fn(); await flush(); }
            now = end;
            await flush();
          },
        };
      }
      const clock = makeClock();
      // ===== YOUR CODE (edit only this block) =====
      function myRace(items) {
        // return a promise
      }
      // ===== END YOUR CODE =====

      // ===== harness: do not edit below this line =====
      const input = JSON.parse(require('fs').readFileSync(0, 'utf8'));
      const REPL = (k, v) => (v instanceof Error ? v.message : v);
      (async () => {
        const items = input.items.map((it) => {
          if (it.kind === 'value') return it.v;
          return new Promise((res, rej) => clock.setTimeout(() => (it.kind === 'ok' ? res(it.v) : rej(new Error(it.v))), it.at));
        });
        const rec = { status: 'pending' };
        myRace(items).then(
          (v) => Object.assign(rec, { status: 'fulfilled', value: v, at: clock.now() }),
          (e) => Object.assign(rec, { status: 'rejected', error: e, at: clock.now() })
        );
        await clock.advance(input.advance);
        console.log(JSON.stringify(rec, REPL));
      })();
  test_cases:
  - stdin: '{"items":[{"kind":"ok","v":"slow","at":30},{"kind":"fail","v":"fast","at":10}],"advance":100}'
    expected: '{"status":"rejected","error":"fast","at":10}'
    hidden: false
    weight: 1
  - stdin: '{"items":[{"kind":"ok","v":"later","at":5},{"kind":"value","v":7}],"advance":100}'
    expected: '{"status":"fulfilled","value":7,"at":0}'
    hidden: true
    weight: 1
  - stdin: '{"items":[],"advance":100}'
    expected: '{"status":"pending"}'
    hidden: true
    weight: 1
  - stdin: '{"items":[{"kind":"ok","v":"a","at":20},{"kind":"ok","v":"b","at":10}],"advance":100}'
    expected: '{"status":"fulfilled","value":"b","at":10}'
    hidden: true
    weight: 1
  explanation: A promise can only settle once, so wiring every item to the same `resolve`/`reject` is enough; the first to fire wins and the rest are no-ops.
- id_key: d25-retry
  type: coding
  difficulty: advanced
  points: 4
  prompt: '**Day 25 — retry with backoff.** Implement `async retry(fn, {retries, baseDelay}, sleep)`. Call `fn(attemptIndex)` (starting at 0, may be async); on success return its value. On failure wait `sleep(baseDelay * 2 ** retryIndex)` (0-based retry index, so delays are base, 2*base, 4*base...) and try again, for at most `retries` retries (so `retries + 1` attempts). After the final failure rethrow that last error without sleeping again. The harness prints `{"result"|"error":..,"attempts":N,"delays":[...]}`.'
  languages:
  - javascript
  starter_code:
    javascript: |
      // Fake clock (read-only): time only moves when the harness calls advance().
      function makeClock() {
        let now = 0;
        let seq = 0;
        const timers = [];
        const flush = async () => { for (let i = 0; i < 50; i++) await Promise.resolve(); };
        const next = (end) => timers
          .filter((t) => !t.off && !t.done && t.at <= end)
          .sort((a, b) => a.at - b.at || a.seq - b.seq)[0];
        return {
          now: () => now,
          setTimeout(fn, ms) { const t = { at: now + ms, seq: seq++, fn, off: false, done: false }; timers.push(t); return t; },
          clearTimeout(t) { if (t) t.off = true; },
          pending: () => timers.filter((t) => !t.off && !t.done).length,
          advanceTo(end) {
            for (let t = next(end); t; t = next(end)) { now = t.at; t.done = true; t.fn(); }
            now = end;
          },
          async advance(ms) {
            const end = now + ms;
            await flush();
            for (let t = next(end); t; t = next(end)) { now = t.at; t.done = true; t.fn(); await flush(); }
            now = end;
            await flush();
          },
        };
      }
      const clock = makeClock();
      // ===== YOUR CODE (edit only this block) =====
      async function retry(fn, { retries, baseDelay }, sleep) {
        // ...
      }
      // ===== END YOUR CODE =====

      // ===== harness: do not edit below this line =====
      const input = JSON.parse(require('fs').readFileSync(0, 'utf8'));
      (async () => {
        let attempts = 0;
        const delays = [];
        const fn = async () => {
          attempts++;
          if (input.fails < 0 || attempts <= input.fails) throw new Error('fail' + attempts);
          return 'ok' + attempts;
        };
        const sleep = (ms) => { delays.push(ms); return new Promise((r) => clock.setTimeout(r, ms)); };
        const p = retry(fn, { retries: input.retries, baseDelay: input.base }, sleep)
          .then((result) => ({ result }), (e) => ({ error: e.message }));
        await clock.advance(1e6);
        console.log(JSON.stringify({ ...(await p), attempts, delays }));
      })();
  test_cases:
  - stdin: '{"fails":2,"retries":3,"base":100}'
    expected: '{"result":"ok3","attempts":3,"delays":[100,200]}'
    hidden: false
    weight: 1
  - stdin: '{"fails":-1,"retries":2,"base":50}'
    expected: '{"error":"fail3","attempts":3,"delays":[50,100]}'
    hidden: true
    weight: 1
  - stdin: '{"fails":0,"retries":5,"base":10}'
    expected: '{"result":"ok1","attempts":1,"delays":[]}'
    hidden: true
    weight: 1
  - stdin: '{"fails":1,"retries":0,"base":10}'
    expected: '{"error":"fail1","attempts":1,"delays":[]}'
    hidden: true
    weight: 1
  - stdin: '{"fails":4,"retries":4,"base":1}'
    expected: '{"result":"ok5","attempts":5,"delays":[1,2,4,8]}'
    hidden: true
    weight: 1
  explanation: The loop index doubles as the attempt number and the exponent. Check `i >= retries` before sleeping so no pointless delay follows the last failure.
- id_key: d25-concurrency
  type: coding
  difficulty: expert
  points: 6
  prompt: '**Day 25 — Concurrency limit.** Implement `runLimited(tasks, limit)`: `tasks` is an array of functions returning promises. Keep at most `limit` running at once, starting the next one as soon as a slot frees, and resolve with the results in input order. If any task rejects, reject with that error and start no further tasks (already running ones just finish). An empty list resolves to `[]`. The harness logs `start <id>@<time>` and `end <id>@<time>` using the fake clock and prints `{"log":[...],"results"|"error":..}`.'
  languages:
  - javascript
  starter_code:
    javascript: |
      // Fake clock (read-only): time only moves when the harness calls advance().
      function makeClock() {
        let now = 0;
        let seq = 0;
        const timers = [];
        const flush = async () => { for (let i = 0; i < 50; i++) await Promise.resolve(); };
        const next = (end) => timers
          .filter((t) => !t.off && !t.done && t.at <= end)
          .sort((a, b) => a.at - b.at || a.seq - b.seq)[0];
        return {
          now: () => now,
          setTimeout(fn, ms) { const t = { at: now + ms, seq: seq++, fn, off: false, done: false }; timers.push(t); return t; },
          clearTimeout(t) { if (t) t.off = true; },
          pending: () => timers.filter((t) => !t.off && !t.done).length,
          advanceTo(end) {
            for (let t = next(end); t; t = next(end)) { now = t.at; t.done = true; t.fn(); }
            now = end;
          },
          async advance(ms) {
            const end = now + ms;
            await flush();
            for (let t = next(end); t; t = next(end)) { now = t.at; t.done = true; t.fn(); await flush(); }
            now = end;
            await flush();
          },
        };
      }
      const clock = makeClock();
      // ===== YOUR CODE (edit only this block) =====
      function runLimited(tasks, limit) {
        // return a promise of the results
      }
      // ===== END YOUR CODE =====

      // ===== harness: do not edit below this line =====
      const input = JSON.parse(require('fs').readFileSync(0, 'utf8'));
      (async () => {
        const log = [];
        const tasks = input.tasks.map((t) => () => {
          log.push('start ' + t.id + '@' + clock.now());
          return new Promise((res, rej) => clock.setTimeout(() => {
            log.push('end ' + t.id + '@' + clock.now());
            if (t.fail) rej(new Error(t.id)); else res(t.id.toUpperCase());
          }, t.ms));
        });
        const p = runLimited(tasks, input.limit).then((results) => ({ results }), (e) => ({ error: e.message }));
        await clock.advance(1000);
        console.log(JSON.stringify({ log, ...(await p) }));
      })();
  test_cases:
  - stdin: '{"limit":2,"tasks":[{"id":"a","ms":30},{"id":"b","ms":10},{"id":"c","ms":10},{"id":"d","ms":20}]}'
    expected: '{"log":["start a@0","start b@0","end b@10","start c@10","end c@20","start d@20","end a@30","end d@40"],"results":["A","B","C","D"]}'
    hidden: false
    weight: 1
  - stdin: '{"limit":1,"tasks":[{"id":"a","ms":5},{"id":"b","ms":5},{"id":"c","ms":5}]}'
    expected: '{"log":["start a@0","end a@5","start b@5","end b@10","start c@10","end c@15"],"results":["A","B","C"]}'
    hidden: true
    weight: 1
  - stdin: '{"limit":10,"tasks":[{"id":"a","ms":20},{"id":"b","ms":10}]}'
    expected: '{"log":["start a@0","start b@0","end b@10","end a@20"],"results":["A","B"]}'
    hidden: true
    weight: 1
  - stdin: '{"limit":2,"tasks":[]}'
    expected: '{"log":[],"results":[]}'
    hidden: true
    weight: 1
  - stdin: '{"limit":2,"tasks":[{"id":"a","ms":20},{"id":"b","ms":10,"fail":true},{"id":"c","ms":10},{"id":"d","ms":10}]}'
    expected: '{"log":["start a@0","start b@0","end b@10","end a@20"],"error":"b"}'
    hidden: true
    weight: 1
  explanation: Start `limit` workers; each completion launches the next index. Results are written by index so order is preserved, and a `failed` flag stops new launches after a rejection.
- id_key: d25-fetch-timeout
  type: coding
  difficulty: advanced
  points: 5
  prompt: '**Day 25 — fetchWithTimeout.** Implement `fetchWithTimeout(fetchFn, ms, clock)`. Create an `AbortController`, call `fetchFn(controller.signal)` and race it against `clock.setTimeout(..., ms)`. If the timer fires first, reject with `new Error(''timeout'')` and abort the controller. Whatever happens, the timer must be cleared once the fetch settles. The harness''s fake fetch cancels its own work when aborted; it prints `{"result"|"error":..,"aborted":bool,"pending":timers still scheduled}`; `pending` must be 0.'
  languages:
  - javascript
  starter_code:
    javascript: |
      // Fake clock (read-only): time only moves when the harness calls advance().
      function makeClock() {
        let now = 0;
        let seq = 0;
        const timers = [];
        const flush = async () => { for (let i = 0; i < 50; i++) await Promise.resolve(); };
        const next = (end) => timers
          .filter((t) => !t.off && !t.done && t.at <= end)
          .sort((a, b) => a.at - b.at || a.seq - b.seq)[0];
        return {
          now: () => now,
          setTimeout(fn, ms) { const t = { at: now + ms, seq: seq++, fn, off: false, done: false }; timers.push(t); return t; },
          clearTimeout(t) { if (t) t.off = true; },
          pending: () => timers.filter((t) => !t.off && !t.done).length,
          advanceTo(end) {
            for (let t = next(end); t; t = next(end)) { now = t.at; t.done = true; t.fn(); }
            now = end;
          },
          async advance(ms) {
            const end = now + ms;
            await flush();
            for (let t = next(end); t; t = next(end)) { now = t.at; t.done = true; t.fn(); await flush(); }
            now = end;
            await flush();
          },
        };
      }
      const clock = makeClock();
      // ===== YOUR CODE (edit only this block) =====
      function fetchWithTimeout(fetchFn, ms, clock) {
        // return a promise
      }
      // ===== END YOUR CODE =====

      // ===== harness: do not edit below this line =====
      const input = JSON.parse(require('fs').readFileSync(0, 'utf8'));
      (async () => {
        let signal;
        const fetchFn = (s) => {
          signal = s;
          return new Promise((res, rej) => {
            const t = clock.setTimeout(() => (input.fail ? rej(new Error('netdown')) : res('data')), input.latency);
            s.addEventListener('abort', () => { clock.clearTimeout(t); rej(new Error('aborted')); });
          });
        };
        const p = fetchWithTimeout(fetchFn, input.ms, clock).then((result) => ({ result }), (e) => ({ error: e.message }));
        await clock.advance(1000);
        const r = await p;
        console.log(JSON.stringify({ ...r, aborted: signal.aborted, pending: clock.pending() }));
      })();
  test_cases:
  - stdin: '{"latency":50,"ms":100,"fail":false}'
    expected: '{"result":"data","aborted":false,"pending":0}'
    hidden: false
    weight: 1
  - stdin: '{"latency":200,"ms":100,"fail":false}'
    expected: '{"error":"timeout","aborted":true,"pending":0}'
    hidden: true
    weight: 1
  - stdin: '{"latency":30,"ms":100,"fail":true}'
    expected: '{"error":"netdown","aborted":false,"pending":0}'
    hidden: true
    weight: 1
  - stdin: '{"latency":400,"ms":10,"fail":true}'
    expected: '{"error":"timeout","aborted":true,"pending":0}'
    hidden: true
    weight: 1
  explanation: Reject with the timeout error before calling `abort()`, so the abort's own rejection from the fetch loses the race. `finally` clears the timer on every outcome.
- id_key: d26-debounce
  type: coding
  difficulty: intermediate
  points: 4
  prompt: '**Day 26 — debounce.** Implement `debounce(fn, wait, clock)` using the injected `clock.setTimeout` / `clock.clearTimeout`. The returned function postpones `fn` until `wait` ms have passed with no new call, then calls it once with the latest arguments (trailing edge). It also has `.cancel()` which drops the pending call. A timer due exactly at time T fires before a call made at T. The harness replays timed events and prints the JSON array of `"<time>:<arg>"` entries for each `fn` execution.'
  languages:
  - javascript
  starter_code:
    javascript: |
      // Fake clock (read-only): time only moves when the harness calls advance().
      function makeClock() {
        let now = 0;
        let seq = 0;
        const timers = [];
        const flush = async () => { for (let i = 0; i < 50; i++) await Promise.resolve(); };
        const next = (end) => timers
          .filter((t) => !t.off && !t.done && t.at <= end)
          .sort((a, b) => a.at - b.at || a.seq - b.seq)[0];
        return {
          now: () => now,
          setTimeout(fn, ms) { const t = { at: now + ms, seq: seq++, fn, off: false, done: false }; timers.push(t); return t; },
          clearTimeout(t) { if (t) t.off = true; },
          pending: () => timers.filter((t) => !t.off && !t.done).length,
          advanceTo(end) {
            for (let t = next(end); t; t = next(end)) { now = t.at; t.done = true; t.fn(); }
            now = end;
          },
          async advance(ms) {
            const end = now + ms;
            await flush();
            for (let t = next(end); t; t = next(end)) { now = t.at; t.done = true; t.fn(); await flush(); }
            now = end;
            await flush();
          },
        };
      }
      const clock = makeClock();
      // ===== YOUR CODE (edit only this block) =====
      function debounce(fn, wait, clock) {
        // return the debounced function (with .cancel)
      }
      // ===== END YOUR CODE =====

      // ===== harness: do not edit below this line =====
      const input = JSON.parse(require('fs').readFileSync(0, 'utf8'));
      const log = [];
      const d = debounce((arg) => log.push(clock.now() + ':' + arg), input.wait, clock);
      for (const e of input.events) {
        clock.advanceTo(e.t);
        if (e.op === 'cancel') d.cancel(); else d(e.arg);
      }
      clock.advanceTo(input.end);
      console.log(JSON.stringify(log));
  test_cases:
  - stdin: '{"wait":100,"end":1000,"events":[{"t":0,"arg":"a"},{"t":50,"arg":"b"},{"t":120,"arg":"c"},{"t":400,"arg":"d"}]}'
    expected: '["220:c","500:d"]'
    hidden: false
    weight: 1
  - stdin: '{"wait":100,"end":1000,"events":[{"t":0,"arg":"a"},{"t":100,"arg":"b"},{"t":150,"arg":"c"}]}'
    expected: '["100:a","250:c"]'
    hidden: true
    weight: 1
  - stdin: '{"wait":100,"end":1000,"events":[{"t":0,"arg":"a"},{"t":50,"op":"cancel"},{"t":300,"arg":"b"}]}'
    expected: '["400:b"]'
    hidden: true
    weight: 1
  - stdin: '{"wait":30,"end":5,"events":[{"t":0,"arg":"a"}]}'
    expected: '[]'
    hidden: true
    weight: 1
  explanation: Every call clears the previous timer and starts a new one, so only the last call in a burst runs. Capture `args` in the timer closure to use the latest ones.
- id_key: d26-throttle
  type: coding
  difficulty: advanced
  points: 5
  prompt: '**Day 26 — throttle.** Implement `throttle(fn, wait, clock)` with a leading and a trailing call. The first call runs immediately and opens a window of `wait` ms. Calls inside the window are not run, but the latest one''s arguments are remembered; when the window closes, that remembered call runs (trailing) and opens a new window. If nothing was remembered, the window simply ends and the next call runs immediately. A timer due exactly at time T fires before a call made at T. The harness prints the JSON array of `"<time>:<arg>"` for each `fn` run.'
  languages:
  - javascript
  starter_code:
    javascript: |
      // Fake clock (read-only): time only moves when the harness calls advance().
      function makeClock() {
        let now = 0;
        let seq = 0;
        const timers = [];
        const flush = async () => { for (let i = 0; i < 50; i++) await Promise.resolve(); };
        const next = (end) => timers
          .filter((t) => !t.off && !t.done && t.at <= end)
          .sort((a, b) => a.at - b.at || a.seq - b.seq)[0];
        return {
          now: () => now,
          setTimeout(fn, ms) { const t = { at: now + ms, seq: seq++, fn, off: false, done: false }; timers.push(t); return t; },
          clearTimeout(t) { if (t) t.off = true; },
          pending: () => timers.filter((t) => !t.off && !t.done).length,
          advanceTo(end) {
            for (let t = next(end); t; t = next(end)) { now = t.at; t.done = true; t.fn(); }
            now = end;
          },
          async advance(ms) {
            const end = now + ms;
            await flush();
            for (let t = next(end); t; t = next(end)) { now = t.at; t.done = true; t.fn(); await flush(); }
            now = end;
            await flush();
          },
        };
      }
      const clock = makeClock();
      // ===== YOUR CODE (edit only this block) =====
      function throttle(fn, wait, clock) {
        // return the throttled function
      }
      // ===== END YOUR CODE =====

      // ===== harness: do not edit below this line =====
      const input = JSON.parse(require('fs').readFileSync(0, 'utf8'));
      const log = [];
      const t = throttle((arg) => log.push(clock.now() + ':' + arg), input.wait, clock);
      for (const e of input.events) {
        clock.advanceTo(e.t);
        t(e.arg);
      }
      clock.advanceTo(input.end);
      console.log(JSON.stringify(log));
  test_cases:
  - stdin: '{"wait":100,"end":1000,"events":[{"t":0,"arg":"a"},{"t":10,"arg":"b"},{"t":50,"arg":"c"},{"t":120,"arg":"d"},{"t":130,"arg":"e"},{"t":400,"arg":"f"}]}'
    expected: '["0:a","100:c","200:e","400:f"]'
    hidden: false
    weight: 1
  - stdin: '{"wait":100,"end":1000,"events":[{"t":0,"arg":"a"},{"t":500,"arg":"b"}]}'
    expected: '["0:a","500:b"]'
    hidden: true
    weight: 1
  - stdin: '{"wait":50,"end":1000,"events":[{"t":0,"arg":"a"},{"t":50,"arg":"b"},{"t":100,"arg":"c"}]}'
    expected: '["0:a","50:b","100:c"]'
    hidden: true
    weight: 1
  - stdin: '{"wait":100,"end":50,"events":[{"t":0,"arg":"a"},{"t":10,"arg":"b"}]}'
    expected: '["0:a"]'
    hidden: true
    weight: 1
  explanation: A running timer means 'inside a window'. The trailing run starts a fresh window itself, which is why a steady stream is limited to one call per `wait`.
- id_key: d26-delegate
  type: coding
  difficulty: intermediate
  points: 3
  prompt: '**Day 26 — Event delegation target.** Delegation attaches one listener to a container and finds which child the event came from. Model the DOM as `nodes`: `[{id, parent, action?}]` (`parent` is an id or `null`). Implement `findActionTarget(nodes, targetId, rootId)` returning the id of the closest ancestor-or-self of `targetId` that has an `action`, looking only strictly inside `rootId` (the root itself never matches and nothing outside the root matches), or `null` when there is none. The harness takes `queries: [[targetId, rootId], ...]` and prints a JSON array of results.'
  languages:
  - javascript
  starter_code:
    javascript: |
      // ===== YOUR CODE (edit only this block) =====
      function findActionTarget(nodes, targetId, rootId) {
        // return an id or null
      }
      // ===== END YOUR CODE =====

      // ===== harness: do not edit below this line =====
      const input = JSON.parse(require('fs').readFileSync(0, 'utf8'));
      console.log(JSON.stringify(input.queries.map(([t, r]) => findActionTarget(input.nodes, t, r))));
  test_cases:
  - stdin: '{"nodes":[{"id":"ul","parent":"page","action":"list"},{"id":"page","parent":null},{"id":"li1","parent":"ul","action":"open"},{"id":"icon","parent":"li1"},{"id":"li2","parent":"ul"},{"id":"del","parent":"li2","action":"delete"},{"id":"outside","parent":"page","action":"x"}],"queries":[["icon","ul"],["del","ul"],["li2","ul"],["ul","ul"],["outside","ul"]]}'
    expected: '["li1","del",null,null,"outside"]'
    hidden: false
    weight: 1
  - stdin: '{"nodes":[{"id":"r","parent":null,"action":"root"},{"id":"a","parent":"r"},{"id":"b","parent":"a"}],"queries":[["b","r"],["a","r"]]}'
    expected: '[null,null]'
    hidden: true
    weight: 1
  - stdin: '{"nodes":[{"id":"r","parent":null},{"id":"a","parent":"r","action":"go"},{"id":"b","parent":"a","action":"inner"}],"queries":[["b","r"],["a","r"],["b","a"]]}'
    expected: '["b","a","b"]'
    hidden: true
    weight: 1
  explanation: Walk up from the click target and stop at the first element with an action; reaching the container means the click was not on an actionable child. The closest match wins, not the outermost.
- id_key: d27-generics
  type: mcq
  difficulty: beginner
  points: 1
  prompt: |-
    **Day 27.** What is the type of `v`?

    ```ts
    function first<T>(xs: T[]): T | undefined { return xs[0]; }
    const v = first([1, 2, 3]);
    ```
  multiple: false
  options:
  - text: number
    correct: false
  - text: number | undefined
    correct: true
  - text: number[]
    correct: false
  - text: T
    correct: false
  explanation: '`T` is inferred as `number` from the argument, so the declared return type `T | undefined` becomes `number | undefined`.'
- id_key: d27-union-narrow
  type: mcq
  difficulty: intermediate
  points: 2
  prompt: |-
    **Day 27.** Why does `s.w` compile on the last line?

    ```ts
    type Shape = { kind: 'circle'; r: number } | { kind: 'rect'; w: number; h: number };
    function area(s: Shape) {
      if (s.kind === 'circle') return Math.PI * s.r ** 2;
      return s.w * s.h;
    }
    ```
  multiple: false
  options:
  - text: Every member of the union declares `w` as optional
    correct: false
  - text: '`kind` is a literal-type discriminant: after the circle branch returns, `s` is narrowed to the rect member'
    correct: true
  - text: Strict mode is off so property access is unchecked
    correct: false
  - text: '`s` is implicitly `any` inside the function'
    correct: false
  explanation: Checking a discriminant property against a literal narrows the union. Because the circle branch returns, the remaining type is the `rect` member, which has `w` and `h`.
- id_key: d27-utility-types
  type: mcq
  difficulty: intermediate
  points: 2
  prompt: |-
    **Day 27.** Given the types below, which assignment compiles?

    ```ts
    interface User { id: number; name: string; email: string }
    type Patch = Partial<Pick<User, 'name' | 'email'>>;
    ```
  multiple: false
  options:
  - text: 'const p: Patch = { name: ''x'' };'
    correct: true
  - text: 'const p: Patch = { id: 1 };'
    correct: false
  - text: 'const p: Patch = { name: 5 };'
    correct: false
  - text: 'const p: Patch = { email: undefined, id: 2 };'
    correct: false
  explanation: '`Pick` keeps only `name` and `email`; `Partial` makes both optional. `{ name: ''x'' }` is valid. `id` is an excess property, and `name` must be a string.'
- id_key: d27-record-exhaustive
  type: mcq
  difficulty: intermediate
  points: 2
  prompt: |-
    **Day 27.** What does the compiler report?

    ```ts
    type Status = 'todo' | 'doing' | 'done';
    const counts: Record<Status, number> = { todo: 1, doing: 2 };
    ```
  multiple: false
  options:
  - text: Nothing; `done` is simply `undefined`
    correct: false
  - text: 'Error: property ''done'' is missing'
    correct: true
  - text: 'Error: values must be strings'
    correct: false
  - text: A runtime error only
    correct: false
  explanation: '`Record<Status, number>` requires every member of the union as a key, so the compiler reports the missing `done` property. This is how you make a lookup table exhaustive.'
- id_key: d27-unknown
  type: mcq
  difficulty: advanced
  points: 3
  prompt: |-
    **Day 27.** `x.length` fails with 'x is of type unknown'. Which change fixes it and keeps the function type-safe?

    ```ts
    function len(x: unknown) { return x.length; }
    ```
  multiple: false
  options:
  - text: Change the parameter type to `any`
    correct: false
  - text: '`if (typeof x === ''string'') return x.length; return 0;`'
    correct: true
  - text: Write `x!.length`
    correct: false
  - text: Write `(x as string).length`
    correct: false
  explanation: '`unknown` forces you to narrow before use. A `typeof` guard proves the type to the compiler. `any` and `as string` just switch checking off or lie, and `!` only removes null and undefined.'
- id_key: d27-json-parse
  type: mcq
  difficulty: advanced
  points: 3
  prompt: '**Day 27.** What is the safest way to type data from `JSON.parse(text)` that came from an API?'
  multiple: false
  options:
  - text: '`const u = JSON.parse(text) as User;`'
    correct: false
  - text: Treat the result as `unknown` and validate it with a type guard (or schema check) before using it as `User`
    correct: true
  - text: '`const u: any = JSON.parse(text);`'
    correct: false
  - text: Add `// @ts-ignore` above the line
    correct: false
  explanation: '`JSON.parse` returns `any`, and a cast does not check the runtime shape. Narrowing from `unknown` through a validator is what actually protects you when the server sends something unexpected.'
- id_key: d28-todo-state
  type: coding
  difficulty: advanced
  points: 8
  prompt: '**Day 28 — Todo state and storage.** The logic behind the localStorage todo app, as pure functions. State is `{todos:[{id,text,done}], nextId, filter}` with `filter` one of `all|active|done`; a fresh state is `{todos:[],nextId:1,filter:''all''}`. Implement: `load(stored)` (string from localStorage or `null`: return a fresh state when it is not a string, not valid JSON, not an object, `v` is not `1`, or `todos` is not an array; otherwise keep only entries with integer `id`, string `text` and boolean `done`, set `nextId` to the stored one if it is an integer greater than every kept id, else max id + 1, and reset an invalid `filter` to `all`); `save(state)` returning `JSON.stringify({v:1,todos,nextId,filter})` in that key order; `reduce(state, cmd)` that never mutates (states are deep-frozen) and returns the same state object for no-ops; and `visible(state)` applying the filter. Commands: `{type:''add'',text}` (trimmed; blank ignored; new id is `nextId`), `{type:''toggle'',id}`, `{type:''edit'',id,text}` (trimmed; blank ignored), `{type:''remove'',id}`, `{type:''clearDone''}`, `{type:''setFilter'',filter}`; unknown ids, invalid filters and unknown commands are no-ops. The harness prints `{"visible":[...],"remaining":not-done count}`, then `save(state)`, then `roundtrip ok` when `load(save(state))` equals the state.'
  languages:
  - javascript
  starter_code:
    javascript: |
      'use strict';
      // ===== YOUR CODE (edit only this block) =====
      function load(stored) {
        // return a state
      }

      function save(state) {
        // return a string
      }

      function reduce(state, cmd) {
        // return the next state
      }

      function visible(state) {
        // return the todos matching state.filter
      }
      // ===== END YOUR CODE =====

      // ===== harness: do not edit below this line =====
      const input = JSON.parse(require('fs').readFileSync(0, 'utf8'));
      function deepFreeze(o) {
        if (o && typeof o === 'object' && !Object.isFrozen(o)) {
          Object.freeze(o);
          Object.values(o).forEach(deepFreeze);
        }
        return o;
      }
      let state = deepFreeze(load(input.stored));
      for (const cmd of input.cmds) state = deepFreeze(reduce(state, cmd));
      console.log(JSON.stringify({ visible: visible(state), remaining: state.todos.filter((t) => !t.done).length }));
      console.log(save(state));
      console.log(JSON.stringify(load(save(state))) === JSON.stringify(state) ? 'roundtrip ok' : 'roundtrip broken');
  test_cases:
  - stdin: '{"stored":null,"cmds":[{"type":"add","text":"Buy milk"},{"type":"add","text":"   "},{"type":"add","text":" Walk "},{"type":"toggle","id":1},{"type":"setFilter","filter":"active"}]}'
    expected: |-
      {"visible":[{"id":2,"text":"Walk","done":false}],"remaining":1}
      {"v":1,"todos":[{"id":1,"text":"Buy milk","done":true},{"id":2,"text":"Walk","done":false}],"nextId":3,"filter":"active"}
      roundtrip ok
    hidden: false
    weight: 1
  - stdin: '{"stored":"{\"v\":1,\"todos\":[{\"id\":3,\"text\":\"A\",\"done\":true},{\"id\":5,\"text\":\"B\",\"done\":false}],\"nextId\":6,\"filter\":\"done\"}","cmds":[{"type":"add","text":"C"},{"type":"edit","id":5,"text":" B2 "},{"type":"remove","id":99},{"type":"toggle","id":99},{"type":"zzz"},{"type":"clearDone"}]}'
    expected: |-
      {"visible":[],"remaining":2}
      {"v":1,"todos":[{"id":5,"text":"B2","done":false},{"id":6,"text":"C","done":false}],"nextId":7,"filter":"done"}
      roundtrip ok
    hidden: true
    weight: 1
  - stdin: '{"stored":"not json{","cmds":[{"type":"add","text":"x"}]}'
    expected: |-
      {"visible":[{"id":1,"text":"x","done":false}],"remaining":1}
      {"v":1,"todos":[{"id":1,"text":"x","done":false}],"nextId":2,"filter":"all"}
      roundtrip ok
    hidden: true
    weight: 1
  - stdin: '{"stored":"{\"v\":2,\"todos\":[{\"id\":1,\"text\":\"old\",\"done\":false}],\"nextId\":2,\"filter\":\"all\"}","cmds":[]}'
    expected: |-
      {"visible":[],"remaining":0}
      {"v":1,"todos":[],"nextId":1,"filter":"all"}
      roundtrip ok
    hidden: true
    weight: 1
  - stdin: '{"stored":"{\"v\":1,\"todos\":[{\"id\":7,\"text\":\"keep\",\"done\":false},{\"id\":\"a\",\"text\":\"bad\",\"done\":false},{\"id\":8,\"text\":5,\"done\":true}],\"nextId\":2,\"filter\":\"bogus\"}","cmds":[{"type":"add","text":"n"},{"type":"edit","id":7,"text":"  "},{"type":"setFilter","filter":"nope"}]}'
    expected: |-
      {"visible":[{"id":7,"text":"keep","done":false},{"id":8,"text":"n","done":false}],"remaining":2}
      {"v":1,"todos":[{"id":7,"text":"keep","done":false},{"id":8,"text":"n","done":false}],"nextId":9,"filter":"all"}
      roundtrip ok
    hidden: true
    weight: 1
  - stdin: '{"stored":null,"cmds":[{"type":"add","text":"a"},{"type":"add","text":"b"},{"type":"toggle","id":2},{"type":"setFilter","filter":"done"},{"type":"clearDone"},{"type":"setFilter","filter":"all"}]}'
    expected: |-
      {"visible":[{"id":1,"text":"a","done":false}],"remaining":1}
      {"v":1,"todos":[{"id":1,"text":"a","done":false}],"nextId":3,"filter":"all"}
      roundtrip ok
    hidden: true
    weight: 1
  explanation: 'Keep the reducer pure: every branch returns a new object or the identical `state`. That makes UI re-render checks cheap and lets the persistence layer be tested without a browser.'
---

# Days 22-28: Async JS and TypeScript

Coding questions have a clearly marked `YOUR CODE` area above a read-only harness. Time never passes for real: the harness injects a fake clock that only moves when it calls `advance`, so every async result is deterministic and instant. Output is compared exactly (trailing whitespace ignored) and printed with `JSON.stringify`, which uses no spaces.

## Async JavaScript (Days 22-26)

- Day 22 (4 snippets + 1 exercise): predict the output order of snippets mixing sync code, timers, promises, `queueMicrotask`, `async/await` and `process.nextTick` (each was run in Node to confirm its answer), then write an event-loop simulator that returns the execution order for a described script.
- Day 23 (3 exercises): `sleep` on an injected timer, `promisify` for Node-style callbacks (arguments, `this`, sync throws) and a sequential chain with an optional recover step. Each is checked against fake-clock logs or JSON results.
- Day 24 (3 exercises): `Promise.all`, `allSettled` and `race` rebuilt from scratch. Each is driven by promises that settle at set fake times; the checker prints the final status, value or error, and the settle time.
- Day 25 (3 exercises): `retry` with exponential backoff (the harness records the delays it asked for), a concurrency-limited task runner (start and end times logged) and `fetchWithTimeout` with `AbortController` (checks the abort flag and that no timers leak).
- Day 26 (3 exercises): `debounce` and `throttle` replayed against a timed event script, and an event-delegation target finder over a node tree.

## TypeScript (Day 27)

Six multiple-choice questions cover generics, discriminated unions, utility types, exhaustive `Record`, `unknown` narrowing and typing parsed JSON. The rest is build-locally work (the type checker is the test). Definition of done:

- Create a folder with `tsc --init`-style settings that include `"strict": true` and `"noUncheckedIndexedAccess": true`.
- Write the type of a real API response (for example a list of users) as an interface or type alias, plus a type guard `isUser(x: unknown): x is User` that validates every field.
- Write one generic function (for example `groupBy<T, K extends PropertyKey>`) and one discriminated-union reducer with an exhaustive `switch` whose `default` assigns the value to `never`.
- Use at least three utility types (`Partial`, `Pick`, `Omit`, `Record`, `ReturnType`) in real signatures, with no `any` and no `as` casts except at one validated boundary.
- `npx tsc --noEmit` exits with code 0 and prints no errors.

## Day 28: revision and the todo app

Redo Days 22-27 from blank files, then solve the todo state exercise (1 coding question): `load`, `save`, `reduce` and `visible` as pure functions, checked on persistence, bad stored data, trimming rules, no-op commands, immutability and a save/load round trip. Build the UI locally on top of it. Definition of done:

- Plain HTML, CSS and JavaScript (no framework); the page is usable at phone width.
- Add with the Enter key and a button, toggle by checkbox, edit in place, delete, clear completed, and All / Active / Done filters.
- State is saved to `localStorage` after each change and restored on reload; corrupt stored data loads an empty list instead of crashing.
- The list is rendered from state by one render function; clicks are handled by a single delegated listener on the list (the Day 26 pattern), not one listener per row.
- The remaining count ("3 items left") is always correct; the input is labelled and the checkboxes are keyboard-operable.
