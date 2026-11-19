---
kind: quiz
id_key: interview-prep-45/code-comeback/javascript-core
course: interview-prep-45
section: code-comeback
section_title: 100-Day Code Comeback
section_position: 100
section_group: Personal practice
title: Code Comeback — JavaScript Core
position: 4
estimated_minutes: 150
source:
- 100-Day Coding Comeback Plan (user supplied)
pass_percentage: 70
duration_minutes: 150
questions:
- id_key: d15-var-hoist
  type: mcq
  difficulty: beginner
  points: 1
  prompt: |-
    **Day 15.** Predict the output (typeof of each name, space separated).

    ```js
    console.log(typeof a, typeof f, typeof g);
    var a = 1;
    function f() {}
    var g = function () {};
    ```
  multiple: false
  options:
  - text: number function function
    correct: false
  - text: undefined function undefined
    correct: true
  - text: undefined undefined undefined
    correct: false
  - text: ReferenceError
    correct: false
  explanation: Function declarations are hoisted with their body. `var` is hoisted as `undefined`, so `a` and `g` are both `undefined` at the first line; the function expression assigned to `g` does not exist yet.
- id_key: d15-tdz
  type: mcq
  difficulty: intermediate
  points: 2
  prompt: |-
    **Day 15.** Predict the output.

    ```js
    let v = 'outer';
    function show() {
      try { return v; } catch (e) { return e.name; }
      let v = 'inner';
    }
    console.log(show());
    ```
  multiple: false
  options:
  - text: outer
    correct: false
  - text: inner
    correct: false
  - text: undefined
    correct: false
  - text: ReferenceError
    correct: true
  explanation: '`let v` inside `show` is hoisted to the top of the function body and shadows the outer `v`, but it is in the temporal dead zone until its declaration line runs. Reading it earlier throws ReferenceError, which the `catch` returns.'
- id_key: d15-loop-closure
  type: mcq
  difficulty: intermediate
  points: 2
  prompt: |-
    **Day 15.** Predict the output (two comma-joined lists separated by a space).

    ```js
    const fns = [];
    for (var i = 0; i < 3; i++) fns.push(() => i);
    const gs = [];
    for (let j = 0; j < 3; j++) gs.push(() => j);
    console.log(fns.map((f) => f()).join(','), gs.map((f) => f()).join(','));
    ```
  multiple: false
  options:
  - text: 0,1,2 0,1,2
    correct: false
  - text: 3,3,3 0,1,2
    correct: true
  - text: 3,3,3 3,3,3
    correct: false
  - text: 0,1,2 3,3,3
    correct: false
  explanation: '`var i` is one binding shared by all three arrows, which run after the loop ended at 3. `let j` creates a fresh binding per iteration, so each arrow keeps its own value.'
- id_key: d15-const
  type: mcq
  difficulty: beginner
  points: 1
  prompt: |-
    **Day 15.** Predict the output.

    ```js
    const o = { n: 1 };
    o.n++;
    try { o = { n: 5 }; } catch (e) { console.log(e.name); }
    console.log(o.n);
    ```
  multiple: false
  options:
  - text: '2'
    correct: false
  - text: TypeError 2
    correct: true
  - text: SyntaxError
    correct: false
  - text: TypeError 1
    correct: false
  explanation: '`const` freezes the binding, not the object: `o.n++` works, but reassigning `o` throws TypeError at runtime (not a syntax error).'
- id_key: d16-counter
  type: coding
  difficulty: beginner
  points: 2
  prompt: '**Day 16 — Counter factory.** Implement `makeCounter(start)` returning an object with `inc()`, `dec()`, `get()` and `reset()`. `inc` and `dec` change the value by 1 and return the new value, `get` returns the current value, `reset` restores `start` and returns it. The count must live in a closure: the returned object may contain only functions, and two counters must not share state. The harness prints the list of returned values as JSON, then a second line `private` (or `leaks state` if the object has a non-function property).'
  languages:
  - javascript
  starter_code:
    javascript: |
      // ===== YOUR CODE (edit only this block) =====
      function makeCounter(start) {
        // return { inc, dec, get, reset } backed by a closure variable
      }
      // ===== END YOUR CODE =====

      // ===== harness: do not edit below this line =====
      const input = JSON.parse(require('fs').readFileSync(0, 'utf8'));
      const counters = {};
      for (const [name, init] of Object.entries(input.start)) counters[name] = makeCounter(init);
      const out = input.ops.map(([name, op]) => counters[name][op]());
      console.log(JSON.stringify(out));
      const leaks = Object.values(counters).some((k) => Object.values(k).some((v) => typeof v !== 'function'));
      console.log(leaks ? 'leaks state' : 'private');
  test_cases:
  - stdin: '{"start":{"a":0,"b":10},"ops":[["a","inc"],["a","inc"],["b","dec"],["a","get"],["b","get"]]}'
    expected: |-
      [1,2,9,2,9]
      private
    hidden: false
    weight: 1
  - stdin: '{"start":{"x":5},"ops":[["x","inc"],["x","reset"],["x","dec"]]}'
    expected: |-
      [6,5,4]
      private
    hidden: true
    weight: 1
  - stdin: '{"start":{"a":0,"b":0},"ops":[["a","inc"],["b","get"],["a","inc"],["b","inc"]]}'
    expected: |-
      [1,0,2,1]
      private
    hidden: true
    weight: 1
  explanation: A closure keeps `count` alive after `makeCounter` returns and no one else can reach it. Each call creates a new scope, so counters are independent.
