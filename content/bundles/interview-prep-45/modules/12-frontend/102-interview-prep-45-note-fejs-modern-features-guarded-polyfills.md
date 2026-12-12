---
kind: lesson
stable_key: interview-prep-45/note-fejs-modern-features-guarded-polyfills
course: interview-prep-45
section: frontend
section_title: Frontend
section_position: 12
title: 'Notes: Modern Language Features and Interview-Grade Polyfills'
position: 102
estimated_minutes: 30
source:
  - knowledge/frontend/javascript/04-prototypes-classes.md
  - knowledge/frontend/javascript/06-patterns-polyfills.md
  - knowledge/frontend/javascript/07-interview-questions.md
  - knowledge/frontend/javascript/08-language-reference.md
  - knowledge/frontend/javascript/09-polyfills-interview-prep.md
---

"JavaScript Utility Patterns: Cloning, Caching, and Memory" and "Functions, this, and Binding" build the basic versions of the classic polyfills. This note covers what an interviewer asks next: "what about sparse arrays, circular references, Symbols, or `new`?" It also covers the language features the earlier lessons skip: object immutability levels, `Proxy`/`Reflect`, Symbols, logical assignment, custom errors, and the class features (static members, getters/setters, private fields) that show up in "design a class" questions.

## Language features in one pass

**Optional chaining has three forms, and logical assignment has three operators.**

```js
user?.address?.city;   // property: undefined instead of a TypeError
user.greet?.();        // call only if greet exists
list?.[0];             // index

a ||= b;  // assign if a is falsy
a &&= b;  // assign if a is truthy
a ??= b;  // assign if a is null/undefined: the usual "default this field"
(cache[key] ??= []).push(item); // group-by in one line
```

**`for...of` versus `for...in`.** `for...of` walks the *values* of any iterable (arrays, strings, `Map`, `Set`). `for...in` walks enumerable *keys*, including inherited ones, as strings. Never use `for...in` on an array. The indices come back as strings, and anything added to `Array.prototype` shows up too.

**Three levels of immutability, all shallow.**

| | Add props | Delete props | Change values |
|---|---|---|---|
| `Object.preventExtensions` | no | yes | yes |
| `Object.seal` | no | no | yes |
| `Object.freeze` | no | no | no |

Nested objects are still mutable unless you freeze them recursively. In sloppy mode a blocked write fails silently. In strict mode it throws a `TypeError`.

**Own-property checks.** Prefer `Object.hasOwn(obj, key)` over `obj.hasOwnProperty(key)`. It also works on `Object.create(null)` objects (which have no prototype and so no `hasOwnProperty` method), and an object can't break it by defining its own `hasOwnProperty` key.

**Symbols.** Every `Symbol("id")` is unique: `Symbol("id") === Symbol("id")` is `false`. Symbol-keyed properties are skipped by `for...in`, `Object.keys`, and `JSON.stringify`. Only `Object.getOwnPropertySymbols` or `Reflect.ownKeys` see them. This is why Symbols are good for "hidden" metadata keys, and why a deep clone that uses `Object.keys` silently drops them.

**Proxy and Reflect.** A `Proxy` intercepts operations on an object. `Reflect` provides the default behaviour of each operation as a function, so a trap can add logic and then forward:

```js
const validated = new Proxy({}, {
  set(target, prop, value, receiver) {
    if (prop === "age" && typeof value !== "number") throw new TypeError("age must be a number");
    return Reflect.set(target, prop, value, receiver); // default behaviour, returns true/false
  },
  get(target, prop, receiver) {
    return prop in target ? Reflect.get(target, prop, receiver) : `${String(prop)} not found`;
  },
});
validated.age = 30;    // ok
validated.missing;     // "missing not found"
validated.age = "x";   // TypeError
```

Vue 3's reactivity, MobX, and Immer are built on this idea: intercept reads to track dependencies and writes to trigger updates.

**Custom errors.** Subclass `Error` so callers can branch with `instanceof`:

```js
class ValidationError extends Error {
  constructor(message, field) {
    super(message);
    this.name = "ValidationError";
    this.field = field;
  }
}
try {
  throw new ValidationError("Email is invalid", "email");
} catch (err) {
  if (err instanceof ValidationError) showFieldError(err.field, err.message);
  else throw err; // never swallow errors you didn't expect
}
```

