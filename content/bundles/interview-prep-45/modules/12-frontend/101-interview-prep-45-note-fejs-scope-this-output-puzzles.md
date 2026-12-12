---
kind: lesson
stable_key: interview-prep-45/note-fejs-scope-this-output-puzzles
course: interview-prep-45
section: frontend
section_title: Frontend
section_position: 12
title: 'Notes: Scope, Closure, this, and Coercion Output Puzzles'
position: 101
estimated_minutes: 30
source:
  - knowledge/frontend/javascript/02-scope-closures-this.md
  - knowledge/frontend/javascript/05-dom-events.md
  - knowledge/frontend/javascript/07-interview-questions.md
  - knowledge/frontend/javascript/08-language-reference.md
---

"Variables, Scope, Hoisting, and Truthiness" and "Functions, this, and Binding" teach the rules. This note is the puzzle bank that tests them: "what does this print?" snippets on shadowing, closures, object references, `this`, and type coercion that interviewers ask as rapid-fire output questions. It also fixes a real bug in the common `call`/`apply` polyfill, and adds the event-handler `this` and non-bubbling-event facts that "The DOM: Nodes, Events, and Traversal" leaves out.

## Shadowing and hoisting traps

**Legal and illegal shadowing.** An inner `let` can shadow an outer `var`. But a `var` inside a block can't shadow a `let` from the enclosing block. `var` hoists to the function scope and collides with the `let`.

```js
function ok() {
  var a = 1;
  { let a = 2; }   // fine: block-scoped shadow
}
function bad() {
  let b = 1;
  { var b = 2; }   // SyntaxError: Identifier 'b' has already been declared
}
```

**An inner function declaration hijacks an assignment.**

```js
var a = 1;
function b() {
  a = 10;
  return;
  function a() {} // hoisted to the top of b, so `a` is local inside b
}
b();
console.log(a); // 1: the assignment hit b's local `a`, not the global
```

Code after `return` never runs, but declarations in it are still hoisted. The creation pass doesn't care about control flow.

**Shadowing inside an IIFE, and the missing-semicolon trap.**

```js
let count = 0;
(function printCount() {
  if (count === 0) {
    let count = 1;
    console.log(count); // 1
  }
  console.log(count);   // 0
})();
```

Remove the `;` after `let count = 0` and the code breaks. JavaScript joins the lines and reads `0(function ...)()`, which throws `TypeError: 0 is not a function`. Automatic semicolon insertion does not insert a semicolon before a line that starts with `(` or `[`.

> **Remember:** declarations are hoisted even from unreachable code, and a line starting with `(` or `[` continues the previous line unless that line ends with `;`.

## Closure puzzles beyond the counter

**Fixing the `var` loop without `let`.** Give each iteration its own function scope by passing `i` in as a parameter:

```js
for (var i = 0; i < 3; i++) {
  (function (j) {
    setTimeout(() => console.log(j), 1000);
  })(i);
}
// 0 1 2: each IIFE call gets its own `j`
```

**The module pattern.** An IIFE returns only the public surface. Everything else stays private in the closure. This is how libraries hid state before ES modules:

```js
const Counter = (function () {
  let count = 0;                       // private
  function log() { console.log(count); }
  return {
    inc() { count++; log(); },
    get value() { return count; },
  };
})();
Counter.inc();   // 1
Counter.count;   // undefined: not reachable from outside
```

**Pay once, reuse forever.** A closure can hold an expensive precomputed result:

```js
function makeSquareLookup() {
  const squares = [];
  for (let i = 0; i < 1_000_000; i++) squares[i] = i * i; // runs once
  return (index) => squares[index];                         // O(1) per call
}
const square = makeSquareLookup();
square(6);  // 36
square(50); // 2500
```

**`once`: run a function a single time and cache the result.**

```js
function once(fn) {
  let called = false;
  let result;
  return function (...args) {
    if (!called) {
      called = true;
      result = fn.apply(this, args);
      fn = null; // let the original function be garbage collected
    }
    return result;
  };
}
const init = once(() => console.log("init"));
init(); // "init"
init(); // nothing, returns the cached result
```

Use a separate `called` flag. Testing `if (fn)` works too, but a `called` flag makes it clear the function can't run again, and it still holds if `fn` throws on the first call.

**Infinite currying: `sum(1)(2)(3)()`.** This is different from the fixed-arity `curry` helper. An empty call ends the chain:

```js
function sum(a) {
  return function (b) {
    if (b === undefined) return a;
    return sum(a + b);
  };
}
sum(3)(3)(1)(); // 7
```

**Currying versus partial application.** Currying always produces one-argument functions, `f(a)(b)(c)`. Partial application fixes *some* arguments and returns a function that takes the rest in any grouping. `fn.bind(null, 2)` is partial application, not currying.