- id_key: d16-once
  type: coding
  difficulty: intermediate
  points: 3
  prompt: '**Day 16 — once(fn).** Implement `once(fn)`: the returned function calls `fn` on its first call only and returns that first result on every later call, whatever the later arguments are. Falsy first results (`0`, `''''`, `undefined`) must be cached too. The harness calls `once` with a function that counts its executions and multiplies by 10, then prints `{"results":[...],"calls":N}`.'
  languages:
  - javascript
  starter_code:
    javascript: |
      // ===== YOUR CODE (edit only this block) =====
      function once(fn) {
        // return a wrapper that runs fn at most one time
      }
      // ===== END YOUR CODE =====

      // ===== harness: do not edit below this line =====
      const input = JSON.parse(require('fs').readFileSync(0, 'utf8'));
      let calls = 0;
      const f = once((x) => { calls++; return x * 10; });
      const results = input.args.map((a) => f(a));
      console.log(JSON.stringify({ results, calls }));
  test_cases:
  - stdin: '{"args":[2,3,4]}'
    expected: '{"results":[20,20,20],"calls":1}'
    hidden: false
    weight: 1
  - stdin: '{"args":[0,5]}'
    expected: '{"results":[0,0],"calls":1}'
    hidden: true
    weight: 1
  - stdin: '{"args":[]}'
    expected: '{"results":[],"calls":0}'
    hidden: true
    weight: 1
  explanation: Track a separate `called` flag; testing the cached value for truthiness breaks when the first result is `0`.
- id_key: d16-memoize
  type: coding
  difficulty: intermediate
  points: 3
  prompt: '**Day 16 — memoize(fn).** Implement `memoize(fn)` that caches by the full argument list (use `JSON.stringify(args)` as the key). Equal argument lists must hit the cache; different orders such as `[1,2]` and `[2,1]` are different keys. Falsy results are cached too. The harness''s `fn` sums its arguments and counts real executions; it prints `{"results":[...],"real":N}`.'
  languages:
  - javascript
  starter_code:
    javascript: |
      // ===== YOUR CODE (edit only this block) =====
      function memoize(fn) {
        // return a caching wrapper
      }
      // ===== END YOUR CODE =====

      // ===== harness: do not edit below this line =====
      const input = JSON.parse(require('fs').readFileSync(0, 'utf8'));
      let real = 0;
      const sum = memoize((...a) => { real++; return a.reduce((s, x) => s + x, 0); });
      const results = input.calls.map((a) => sum(...a));
      console.log(JSON.stringify({ results, real }));
  test_cases:
  - stdin: '{"calls":[[1,2],[1,2],[2,1],[1,2],[]]}'
    expected: '{"results":[3,3,3,3,0],"real":3}'
    hidden: false
    weight: 1
  - stdin: '{"calls":[[0],[0],[0]]}'
    expected: '{"results":[0,0,0],"real":1}'
    hidden: true
    weight: 1
  - stdin: '{"calls":[]}'
    expected: '{"results":[],"real":0}'
    hidden: true
    weight: 1
  explanation: Use `Map.has` rather than checking the cached value, otherwise a cached `0` looks like a miss and `fn` runs again.
- id_key: d17-mybind
  type: coding
  difficulty: advanced
  points: 4
  prompt: '**Day 17 — Function.prototype.myBind.** Implement `Function.prototype.myBind(ctx, ...bound)` without using the native `bind`. The returned function calls the original with `this` set to `ctx` and arguments `[...bound, ...later]`. When the bound function is used with `new`, `ctx` must be ignored and the new object must still be `instanceof` the original constructor. The harness prints the JSON string result of `greet`, or `{"x":..,"y":..,"isPoint":..}` in `new` mode.'
  languages:
  - javascript
  starter_code:
    javascript: |
      // ===== YOUR CODE (edit only this block) =====
      Function.prototype.myBind = function (ctx, ...bound) {
        // return a bound function
      };
      // ===== END YOUR CODE =====

      // ===== harness: do not edit below this line =====
      const input = JSON.parse(require('fs').readFileSync(0, 'utf8'));
      function greet(greeting, punct) { return greeting + ', ' + this.name + punct; }
      function Point(x, y) { this.x = x; this.y = y; }

      if (input.mode === 'new') {
        const B = Point.myBind({ ignored: true }, ...input.bound);
        const p = new B(...input.later);
        console.log(JSON.stringify({ x: p.x, y: p.y, isPoint: p instanceof Point }));
      } else {
        console.log(JSON.stringify(greet.myBind(input.ctx, ...input.bound)(...input.later)));
      }
  test_cases:
  - stdin: '{"mode":"call","ctx":{"name":"Ava"},"bound":["Hi"],"later":["!"]}'
    expected: '"Hi, Ava!"'
    hidden: false
    weight: 1
  - stdin: '{"mode":"call","ctx":{"name":"Ben"},"bound":["Hey","?"],"later":[]}'
    expected: '"Hey, Ben?"'
    hidden: true
    weight: 1
  - stdin: '{"mode":"call","ctx":{"name":"Cy"},"bound":[],"later":["Yo","."]}'
    expected: '"Yo, Cy."'
    hidden: true
    weight: 1
  - stdin: '{"mode":"new","bound":[1],"later":[2]}'
    expected: '{"x":1,"y":2,"isPoint":true}'
    hidden: true
    weight: 1
  explanation: Partial application is `[...bound, ...later]`. `new.target` tells you the function was called as a constructor, in which case `this` is the fresh instance and `ctx` is ignored; linking `Bound.prototype` keeps `instanceof` working.
- id_key: d17-mycall
  type: coding
  difficulty: advanced
  points: 4
  prompt: '**Day 17 — Function.prototype.myCall.** Implement `Function.prototype.myCall(ctx, ...args)` without `call`, `apply` or `bind`. A `null`/`undefined` context becomes `globalThis`; primitives are boxed with `Object(ctx)` like sloppy-mode `call`. The temporary property you use to invoke the function must not collide with the context''s own keys and must be removed afterwards. The harness prints `{"result":..,"keys":[own keys of ctx afterwards, or null if ctx is not an object],"syms":number of symbol keys left}`.'
  languages:
  - javascript
  starter_code:
    javascript: |
      // ===== YOUR CODE (edit only this block) =====
      Function.prototype.myCall = function (ctx, ...args) {
        // invoke this with `this === ctx`
      };
      // ===== END YOUR CODE =====

      // ===== harness: do not edit below this line =====
      const input = JSON.parse(require('fs').readFileSync(0, 'utf8'));
      function greet(greeting, punct) { return greeting + ', ' + this.name + punct; }
      function Point(x, y) { this.x = x; this.y = y; }
      function whoAmI() { return this === globalThis; }
      function typeOfThis() { return typeof this; }
      const fns = { greet, whoAmI, typeOfThis };
      const result = fns[input.fn].myCall(input.ctx, ...input.args);
      const isObj = input.ctx !== null && typeof input.ctx === 'object';
      console.log(JSON.stringify({
        result,
        keys: isObj ? Object.keys(input.ctx) : null,
        syms: isObj ? Object.getOwnPropertySymbols(input.ctx).length : 0,
      }));
  test_cases:
  - stdin: '{"fn":"greet","ctx":{"name":"Ava"},"args":["Hi","!"]}'
    expected: '{"result":"Hi, Ava!","keys":["name"],"syms":0}'
    hidden: false
    weight: 1
  - stdin: '{"fn":"greet","ctx":{"name":"Ben","fn":"keep"},"args":["Yo","?"]}'
    expected: '{"result":"Yo, Ben?","keys":["name","fn"],"syms":0}'
    hidden: true
    weight: 1
  - stdin: '{"fn":"whoAmI","ctx":null,"args":[]}'
    expected: '{"result":true,"keys":null,"syms":0}'
    hidden: true
    weight: 1
  - stdin: '{"fn":"typeOfThis","ctx":5,"args":[]}'
    expected: '{"result":"object","keys":null,"syms":0}'
    hidden: true
    weight: 1
  explanation: Attaching the function as a method makes `this` the receiver. A `Symbol` key cannot collide with user keys, and `finally` guarantees cleanup even if the call throws.
- id_key: d17-arrow-this
  type: mcq
  difficulty: intermediate
  points: 2
  prompt: |-
    **Day 17.** Predict the output (three values, space separated). Class bodies are strict mode.

    ```js
    class Box {
      constructor() { this.v = 7; }
      method() { return this && this.v; }
      arrow = () => this.v;
    }
    const b = new Box();
    const { method, arrow } = b;
    console.log(b.method(), arrow(), method());
    ```
  multiple: false
  options:
  - text: 7 7 7
    correct: false
  - text: 7 7 undefined
    correct: true
  - text: 7 undefined undefined
    correct: false
  - text: 7 7 TypeError
    correct: false
  explanation: '`method` is a normal method: detached, `this` is `undefined` in strict code, so `this && this.v` is `undefined`. The class-field arrow captured `this` at construction time, so it still returns 7 when detached.'
- id_key: d18-inheritance
  type: coding
  difficulty: intermediate
  points: 4
  prompt: '**Day 18 — Prototypes vs classes.** Build the same hierarchy twice. Prototype version: constructors `AnimalP(name)` and `DogP(name, breed)`. Class version: `AnimalC` and `DogC extends AnimalC`. Rules for both: an animal''s `speak()` returns `"<name> makes a sound"`; a dog sets `name` and `breed` as own properties, overrides `speak()` to return `"<name> barks"`, and has `describe()` returning `"<animal speak> then <dog speak>"` (call the parent''s `speak`). `speak` and `describe` must live on prototypes, not on instances, and `dog.constructor` must be the dog constructor. The harness prints one JSON object comparing both versions.'
  languages:
  - javascript
  starter_code:
    javascript: |
      // ===== YOUR CODE (edit only this block) =====
      function AnimalP(name) {}
      function DogP(name, breed) {}

      class AnimalC {}
      class DogC extends AnimalC {}
      // ===== END YOUR CODE =====

      // ===== harness: do not edit below this line =====
      const input = JSON.parse(require('fs').readFileSync(0, 'utf8'));
      function summarize(d, Animal, Dog) {
        return {
          speak: d.speak(),
          describe: d.describe(),
          isDog: d instanceof Dog,
          isAnimal: d instanceof Animal,
          own: Object.keys(d),
          speakIsOwn: Object.prototype.hasOwnProperty.call(d, 'speak'),
          ctorOk: d.constructor === Dog,
        };
      }
      console.log(JSON.stringify({
        proto: summarize(new DogP(input.name, input.breed), AnimalP, DogP),
        cls: summarize(new DogC(input.name, input.breed), AnimalC, DogC),
      }));
  test_cases:
  - stdin: '{"name":"Rex","breed":"lab"}'
    expected: '{"proto":{"speak":"Rex barks","describe":"Rex makes a sound then Rex barks","isDog":true,"isAnimal":true,"own":["name","breed"],"speakIsOwn":false,"ctorOk":true},"cls":{"speak":"Rex barks","describe":"Rex makes a sound then Rex barks","isDog":true,"isAnimal":true,"own":["name","breed"],"speakIsOwn":false,"ctorOk":true}}'
    hidden: false
    weight: 1
  - stdin: '{"name":"Mia","breed":"pug"}'
    expected: '{"proto":{"speak":"Mia barks","describe":"Mia makes a sound then Mia barks","isDog":true,"isAnimal":true,"own":["name","breed"],"speakIsOwn":false,"ctorOk":true},"cls":{"speak":"Mia barks","describe":"Mia makes a sound then Mia barks","isDog":true,"isAnimal":true,"own":["name","breed"],"speakIsOwn":false,"ctorOk":true}}'
    hidden: true
    weight: 1
  - stdin: '{"name":"Zed","breed":"husky"}'
    expected: '{"proto":{"speak":"Zed barks","describe":"Zed makes a sound then Zed barks","isDog":true,"isAnimal":true,"own":["name","breed"],"speakIsOwn":false,"ctorOk":true},"cls":{"speak":"Zed barks","describe":"Zed makes a sound then Zed barks","isDog":true,"isAnimal":true,"own":["name","breed"],"speakIsOwn":false,"ctorOk":true}}'
    hidden: true
    weight: 1
  explanation: '`Object.create(Parent.prototype)` links the chain; assigning it replaces the default prototype so `constructor` must be restored. `class ... extends` does the same wiring and `super.method()` replaces `Parent.prototype.method.call(this)`.'
- id_key: d18-enumerable
  type: mcq
  difficulty: intermediate
  points: 2
  prompt: |-
    **Day 18.** Predict the output: what `for...in` lists for the function-style instance, then whether it lists nothing for the class instance.

    ```js
    function P() {}
    P.prototype.hi = function () {};
    class C { hi() {} }
    const keys = (o) => { const r = []; for (const k in o) r.push(k); return r.join(); };
    console.log(keys(new P()), keys(new C()) === '');
    ```
  multiple: false
  options:
  - text: hi true
    correct: true
  - text: hi false
    correct: false
  - text: ' true'
    correct: false
  - text: ' false'
    correct: false
  explanation: Methods assigned with `P.prototype.hi = ...` are enumerable and `for...in` walks the prototype chain. Methods declared in a class body are non-enumerable, so the class instance lists nothing.
- id_key: d18-extends-chain
  type: mcq
  difficulty: intermediate
  points: 2
  prompt: |-
    **Day 18.** Predict the output (three values).

    ```js
    class A {}
    class B extends A {}
    console.log(Object.getPrototypeOf(B) === A, Object.getPrototypeOf(B.prototype) === A.prototype, typeof A);
    ```
  multiple: false
  options:
  - text: true true function
    correct: true
  - text: false true function
    correct: false
  - text: true false object
    correct: false
  - text: true true object
    correct: false
  explanation: '`class B extends A` sets `B.__proto__ = A` (static inheritance) and `B.prototype.__proto__ = A.prototype` (instance inheritance). Classes are functions, so `typeof A` is `function`.'
- id_key: d19-array-polyfills
  type: coding
  difficulty: intermediate
  points: 4
  prompt: '**Day 19 — myMap, myFilter, myReduce.** Add `myMap(cb, thisArg)`, `myFilter(cb, thisArg)` and `myReduce(cb, init?)` to `Array.prototype` without using the native versions. Callbacks receive `(value, index, array)` (reduce: `(acc, value, index, array)`), and `thisArg` is the callback''s `this`. `myReduce` without an initial value starts from the first element (index 1 is the first callback index); with an empty array and no initial value it throws `TypeError`. An explicit initial value of `null` or `undefined` still counts as provided. The harness prints one JSON array with one result per operation (errors print as the error name).'
  languages:
  - javascript
  starter_code:
    javascript: |
      // ===== YOUR CODE (edit only this block) =====
      Array.prototype.myMap = function (cb, thisArg) {
        // ...
      };
      Array.prototype.myFilter = function (cb, thisArg) {
        // ...
      };
      Array.prototype.myReduce = function (cb, ...rest) {
        // ...
      };
      // ===== END YOUR CODE =====

      // ===== harness: do not edit below this line =====
      const input = JSON.parse(require('fs').readFileSync(0, 'utf8'));
      const fns = {
        double: (x) => x * 2,
        isEven: (x) => x % 2 === 0,
        oddIndex: (x, i) => i % 2 === 1,
        withIndex: (x, i) => x + i,
        sum: (a, b) => a + b,
        weighted: (acc, x, i) => acc + x * i,
        tag: function (x) { return this.p + x; },
      };
      const out = input.map((c) => {
        try {
          if (c.op === 'map') return c.arr.myMap(fns[c.fn], c.thisArg);
          if (c.op === 'filter') return c.arr.myFilter(fns[c.fn], c.thisArg);
          return Object.hasOwn(c, 'init') ? c.arr.myReduce(fns[c.fn], c.init) : c.arr.myReduce(fns[c.fn]);
        } catch (e) {
          return e.name;
        }
      });
      console.log(JSON.stringify(out));
  test_cases:
  - stdin: '[{"op":"map","arr":[1,2,3],"fn":"double"},{"op":"filter","arr":[1,2,3,4],"fn":"isEven"},{"op":"reduce","arr":[1,2,3,4],"fn":"sum","init":10},{"op":"reduce","arr":[1,2,3],"fn":"sum"}]'
    expected: '[[2,4,6],[2,4],20,6]'
    hidden: false
    weight: 1
  - stdin: '[{"op":"map","arr":[10,20,30],"fn":"withIndex"},{"op":"reduce","arr":[5,6,7],"fn":"weighted","init":0},{"op":"map","arr":["a","b"],"fn":"tag","thisArg":{"p":"#"}},{"op":"filter","arr":["a","b","c","d"],"fn":"oddIndex"}]'
    expected: '[[10,21,32],20,["#a","#b"],["b","d"]]'
    hidden: true
    weight: 1
  - stdin: '[{"op":"reduce","arr":[],"fn":"sum"},{"op":"reduce","arr":[],"fn":"sum","init":7},{"op":"reduce","arr":[4],"fn":"sum"},{"op":"reduce","arr":[1,2],"fn":"sum","init":null},{"op":"reduce","arr":[5,6,7],"fn":"weighted"}]'
    expected: '["TypeError",7,4,3,25]'
    hidden: true
    weight: 1
  explanation: Pass `index` and the array to the callback exactly like the native methods. Detect an explicit initial value with the number of extra arguments, not with `init === undefined`.
- id_key: d19-groupby
  type: coding
  difficulty: intermediate
  points: 3
  prompt: '**Day 19 — groupBy.** Implement `groupBy(arr, keyFn)` returning an object that maps each key to the array of items (in input order) that produced it. `keyFn` is either a function called as `keyFn(item, index)` or a string naming a property of each item. Keys named like `constructor` or `toString` must behave like any other key. The harness prints the result with `JSON.stringify`.'
  languages:
  - javascript
  starter_code:
    javascript: |
      // ===== YOUR CODE (edit only this block) =====
      function groupBy(arr, keyFn) {
        // return { key: [items] }
      }
      // ===== END YOUR CODE =====

      // ===== harness: do not edit below this line =====
      const input = JSON.parse(require('fs').readFileSync(0, 'utf8'));
      const fns = {
        len: (s) => s.length,
        parity: (n) => (n % 2 === 0 ? 'even' : 'odd'),
        evenIndex: (x, i) => (i % 2 === 0 ? 'even' : 'odd'),
      };
      console.log(JSON.stringify(groupBy(input.arr, fns[input.by] || input.by)));
  test_cases:
  - stdin: '{"arr":["one","two","three","four"],"by":"len"}'
    expected: '{"3":["one","two"],"4":["four"],"5":["three"]}'
    hidden: false
    weight: 1
  - stdin: '{"arr":[1,2,3,4,5],"by":"parity"}'
    expected: '{"odd":[1,3,5],"even":[2,4]}'
    hidden: false
    weight: 1
  - stdin: '{"arr":[{"kind":"constructor","n":1},{"kind":"toString","n":2},{"kind":"constructor","n":3}],"by":"kind"}'
    expected: '{"constructor":[{"kind":"constructor","n":1},{"kind":"constructor","n":3}],"toString":[{"kind":"toString","n":2}]}'
    hidden: true
    weight: 1
  - stdin: '{"arr":["x","y","z","w"],"by":"evenIndex"}'
    expected: '{"even":["x","z"],"odd":["y","w"]}'
    hidden: true
    weight: 1
  - stdin: '{"arr":[],"by":"len"}'
    expected: '{}'
    hidden: true
    weight: 1
  explanation: A prototype-less object (or a `Map`) avoids inherited keys such as `constructor`. Passing the index mirrors the array callbacks.
- id_key: d20-deepclone
  type: coding
  difficulty: intermediate
  points: 3
  prompt: '**Day 20 — deepClone.** Implement `deepClone(value)` for JSON-like data (objects, arrays, numbers, strings, booleans, `null`) without `structuredClone` or `JSON.parse(JSON.stringify(...))`. The clone must share no object or array with the original. The harness mutates the clone deeply (every array gets `''X''` pushed, every object gets `m: 1`) and prints `{"orig":..,"clone":..,"shares":bool}` where `shares` reports whether any nested reference is still shared.'
  languages:
  - javascript
  starter_code:
    javascript: |
      // ===== YOUR CODE (edit only this block) =====
      function deepClone(value) {
        // return an independent copy
      }
      // ===== END YOUR CODE =====

      // ===== harness: do not edit below this line =====
      const input = JSON.parse(require('fs').readFileSync(0, 'utf8'));
      function mutate(x) {
        if (Array.isArray(x)) { x.push('X'); x.forEach(mutate); }
        else if (x && typeof x === 'object') { x.m = 1; Object.values(x).forEach(mutate); }
      }
      function shares(a, b) {
        if (a && typeof a === 'object') {
          if (a === b) return true;
          return Object.keys(a).some((k) => shares(a[k], b && b[k]));
        }
        return false;
      }
      const clone = deepClone(input);
      const snapshot = JSON.stringify(input);
      mutate(clone);
      console.log(JSON.stringify({ orig: JSON.parse(snapshot) && input, clone, shares: shares(input, clone) }));
  test_cases:
  - stdin: '{"a":1,"b":{"c":[1,2,{"d":3}]},"e":null}'
    expected: '{"orig":{"a":1,"b":{"c":[1,2,{"d":3}]},"e":null},"clone":{"a":1,"b":{"c":[1,2,{"d":3,"m":1},"X"],"m":1},"e":null,"m":1},"shares":false}'
    hidden: false
    weight: 1
  - stdin: '[1,[2,[3]],{"x":{"y":[]}}]'
    expected: '{"orig":[1,[2,[3]],{"x":{"y":[]}}],"clone":[1,[2,[3,"X"],"X"],{"x":{"y":["X"],"m":1},"m":1},"X"],"shares":false}'
    hidden: true
    weight: 1
  - stdin: '5'
    expected: '{"orig":5,"clone":5,"shares":false}'
    hidden: true
    weight: 1
  - stdin: '{}'
    expected: '{"orig":{},"clone":{"m":1},"shares":false}'
    hidden: true
    weight: 1
  explanation: Recurse into arrays and plain objects, return primitives as-is. `null` has `typeof 'object'`, so guard for it.
- id_key: d20-deepequal
  type: coding
  difficulty: intermediate
  points: 3
  prompt: '**Day 20 — deepEqual.** Implement `deepEqual(a, b)` for JSON-like values. Objects are equal when they have the same keys (any order) with deeply equal values; arrays are equal when same length and deeply equal items in order; an array is never equal to an object; `null` is only equal to `null`; primitives compare with `===` (so `1` and `"1"` differ). The harness prints a JSON array of booleans, one per input pair.'
  languages:
  - javascript
  starter_code:
    javascript: |
      // ===== YOUR CODE (edit only this block) =====
      function deepEqual(a, b) {
        // return true or false
      }
      // ===== END YOUR CODE =====

      // ===== harness: do not edit below this line =====
      const input = JSON.parse(require('fs').readFileSync(0, 'utf8'));
      console.log(JSON.stringify(input.map(([a, b]) => deepEqual(a, b))));
  test_cases:
  - stdin: '[[{"a":1,"b":[1,2]},{"b":[1,2],"a":1}],[{"a":1},{"a":1,"b":2}],[[1,2],[1,2,3]],[{"0":1},[1]],[null,{}],[{"a":{"b":{"c":1}}},{"a":{"b":{"c":2}}}],[1,1],[1,"1"]]'
    expected: '[true,false,false,false,false,false,true,false]'
    hidden: false
    weight: 1
  - stdin: '[[[],{}],[{},{}],[[],[]],[null,null],[{"a":null},{"a":0}],[[1,[2]],[1,[2]]],[{"a":1,"b":2},{"a":1,"c":2}]]'
    expected: '[false,true,true,true,false,true,false]'
    hidden: true
    weight: 1
  - stdin: '[[{"x":[{"y":1},{"y":2}]},{"x":[{"y":1},{"y":2}]}],[{"x":[{"y":1},{"y":2}]},{"x":[{"y":2},{"y":1}]}]]'
    expected: '[true,false]'
    hidden: true
    weight: 1
  explanation: Compare key counts first, then check each key exists on `b` before recursing; checking `Array.isArray` on both sides avoids `{0:1}` equalling `[1]`.
- id_key: d20-flatten
  type: coding
  difficulty: intermediate
  points: 3
  prompt: '**Day 20 — Flatten to dot-keys.** Implement `flatten(obj)` turning nested objects and arrays into a flat object whose keys are paths joined with `.`; array items use their index (`tags.0`). Empty objects and empty arrays are kept as leaf values, as is `null`. Keys appear in depth-first input order. The harness prints `JSON.stringify(flatten(input))`.'
  languages:
  - javascript
  starter_code:
    javascript: |
      // ===== YOUR CODE (edit only this block) =====
      function flatten(obj) {
        // return a flat { 'a.b.0': value } object
      }
      // ===== END YOUR CODE =====

      // ===== harness: do not edit below this line =====
      const input = JSON.parse(require('fs').readFileSync(0, 'utf8'));
      console.log(JSON.stringify(flatten(input)));
  test_cases:
  - stdin: '{"a":1,"b":{"c":2,"d":{"e":3}}}'
    expected: '{"a":1,"b.c":2,"b.d.e":3}'
    hidden: false
    weight: 1
  - stdin: '{"users":[{"name":"A","tags":["x","y"]},{"name":"B"}]}'
    expected: '{"users.0.name":"A","users.0.tags.0":"x","users.0.tags.1":"y","users.1.name":"B"}'
    hidden: true
    weight: 1
  - stdin: '{"a":{},"b":[],"c":null,"d":{"e":{}}}'
    expected: '{"a":{},"b":[],"c":null,"d.e":{}}'
    hidden: true
    weight: 1
  - stdin: '{}'
    expected: '{"":{}}'
    hidden: true
    weight: 1
  explanation: Walk with a path prefix; treat only non-empty objects and arrays as containers so empty ones survive as leaves. Arrays and objects share `Object.keys`.
- id_key: d21-curry
  type: coding
  difficulty: advanced
  points: 4
  prompt: '**Day 21 — curry.** Revision mix of closures and `apply`: implement `curry(fn)`. The curried function collects arguments over any number of calls (`f(1)(2)(3)`, `f(1, 2)(3)`, `f(1)(2, 3)`, `f()(1,2,3)`) and calls `fn` once at least `fn.length` arguments have been collected, returning its result. Partially applied functions must be reusable: calling one with different arguments twice must not share state. The harness applies `first` arguments, then, if the result is still a function, calls it once per entry of `branches` and prints `{"results":[...]}` (`"fn"` where the result is still a function), or `{"value":v}` when `first` already completes the call.'
  languages:
  - javascript
  starter_code:
    javascript: |
      // ===== YOUR CODE (edit only this block) =====
      function curry(fn) {
        // return a curried version of fn
      }
      // ===== END YOUR CODE =====

      // ===== harness: do not edit below this line =====
      const input = JSON.parse(require('fs').readFileSync(0, 'utf8'));
      const fns = {
        add3: (a, b, c) => a + b + c,
        mul2: (a, b) => a * b,
        join4: (a, b, c, d) => [a, b, c, d].join('-'),
      };
      const r = curry(fns[input.fn])(...input.first);
      if (typeof r !== 'function') console.log(JSON.stringify({ value: r }));
      else console.log(JSON.stringify({ results: input.branches.map((b) => { const v = r(...b); return typeof v === 'function' ? 'fn' : v; }) }));
  test_cases:
  - stdin: '{"fn":"add3","first":[1],"branches":[[2,3],[10,20],[2]]}'
    expected: '{"results":[6,31,"fn"]}'
    hidden: false
    weight: 1
  - stdin: '{"fn":"add3","first":[1,2,3],"branches":[]}'
    expected: '{"value":6}'
    hidden: true
    weight: 1
  - stdin: '{"fn":"join4","first":[],"branches":[["w","x","y","z"],["w","x"]]}'
    expected: '{"results":["w-x-y-z","fn"]}'
    hidden: true
    weight: 1
  - stdin: '{"fn":"mul2","first":[3],"branches":[[4],[5],[6,7]]}'
    expected: '{"results":[12,15,18]}'
    hidden: true
    weight: 1
  explanation: Each partial application closes over its own `args` array; spreading into a new array on every call (instead of pushing into a shared one) is what keeps partials reusable.
- id_key: d21-spread-shallow
  type: mcq
  difficulty: intermediate
  points: 2
  prompt: |-
    **Day 21.** Predict the output (three numbers).

    ```js
    const a = { n: { v: 1 }, l: [1] };
    const b = { ...a };
    b.n.v = 2;
    b.l = [...b.l, 9];
    console.log(a.n.v, a.l.length, b.l.length);
    ```
  multiple: false
  options:
  - text: 1 1 1
    correct: false
  - text: 2 1 2
    correct: true
  - text: 2 2 2
    correct: false
  - text: 1 1 2
    correct: false
  explanation: 'Spread copies one level: `b.n` is the same object as `a.n`, so `b.n.v = 2` is visible through `a`. `b.l = [...]` replaces b''s own property with a new array, leaving `a.l` untouched (length 1) while `b.l` has length 2.'
- id_key: d21-arrow-method
  type: mcq
  difficulty: intermediate
  points: 2
  prompt: |-
    **Day 21.** Predict the output (two numbers).

    ```js
    const o = { v: 1, get() { return () => this.v; } };
    const g = o.get();
    const p = { v: 2, g };
    console.log(g(), p.g());
    ```
  multiple: false
  options:
  - text: 1 1
    correct: true
  - text: 1 2
    correct: false
  - text: 2 2
    correct: false
  - text: 1 undefined
    correct: false
  explanation: The arrow returned from `get()` captured `this` when `get` ran with receiver `o`. Copying `g` onto `p` does not rebind an arrow, so both calls read `o.v`.
---

# Days 15-21: JavaScript core

Write each exercise from a blank block: the starter file has a clearly marked `YOUR CODE` area above a read-only harness that parses stdin, calls your function and prints JSON. Press **Run** for the visible cases, **Submit** to include hidden ones. Output is compared exactly (trailing whitespace ignored), and `JSON.stringify` prints no spaces.

## Day by day

- Day 15 (4 multiple-choice snippets): hoisting of `var` and function declarations, the temporal dead zone, `var` vs `let` in loop closures, and `const` mutation. Each snippet was executed to confirm its answer. Write your answer before reading the options; as a stretch, invent 6 more snippets of your own and run them to reach the plan's 10.
- Day 16 (3 exercises): `makeCounter` (private state, independent instances), `once` (first result cached even when falsy) and `memoize` (keyed by the full argument list). A harness drives each from JSON and checks call counts and results.
- Day 17 (2 exercises + 1 snippet): `Function.prototype.myBind` (partial application and `new` support) and `myCall` (null context, boxing, no leftover keys). The arrow-vs-normal `this` snippet is multiple choice. Done when you can explain in one sentence why a detached method loses `this` and an arrow does not.
- Day 18 (1 exercise + 2 snippets): one JSON-reported comparison of the same Animal/Dog hierarchy built with prototypes and with `class`; it checks `speak`/`describe` output, `instanceof`, own keys, that methods are not own properties, and the restored `constructor`. Snippets cover method enumerability and the `extends` prototype chain.
- Day 19 (2 exercises): `myMap`/`myFilter`/`myReduce` on `Array.prototype` (index argument, `thisArg`, initial-value rules, the empty-array `TypeError`) and `groupBy` with a function or property-name key.
- Day 20 (3 exercises): `deepClone` (verified by mutating the clone), `deepEqual` (key order, array vs object, `null`) and `flatten` to dot-keys with empty containers kept as leaves.
- Day 21: revision. Redo Days 15-20 from blank files, then solve `curry` (closures plus `apply`, partials reusable) and the two mixed snippets on spread copies and arrow `this`. Done when you finish every checked exercise in these two weeks without opening an earlier solution.

Use Run to check the visible cases, then Submit to include hidden cases in your score.