**Small built-in gotchas worth stating.**

- `arr.sort()` with no comparator sorts as *strings*: `[10, 9, 1].sort()` gives `[1, 10, 9]`. Pass `(a, b) => a - b`. It also sorts in place. Use `toSorted` for a copy.
- `new Date().getMonth()` is 0–11 and `getDay()` is 0 (Sunday) to 6. `new Date(2025, 0, 1)` is 1 January.
- `str.match(/x/g)` returns only the matched strings and loses capture groups. `[...str.matchAll(/INV-(\d+)/g)]` gives every match with its groups (`m[1]`).
- `globalThis` is the global object in every environment (`window`, `self`, Node's `global`).
- Prefer rest parameters (`...args`) to `arguments`. `arguments` is array-like rather than a real array, and arrow functions don't have it.

```knowledge-check
{ "questions": [
    { "id": "ip45-fe-note-fejs-freeze-q1", "type": "mcq",
      "prompt": "`const cfg = Object.freeze({ db: { host: 'a' } }); cfg.db.host = 'b';` What is `cfg.db.host` afterwards?",
      "options": [
        {"id":"a","text":"'a', because freeze makes the whole object tree immutable"},
        {"id":"b","text":"'b', because freeze is shallow: cfg's own properties are locked, but the nested db object is still mutable"},
        {"id":"c","text":"It always throws, even in sloppy mode"},
        {"id":"d","text":"undefined"}
      ],
      "correct": "b",
      "explanation": "Object.freeze, seal and preventExtensions only affect the object they are called on. A nested object needs its own freeze, usually through a recursive deepFreeze." }
] }
```

## Class features beyond `extends`

```js
class Account {
  static #count = 0;            // private static field
  #balance = 0;                 // truly private: inaccessible outside the class body

  constructor(owner) {
    this.owner = owner;
    Account.#count++;
  }
  get balance() { return this.#balance; }           // read like a property
  set balance(v) {
    if (v < 0) throw new RangeError("negative balance");
    this.#balance = v;
  }
  static count() { return Account.#count; }         // on the class, not instances
  static fromJSON(json) { return new Account(JSON.parse(json).owner); } // factory
}

const acc = new Account("ann");
acc.balance = 50;      // goes through the setter's validation
acc.balance;           // 50
Account.count();       // 1
acc.count;             // undefined: static members live on the constructor
```

Facts interviewers probe:

- Inside an instance method, reach a static member through `this.constructor.count()` or the class name. Inside a static method, `this` is the class itself, so instance fields aren't available.
- `_name` is private only by convention. `#name` is enforced by the language. Even reading `acc.#balance` outside the class is a `SyntaxError`.
- In a subclass constructor, `super(...)` must run before any use of `this`. Using `this` first throws a `ReferenceError`.
- A class can have only one `constructor`. A second one is a `SyntaxError`, because JavaScript has no overloading.
- Methods declared in the class body live once on the prototype. Arrow-function class fields (`handle = () => {...}`) are created per instance. That costs memory, but it keeps `this` bound when the method is passed as a callback.

## Interview-grade array polyfills

The basic versions are covered earlier. What sets an interview-grade version apart is handling the edges correctly:

```js
Array.prototype.myMap = function (cb, thisArg) {
  if (this == null) throw new TypeError("called on null or undefined");
  if (typeof cb !== "function") throw new TypeError(`${cb} is not a function`);
  const arr = Object(this);
  const result = new Array(arr.length);
  for (let i = 0; i < arr.length; i++) {
    if (i in arr) result[i] = cb.call(thisArg, arr[i], i, arr); // skip holes, keep them as holes
  }
  return result;
};

Array.prototype.myReduce = function (cb, ...init) {
  if (typeof cb !== "function") throw new TypeError(`${cb} is not a function`);
  const arr = Object(this);
  let i = 0;
  let acc;
  if (init.length) {
    acc = init[0];                                // an explicit initial value, even `undefined`
  } else {
    while (i < arr.length && !(i in arr)) i++;    // first non-hole element is the seed
    if (i >= arr.length) throw new TypeError("Reduce of empty array with no initial value");
    acc = arr[i++];
  }
  for (; i < arr.length; i++) {
    if (i in arr) acc = cb(acc, arr[i], i, arr);
  }
  return acc;
};

Array.prototype.myFlat = function (depth = 1) {
  const out = [];
  (function flatten(list, d) {
    for (let i = 0; i < list.length; i++) {
      if (!(i in list)) continue;                 // native flat drops holes
      const item = list[i];
      if (Array.isArray(item) && d > 0) flatten(item, d - 1);
      else out.push(item);
    }
  })(this, depth);
  return out;
};
```

The reasoning behind each choice:

- **`i in arr` skips holes.** `[1, , 3].map(fn)` never calls `fn` for index 1, and the result keeps the hole.
- **Check *whether* an initial value was passed, not whether it is `undefined`.** Many reference answers use `initialValue !== undefined`, which mishandles `arr.reduce(fn, undefined)`. Rest parameters (or `arguments.length`) tell the two cases apart.
- **Don't use truthiness for the seed.** `acc = acc ? ... : this[0]` breaks on a legitimate `0`, `""` or `false` seed. Hard-coding `acc = 0` only works by accident for sums.
- **Callback argument order is `(element, index, array)`**, and for reduce it is `(acc, element, index, array)`. Getting this backwards is the most common live-coding slip.
- `Infinity` is a valid depth for `flat`: `arr.flat(Infinity)` flattens completely.

```knowledge-check
{ "questions": [
    { "id": "ip45-fe-note-fejs-reduce-q1", "type": "mcq",
      "prompt": "A reduce polyfill seeds with `let acc = initialValue !== undefined ? initialValue : this[0]`. Which call does it get wrong?",
      "options": [
        {"id":"a","text":"[1,2,3].reduce((a,b) => a+b, 0)"},
        {"id":"b","text":"[1,2,3].reduce(fn, undefined): an explicit undefined seed is treated as 'no seed', so it starts from this[0] and skips one callback"},
        {"id":"c","text":"[].reduce(fn, 5)"},
        {"id":"d","text":"None, the check is equivalent to the spec"}
      ],
      "correct": "b",
      "explanation": "The spec checks whether an initial value argument was supplied, not what its value is. Use rest parameters or arguments.length to tell 'passed undefined' apart from 'passed nothing'." }
] }
```

## `bind` that survives `new`

Calling a bound function with `new` must ignore the bound `this` and build a real instance of the original function:

```js
Function.prototype.myBind = function (context, ...preset) {
  if (typeof this !== "function") throw new TypeError("Bind must be called on a function");
  const fn = this;
  function bound(...later) {
    const isNew = this instanceof bound;           // were we called with `new`?
    return fn.apply(isNew ? this : context, [...preset, ...later]);
  }
  if (fn.prototype) bound.prototype = Object.create(fn.prototype); // instances inherit fn's methods
  return bound;
};

function Point(x, y) { this.x = x; this.y = y; }
const AtOrigin = Point.myBind(null, 0);
const p = new AtOrigin(5);   // { x: 0, y: 5 }
p instanceof Point;          // true, thanks to the prototype link
```

Preset arguments go *first*, then call-time arguments. Reversing that is a classic bug. Use a regular `function` for `bound`, not an arrow, because an arrow has no `this` and can't be used with `new`. What this version still doesn't copy: native `bind` sets `.name` to `"bound Point"` and `.length` to the remaining parameter count. Mention it if asked whether the polyfill is complete.

## Deep clone that handles cycles, built-ins, and Symbols

The deep clone earlier in the course works for plain data. The interview follow-ups are "what about a circular reference?", "what about a `Map`?", and "what about Symbol keys?":

```js
function deepClone(value, seen = new WeakMap()) {
  if (value === null || typeof value !== "object") return value; // primitives and functions
  if (seen.has(value)) return seen.get(value);                   // cycle: reuse the clone

  if (value instanceof Date) return new Date(value.getTime());
  if (value instanceof RegExp) return new RegExp(value.source, value.flags);

  if (value instanceof Map) {
    const copy = new Map();
    seen.set(value, copy);
    value.forEach((v, k) => copy.set(deepClone(k, seen), deepClone(v, seen)));
    return copy;
  }
  if (value instanceof Set) {
    const copy = new Set();
    seen.set(value, copy);
    value.forEach((v) => copy.add(deepClone(v, seen)));
    return copy;
  }

  const copy = Array.isArray(value) ? [] : Object.create(Object.getPrototypeOf(value));
  seen.set(value, copy);                         // register BEFORE recursing, or cycles loop forever
  for (const key of Reflect.ownKeys(value)) {    // string AND Symbol keys
    copy[key] = deepClone(value[key], seen);
  }
  return copy;
}

const a = { name: "a" };
a.self = a;
const b = deepClone(a);
b.self === b; // true: the cycle is preserved, not infinitely recursed
```

- The `WeakMap` maps each original to its clone. Seeing an original again means "return the clone already made". That handles both cycles and shared references. It's a `WeakMap` so the bookkeeping never keeps objects alive.
- Register the copy in `seen` *before* recursing into children. Register after, and a child pointing back at its parent recurses forever.
- `Reflect.ownKeys` includes Symbol keys and non-enumerable keys. `Object.keys` skips both.
- `Object.create(Object.getPrototypeOf(value))` keeps class instances as instances. `structuredClone` doesn't do this.
- Functions are returned as is. There's no meaningful way to clone a closure.

```knowledge-check
{ "questions": [
    { "id": "ip45-fe-note-fejs-deepclone-q1", "type": "mcq",
      "prompt": "Why must `seen.set(value, copy)` happen before the loop that recursively clones the children?",
      "options": [
        {"id":"a","text":"It's only a style preference"},
        {"id":"b","text":"If a child refers back to the parent, the recursive call must find the parent's copy already registered; otherwise it starts cloning the parent again and recurses forever"},
        {"id":"c","text":"WeakMap.set is slow, so it should run early"},
        {"id":"d","text":"So Symbol keys are copied first"}
      ],
      "correct": "b",
      "explanation": "Cycle detection only works if the in-progress copy is visible to the recursion. Registering first lets a back-reference resolve to the copy that is still being filled in." }
] }
```

## `Promise.all`, hardened

```js
Promise.myAll = function (iterable) {
  return new Promise((resolve, reject) => {
    const items = Array.from(iterable);          // accept any iterable, not just arrays
    if (items.length === 0) return resolve([]);
    const results = new Array(items.length);
    let remaining = items.length;
    items.forEach((item, i) => {
      Promise.resolve(item).then((value) => {    // plain values count as resolved
        results[i] = value;                      // by index, not push: keeps input order
        if (--remaining === 0) resolve(results);
      }, reject);                                // first rejection wins; later calls are no-ops
    });
  });
};
```

Use `then(onFulfilled, reject)` rather than `.then(...).catch(reject)`. With `.catch`, a bug inside your own fulfil handler would also be reported as if an input promise had rejected.

## EventEmitter: `once`, unsubscribe, and emitting safely

The emitter earlier in the course has `on`, `off`, and `emit`. Two follow-ups are common: add `once`, and make `on` return an unsubscribe function. Adding `once` exposes a real bug:

```js
class Emitter {
  #events = new Map();
  on(event, fn) {
    if (!this.#events.has(event)) this.#events.set(event, []);
    this.#events.get(event).push(fn);
    return () => this.off(event, fn);              // unsubscribe handle
  }
  off(event, fn) {
    const list = this.#events.get(event);
    if (list) this.#events.set(event, list.filter((l) => l !== fn));
  }
  once(event, fn) {
    const wrapper = (...args) => { this.off(event, wrapper); fn(...args); };
    return this.on(event, wrapper);
  }
  emit(event, ...args) {
    const list = this.#events.get(event);
    if (!list) return false;
    [...list].forEach((fn) => fn(...args));        // iterate over a snapshot
    return true;
  }
}
```

The snapshot in `emit` matters. If `off` mutated the array in place (with `splice`), a `once` listener removing itself during the loop would shift the array, and the next listener would be skipped. Iterating over a copy, or having `off` build a new array, makes removals during an emit safe.

## Two `reduce` one-liners worth having ready

```js
// Group by a key
const byTeam = people.reduce((acc, p) => {
  (acc[p.team] ??= []).push(p);
  return acc;
}, {});
// Native in modern runtimes: Object.groupBy(people, (p) => p.team)

// Deduplicate by id (last occurrence wins)
const unique = [...new Map(items.map((i) => [i.id, i])).values()];
```

> **Remember:** an interview-grade polyfill is the basic version plus edge cases: holes (`i in arr`), was an argument passed at all, cycles (`WeakMap`), Symbol keys (`Reflect.ownKeys`), `new` on a bound function, and mutation during iteration.