## Object reference puzzles

```js
// 1. Keys are strings: every plain object becomes "[object Object]"
const a = {};
const b = { key: "b" };
const c = { key: "c" };
a[b] = 123;
a[c] = 456;
console.log(a[b]); // 456: both wrote to a["[object Object]"]. Use a Map for object keys.

// 2. Duplicate literal keys: last one wins, position of the first is kept
const o = { a: "one", b: "two", a: "three" }; // { a: "three", b: "two" }

// 3. Reassigning a variable doesn't touch other references
let person = { name: "Lydia" };
const members = [person];
person = null;
console.log(members); // [{ name: "Lydia" }]

// 4. Mutating vs rebinding a parameter
function update(p) {
  p.age = 25;                  // mutates the caller's object
  p = { name: "John", age: 50 }; // rebinds only the local name
  return p;
}
const p1 = { name: "Alex", age: 30 };
const p2 = update(p1);
// p1 -> { name: "Alex", age: 25 }, p2 -> { name: "John", age: 50 }

// 5. Default parameters are evaluated on every call
const value = { number: 10 };
const multiply = (x = { ...value }) => console.log((x.number *= 2));
multiply();      // 20 (fresh copy)
multiply();      // 20 (fresh copy again)
multiply(value); // 20 (mutates value.number to 20)
multiply(value); // 40
```

Two small extras: `[..."lydia"]` gives `["l","y","d","i","a"]`, because strings are iterable. `JSON.stringify(obj, ["level", "health"])` serializes only the keys you whitelist.

> **Remember:** object keys are always strings or Symbols. Two different objects used as keys collide on `"[object Object]"`.

## `this` puzzles

```js
const user = {
  name: "Ann",
  greet() { return `Hello, ${this.name}`; },        // method: this = user
  farewell: () => `Bye, ${this.name}`,               // arrow: this = outer (module/global)
  child: {
    name: "Child",
    show() {
      const inner = () => this.name;                 // arrow inherits show's this
      return inner();
    },
  },
};
user.greet();        // "Hello, Ann"
user.farewell();     // "Bye, undefined"
user.child.show();   // "Child": this is the object left of the dot, not the outer one
```

**`ref: this` in a returned literal.** An object literal does not create a `this` scope:

```js
function makeUser() { return { name: "John", ref: this }; }
makeUser().ref.name;     // not "John": `this` was makeUser's this (undefined in strict mode -> TypeError)

function makeUser2() { return { name: "John", ref() { return this; } }; }
makeUser2().ref().name;  // "John": now ref is called as a method of the object
```

**Losing `this` when a method is passed around.**

```js
const logger = { name: "app", log() { console.log(this.name); } };
setTimeout(logger.log, 0);                // undefined: called as a plain function
setTimeout(() => logger.log(), 0);        // "app"
setTimeout(logger.log.bind(logger), 0);   // "app"
```

The same fix applies to callbacks handed to another function. `checkPassword(user.loginOk.bind(user), user.loginFail.bind(user))` works. `checkPassword.call(user, user.loginOk, user.loginFail)` does not, because it changes `this` for `checkPassword` and the callbacks are still called plainly. Partial application covers the one-method version: `user.login.bind(user, true)` and `user.login.bind(user, false)`.

**`this.length` and the `arguments` object.** This one assumes a classic non-module script, where a top-level `var` becomes a property of `window`.

```js
var length = 4;
function callback() { console.log(this.length); }

const obj = {
  length: 5,
  method(fn) { fn(); },            // plain call: this = window
};
obj.method(callback);              // 4

const obj2 = {
  length: 5,
  method() { arguments[0](); },    // called as a property of `arguments`
};
obj2.method(callback, 2, 3);       // 3: this = arguments, which has length 3
```

**Bound functions beat everything except `new`.**

```js
function f() { console.log(this); }
const holder = { g: f.bind(null) };
holder.g();   // globalThis in sloppy mode (null is replaced): the method call can't override a bind

function h() { console.log(this.name); }
h = h.bind({ name: "John" }).bind({ name: "Ann" });
h();          // "John": the first bind wins
```

`apply` still earns its place for spreading arrays into functions written before spread syntax existed: `Math.max.apply(null, nums)` and `arr.push.apply(arr, more)`.

```knowledge-check
{ "questions": [
    { "id": "ip45-fe-note-fejs-this-q1", "type": "mcq",
      "prompt": "`const o = { name: 'x', m() { return this.name; } }; const fn = o.m; fn();` What does `fn()` return in strict mode?",
      "options": [
        {"id":"a","text":"'x', since fn was copied from o"},
        {"id":"b","text":"It throws a TypeError, because fn() is a plain call so this is undefined, and reading undefined.name fails"},
        {"id":"c","text":"undefined, silently"},
        {"id":"d","text":"An empty string"}
      ],
      "correct": "b",
      "explanation": "this is decided at call time by what is left of the dot. Copying the method into a variable drops the object, so this is undefined in strict mode (globalThis in sloppy mode, where it would return window.name)." }
] }
```

## Fixing the `call`/`apply` polyfill

The common polyfill starts with `context = context || globalThis`. That has two bugs:

- `||` replaces valid falsy contexts. `fn.myCall(0)` or `fn.myCall("")` should have `this` as the boxed `0` or `""`, not `globalThis`.
- A primitive context can't hold the temporary property. In strict mode, `"abc"[sym] = fn` throws. In sloppy mode it silently does nothing, so the call then fails.

```js
Function.prototype.myCall = function (context, ...args) {
  if (typeof this !== "function") throw new TypeError(`${this} is not callable`);
  context = context == null ? globalThis : Object(context); // only null/undefined fall back
  const key = Symbol("fn");                                  // can't collide with real keys
  context[key] = this;
  try {
    return context[key](...args);
  } finally {
    delete context[key];                                     // clean up even if fn throws
  }
};

Function.prototype.myApply = function (context, args = []) {
  return this.myCall(context, ...args);
};
```

`context == null` is true only for `null` and `undefined`. `Object(context)` boxes primitives into wrapper objects, which is exactly what native `call` does in sloppy mode. The `try/finally` makes sure the temporary key is removed even if the function throws.

> **Remember:** fall back to `globalThis` only on `null`/`undefined` (`== null` or `??`), never with `||`, and box primitives with `Object(context)`.

## Coercion traps

| Expression | Result | Why |
|---|---|---|
| `"5" + 3` | `"53"` | `+` with a string concatenates |
| `"5" - 3` | `2` | every other arithmetic operator converts to number |
| `true + 1` | `2` | `true` becomes `1` |
| `null + 1` | `1` | `null` becomes `0` |
| `undefined + 1` | `NaN` | `undefined` becomes `NaN` |
| `[] + []` | `""` | both become `""` |
| `[] + {}` | `"[object Object]"` | string concatenation |
| `{} + []` at the start of a statement | `0` | `{}` is parsed as an empty block, leaving `+[]` |
| `({} + [])` | `"[object Object]"` | as an expression it's ordinary concatenation |
| `[] == ![]` | `true` | `![]` is `false`, then `"" == 0`, then `0 == 0` |
| `1 < 2 < 3` | `true` | `true < 3`, then `1 < 3` |
| `3 > 2 > 1` | `false` | `true > 1`, then `1 > 1` |
| `NaN == NaN` | `false` | use `Number.isNaN` |

`3 > 2 > 1` is the favourite because it reads as true in plain maths. Comparisons evaluate left to right, and the boolean in the middle becomes a number.

```knowledge-check
{ "questions": [
    { "id": "ip45-fe-note-fejs-coerce-q1", "type": "mcq",
      "prompt": "Why does `3 > 2 > 1` evaluate to `false`?",
      "options": [
        {"id":"a","text":"Chained comparisons are a syntax error that silently returns false"},
        {"id":"b","text":"It evaluates left to right: 3 > 2 is true, then true > 1 converts true to 1, and 1 > 1 is false"},
        {"id":"c","text":"> compares strings lexicographically"},
        {"id":"d","text":"Numbers above 2 are coerced to NaN"}
      ],
      "correct": "b",
      "explanation": "JavaScript has no chained comparisons. The first comparison produces a boolean, which is converted to 1 or 0 for the second." }
] }
```

## Event handler `this`, non-bubbling events, and backdrop clicks

Inside a handler written as a regular function, `this === event.currentTarget`, the element the listener is attached to. Inside an arrow handler, `this` is whatever it was in the surrounding scope. `this.target` doesn't exist, because `target` lives on the event object.

Some events don't bubble, so delegation from a parent silently never sees them:

| Doesn't bubble | Bubbling alternative |
|---|---|
| `focus`, `blur` | `focusin`, `focusout` |
| `mouseenter`, `mouseleave` | `mouseover`, `mouseout` |
| `load`, `unload`, `scroll` on an element | listen on the element itself (or use capture) |

To delegate focus handling for a whole form, listen for `focusin` on the form, not `focus`.

**Close a modal on an outside click** by comparing `target` with the backdrop itself. Clicks inside the content bubble up to the backdrop with a different `target`:

```js
backdrop.addEventListener("click", (e) => {
  if (e.target === backdrop) closeModal(); // the backdrop itself was clicked, not the dialog inside
});
```

> **Remember:** delegation needs bubbling. For focus use `focusin`/`focusout`. For hover use `mouseover`/`mouseout`.
