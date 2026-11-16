---
kind: quiz
id_key: interview-prep-45/code-comeback/react-basics
course: interview-prep-45
section: code-comeback
section_title: 100-Day Code Comeback
section_position: 100
section_group: Personal practice
title: Code Comeback — React Basics
position: 6
estimated_minutes: 120
source:
- 100-Day Coding Comeback Plan (user supplied)
pass_percentage: 70
duration_minutes: 120
questions:
- id_key: d29-counter-state
  type: coding
  difficulty: beginner
  points: 2
  prompt: '**Day 29 — Counter, toggle and controlled input.** Read a JSON array of actions and print the final state as compact JSON `JSON.stringify({count,on,text})` (key order: count, on, text). Start with `{count:0,on:false,text:''''}`. Actions: `{"t":"inc"}` adds 1; `{"t":"dec"}` subtracts 1 but never goes below 0; `{"t":"reset"}` sets only `count` to 0; `{"t":"toggle"}` flips `on`; `{"t":"input","v":"..."}` is a controlled input whose value is truncated to its first 10 characters. This is the pure reducer behind the Day 29 counter/toggle/input components.'
  languages:
  - javascript
  starter_code:
    javascript: |
      const fs = require('fs');
      const input = JSON.parse(fs.readFileSync(0, 'utf8'));

      // Print JSON.stringify(state) after applying every action.
  test_cases:
  - stdin: '[{"t": "inc"}, {"t": "inc"}, {"t": "toggle"}, {"t": "dec"}]'
    expected: '{"count":1,"on":true,"text":""}'
    hidden: false
    weight: 1
  - stdin: '[{"t": "dec"}, {"t": "input", "v": "hello"}]'
    expected: '{"count":0,"on":false,"text":"hello"}'
    hidden: false
    weight: 1
  - stdin: '[{"t": "inc"}, {"t": "input", "v": "abcdefghijklmnop"}, {"t": "reset"}, {"t": "toggle"}, {"t": "toggle"}]'
    expected: '{"count":0,"on":false,"text":"abcdefghij"}'
    hidden: true
    weight: 1
  - stdin: '[]'
    expected: '{"count":0,"on":false,"text":""}'
    hidden: true
    weight: 1
  explanation: State changes are pure functions of (state, action); the 10-character cap shows why a controlled input keeps its value in state and not in the DOM.
- id_key: d29-batching
  type: mcq
  difficulty: intermediate
  points: 2
  prompt: Initial `count` is 0. A click handler runs `setCount(count + 1); setCount(c => c + 1); setCount(count + 1);`. After the single re-render, what is `count`?
  multiple: false
  options:
  - text: '1'
    correct: true
  - text: '2'
    correct: false
  - text: '3'
    correct: false
  - text: '0'
    correct: false
  explanation: 'All updates are queued against the same render snapshot. The queue is: set to 1, then updater gives 2, then set to `count + 1` where `count` is still 0, so the final value is 1. Use updater functions throughout when each update depends on the previous one.'
- id_key: d30-stopwatch
  type: coding
  difficulty: intermediate
  points: 3
  prompt: '**Day 30 — Stopwatch with injected clock.** Model the stopwatch as a function of events with an injected timestamp instead of `Date.now()`. Input is a JSON array of events: `{"t":"start","at":ms}`, `{"t":"stop","at":ms}`, `{"t":"reset","at":ms}` and `{"t":"read","at":ms}`. `start` while running and `stop` while stopped are ignored. Elapsed time accumulates across start/stop pairs; `reset` stops the watch and clears elapsed time. For every `read` event, record the elapsed milliseconds at that moment (including the current running segment). Print the recorded numbers as `JSON.stringify` (no spaces).'
  languages:
  - javascript
  starter_code:
    javascript: |
      const fs = require('fs');
      const input = JSON.parse(fs.readFileSync(0, 'utf8'));

      // Print JSON.stringify(array of elapsed values, one per read event).
  test_cases:
  - stdin: '[{"t": "start", "at": 1000}, {"t": "read", "at": 1500}, {"t": "stop", "at": 2000}, {"t": "read", "at": 9000}]'
    expected: '[500,1000]'
    hidden: false
    weight: 1
  - stdin: '[{"t": "start", "at": 0}, {"t": "stop", "at": 300}, {"t": "start", "at": 1000}, {"t": "read", "at": 1200}, {"t": "reset", "at": 1300}, {"t": "read", "at": 2000}]'
    expected: '[500,0]'
    hidden: false
    weight: 1
  - stdin: '[{"t": "start", "at": 10}, {"t": "start", "at": 500}, {"t": "stop", "at": 600}, {"t": "stop", "at": 900}, {"t": "read", "at": 1000}]'
    expected: '[590]'
    hidden: true
    weight: 1
  - stdin: '[{"t": "read", "at": 5}]'
    expected: '[0]'
    hidden: true
    weight: 1
  explanation: Deriving elapsed time from timestamps, never from counting ticks, is what keeps a stopwatch correct when intervals drift or a tab is throttled.
- id_key: d30-effect-log
  type: coding
  difficulty: advanced
  points: 4
  prompt: '**Day 30 — Effect run/cleanup log.** Simulate how React runs one `useEffect`. Input is a JSON array with one entry per render: an array of dependency values, `null` for an effect with no dependency array, or the string `"unmount"` (last entry only). On the first render print `run`. On a later render the effect re-runs when the entry is `null`, or when the dependency array differs from the previous render''s (different length, or any element not `Object.is`-equal): that produces `cleanup` then `run`. Otherwise nothing is logged. `unmount` logs `cleanup`. Print the log as a JSON array of strings (no spaces).'
  languages:
  - javascript
  starter_code:
    javascript: |
      const fs = require('fs');
      const input = JSON.parse(fs.readFileSync(0, 'utf8'));

      // Print JSON.stringify(log).
  test_cases:
  - stdin: '[[1], [1], [2], "unmount"]'
    expected: '["run","cleanup","run","cleanup"]'
    hidden: false
    weight: 1
  - stdin: '[[], [], [], "unmount"]'
    expected: '["run","cleanup"]'
    hidden: false
    weight: 1
  - stdin: '[null, null, "unmount"]'
    expected: '["run","cleanup","run","cleanup"]'
    hidden: false
    weight: 1
  - stdin: '[[0],[-0],[0]]'
    expected: '["run","cleanup","run","cleanup","run"]'
    hidden: true
    weight: 1
  - stdin: '[[1, 2], [1], [1, 2]]'
    expected: '["run","cleanup","run","cleanup","run"]'
    hidden: true
    weight: 1
  explanation: The cleanup always belongs to the previous run, and runs immediately before the next one or at unmount; `[]` never changes so it cleans up only at unmount.
- id_key: d30-interval-strict
  type: mcq
  difficulty: advanced
  points: 2
  prompt: In development with `<StrictMode>`, a component mounts with `useEffect(() => { setInterval(tick, 1000); }, [])` and no cleanup. How many intervals are running after mount?
  multiple: false
  options:
  - text: '2: one of them leaked, because StrictMode ran the effect twice'
    correct: true
  - text: '1'
    correct: false
  - text: 0, StrictMode skips effects
    correct: false
  - text: It depends on how often the parent re-renders
    correct: false
  explanation: 'StrictMode mounts, unmounts and remounts to expose missing cleanups. The first interval was never cleared, so two tick. Fix: `const id = setInterval(...); return () => clearInterval(id);`.'
- id_key: d31-todo-reducer
  type: coding
  difficulty: intermediate
  points: 3
  prompt: '**Day 31 — Todo reducer with filter.** Implement the todo state behind Day 31. Input is `{"actions":[...]}`. Ids start at 1 and increase by one for each todo that is actually added. Actions: `{"t":"add","text":s}` (trim; ignore if empty, and an ignored add does not consume an id); `{"t":"toggle","id":n}` flips `done`; `{"t":"edit","id":n,"text":s}` replaces text with the trimmed value, ignored if empty; `{"t":"delete","id":n}`; `{"t":"filter","v":"all"|"active"|"done"}`. Unknown ids are ignored. The initial filter is `all`. Print `JSON.stringify({filter, visible, left})` where `visible` is the filtered list of `{id,text,done}` in insertion order and `left` is the number of not-done todos in the whole list.'
  languages:
  - javascript
  starter_code:
    javascript: |
      const fs = require('fs');
      const input = JSON.parse(fs.readFileSync(0, 'utf8'));

      // Print JSON.stringify({ filter, visible, left }).
  test_cases:
  - stdin: '{"actions": [{"t": "add", "text": "milk"}, {"t": "add", "text": "eggs"}, {"t": "toggle", "id": 1}, {"t": "filter", "v": "active"}]}'
    expected: '{"filter":"active","visible":[{"id":2,"text":"eggs","done":false}],"left":1}'
    hidden: false
    weight: 1
  - stdin: '{"actions": [{"t": "add", "text": "  a  "}, {"t": "add", "text": "   "}, {"t": "add", "text": "b"}, {"t": "edit", "id": 2, "text": " bee "}, {"t": "edit", "id": 1, "text": ""}]}'
    expected: '{"filter":"all","visible":[{"id":1,"text":"a","done":false},{"id":2,"text":"bee","done":false}],"left":2}'
    hidden: false
    weight: 1
  - stdin: '{"actions": [{"t": "add", "text": "x"}, {"t": "add", "text": "y"}, {"t": "toggle", "id": 2}, {"t": "delete", "id": 1}, {"t": "delete", "id": 99}, {"t": "filter", "v": "done"}]}'
    expected: '{"filter":"done","visible":[{"id":2,"text":"y","done":true}],"left":0}'
    hidden: true
    weight: 1
  - stdin: '{"actions": []}'
    expected: '{"filter":"all","visible":[],"left":0}'
    hidden: true
    weight: 1
  explanation: Always return new arrays/objects (map/filter) so React sees a change, and derive the visible list instead of storing it.
- id_key: d31-keys
  type: mcq
  difficulty: intermediate
  points: 2
  prompt: A todo list renders `todos.map((t, i) => <Row key={i} todo={t} />)` and each `Row` holds an uncontrolled `<input>` the user has typed into. The user deletes the first todo. What goes wrong?
  multiple: false
  options:
  - text: Remaining rows keep the DOM state of the row that previously sat at their index, so typed text appears on the wrong todo
    correct: true
  - text: React throws a duplicate-key error
    correct: false
  - text: Nothing, index keys are always safe
    correct: false
  - text: Every row remounts and loses its input
    correct: false
  explanation: Keys identify an element across renders. With index keys, deleting item 0 makes the old row-1 state belong to the new row-0. Use a stable id (`key={t.id}`).
- id_key: d32-signup-validate
  type: coding
  difficulty: intermediate
  points: 3
  prompt: '**Day 32 — Signup form validation.** Write the validation logic for the Day 32 signup form. Input: `{"values":{name,email,password,confirm},"touched":[field names],"submitted":bool}`. Rules, checked in this order, first failure wins per field: name (trimmed) empty -> `Name is required`, shorter than 2 -> `Name must be at least 2 characters`; email (trimmed) empty -> `Email is required`, not matching `/^[^@\s]+@[^@\s]+\.[^@\s]+$/` -> `Enter a valid email`; password empty -> `Password is required`, shorter than 8 or without a digit -> `Password must be 8+ characters with a digit`; confirm empty -> `Confirm password is required`, different from password -> `Passwords do not match`. Errors are only shown for touched fields, or for all fields when `submitted` is true. Print `JSON.stringify({errors, canSubmit})` where `errors` maps field to message (key order name, email, password, confirm; only shown errors) and `canSubmit` is true only when every field is valid, regardless of what is shown.'
  languages:
  - javascript
  starter_code:
    javascript: |
      const fs = require('fs');
      const input = JSON.parse(fs.readFileSync(0, 'utf8'));

      // Print JSON.stringify({ errors, canSubmit }).
  test_cases:
  - stdin: '{"values": {"name": "A", "email": "a@b", "password": "short", "confirm": "x"}, "touched": ["name", "email"], "submitted": false}'
    expected: '{"errors":{"name":"Name must be at least 2 characters","email":"Enter a valid email"},"canSubmit":false}'
    hidden: false
    weight: 1
  - stdin: '{"values": {"name": "Asha", "email": "asha@mail.com", "password": "abcdefg1", "confirm": "abcdefg1"}, "touched": [], "submitted": false}'
    expected: '{"errors":{},"canSubmit":true}'
    hidden: false
    weight: 1
  - stdin: '{"values": {"name": "", "email": "", "password": "", "confirm": ""}, "touched": [], "submitted": true}'
    expected: '{"errors":{"name":"Name is required","email":"Email is required","password":"Password is required","confirm":"Confirm password is required"},"canSubmit":false}'
    hidden: true
    weight: 1
  - stdin: '{"values": {"name": " Bo ", "email": " bo@x.io ", "password": "longpassword", "confirm": "longpassword"}, "touched": ["password", "confirm"], "submitted": false}'
    expected: '{"errors":{"password":"Password must be 8+ characters with a digit"},"canSubmit":false}'
    hidden: true
    weight: 1
  explanation: Keep validation as one pure function of the values; the component only decides which errors to show (touched/submitted) and disables submit from `canSubmit`.
- id_key: d32-controlled
  type: mcq
  difficulty: beginner
  points: 2
  prompt: What happens with `<input value={name} />` when no `onChange` handler is provided?
  multiple: false
  options:
  - text: 'The field is read-only: typing does nothing and React warns about it'
    correct: true
  - text: The field works normally and `name` updates
    correct: false
  - text: React copies the value into an uncontrolled input
    correct: false
  - text: It throws at render time
    correct: false
  explanation: A controlled input takes its value from state; without `onChange` nothing updates state, so the displayed value never changes. Use `defaultValue` for uncontrolled inputs.
- id_key: d33-fetch-machine
  type: coding
  difficulty: advanced
  points: 4
  prompt: '**Day 33 — Fetch state machine.** Model `useFetch` as a state machine. State starts as `{status:''idle'',data:null,error:null}`. Input is a JSON array of events: `{"t":"fetch","id":n}` sets status `loading`, clears data and error, and makes `n` the current request; `{"t":"resolve","id":n,"data":x}` sets status `success` and data only if `n` is the current request and the component is still mounted; `{"t":"reject","id":n,"error":msg}` sets status `error` and the error message under the same condition; `{"t":"unmount"}` marks the component unmounted (state unchanged, all later events ignored). Stale or post-unmount responses are ignored. Print `JSON.stringify({statuses, data, error})` where `statuses` is the status after each event.'
  languages:
  - javascript
  starter_code:
    javascript: |
      const fs = require('fs');
      const input = JSON.parse(fs.readFileSync(0, 'utf8'));

      // Print JSON.stringify({ statuses, data, error }).
  test_cases:
  - stdin: '[{"t": "fetch", "id": 1}, {"t": "resolve", "id": 1, "data": [1, 2]}]'
    expected: '{"statuses":["loading","success"],"data":[1,2],"error":null}'
    hidden: false
    weight: 1
  - stdin: '[{"t": "fetch", "id": 1}, {"t": "fetch", "id": 2}, {"t": "resolve", "id": 2, "data": "new"}, {"t": "resolve", "id": 1, "data": "old"}]'
    expected: '{"statuses":["loading","loading","success","success"],"data":"new","error":null}'
    hidden: false
    weight: 1
  - stdin: '[{"t": "fetch", "id": 1}, {"t": "unmount"}, {"t": "resolve", "id": 1, "data": "x"}]'
    expected: '{"statuses":["loading","loading","loading"],"data":null,"error":null}'
    hidden: true
    weight: 1
  - stdin: '[{"t": "fetch", "id": 1}, {"t": "reject", "id": 1, "error": "500"}, {"t": "fetch", "id": 2}, {"t": "reject", "id": 1, "error": "late"}]'
    expected: '{"statuses":["loading","error","loading","loading"],"data":null,"error":null}'
    hidden: true
    weight: 1
  explanation: Ignoring responses whose request id is not the latest (or after unmount) is what an AbortController plus a `cancelled` flag achieves in the real hook.
- id_key: d33-abort
  type: mcq
  difficulty: intermediate
  points: 2
  prompt: '`useFetch` calls `controller.abort()` in the effect cleanup. The aborted `fetch` rejects with an `AbortError`. What should the `catch` block do with it?'
  multiple: false
  options:
  - text: Set the error state so the user sees it
    correct: false
  - text: Ignore it, since it is an expected cancellation and not a failure to show
    correct: true
  - text: Retry the request
    correct: false
  - text: Re-throw it to the error boundary
    correct: false
  explanation: Abort is intentional (unmount or a newer request). Check `err.name === 'AbortError'` and return without touching state; only real failures reach the error UI.
- id_key: d34-debounce-timeline
  type: coding
  difficulty: advanced
  points: 4
  prompt: '**Day 34 — useDebounce as a timeline.** Model `useDebounce(value, delay)` with an injected clock. Input: `{"initial":v,"delay":ms,"events":[{"at":ms,"v":value}...],"end":ms}` with events sorted by time. The debounced value starts as `initial`. Every event restarts a timer of `delay` ms; the timer for an event fires at `at + delay` unless the next event arrives strictly before that moment (an event at exactly the fire time comes after the timer fired). A fire only counts if it happens at or before `end` and the value differs from the current debounced value. Print the debounced updates as `JSON.stringify` of `[[time, value], ...]`.'
  languages:
  - javascript
  starter_code:
    javascript: |
      const fs = require('fs');
      const input = JSON.parse(fs.readFileSync(0, 'utf8'));

      // Print JSON.stringify of [[time, value], ...].
  test_cases:
  - stdin: '{"initial": "", "delay": 300, "events": [{"at": 0, "v": "r"}, {"at": 100, "v": "re"}, {"at": 200, "v": "rea"}, {"at": 900, "v": "reac"}, {"at": 1000, "v": "react"}], "end": 3000}'
    expected: '[[500,"rea"],[1300,"react"]]'
    hidden: false
    weight: 1
  - stdin: '{"initial": "a", "delay": 500, "events": [{"at": 0, "v": "b"}, {"at": 500, "v": "c"}], "end": 1000}'
    expected: '[[500,"b"],[1000,"c"]]'
    hidden: false
    weight: 1
  - stdin: '{"initial": "x", "delay": 100, "events": [{"at": 0, "v": "y"}, {"at": 50, "v": "x"}], "end": 500}'
    expected: '[]'
    hidden: true
    weight: 1
  - stdin: '{"initial": "", "delay": 200, "events": [{"at": 0, "v": "q"}], "end": 150}'
    expected: '[]'
    hidden: true
    weight: 1
  explanation: Only the last event of a burst fires; skipping updates that equal the current value matches how setState bails out.
- id_key: d34-local-storage
  type: coding
  difficulty: intermediate
  points: 3
  prompt: '**Day 34 — useLocalStorage with injected storage.** Model `useLocalStorage(key, initial)` against a plain-object storage of strings. Input: `{"store":{...},"key":k,"initial":v,"updates":[...]}`. On mount the value is `JSON.parse(store[key])` when the key exists, falling back to `initial` when it is missing or the stored text is not valid JSON; mounting alone writes nothing. Each update is either a plain value (set it) or `{"inc":n}` (a functional update adding `n` to the previous numeric value). After every update the new value is written back as `JSON.stringify(value)`. Print `JSON.stringify({value, store})`.'
  languages:
  - javascript
  starter_code:
    javascript: |
      const fs = require('fs');
      const input = JSON.parse(fs.readFileSync(0, 'utf8'));

      // Print JSON.stringify({ value, store }).
  test_cases:
  - stdin: '{"store": {}, "key": "theme", "initial": "light", "updates": ["dark"]}'
    expected: '{"value":"dark","store":{"theme":"\"dark\""}}'
    hidden: false
    weight: 1
  - stdin: '{"store": {"count": "5"}, "key": "count", "initial": 0, "updates": [{"inc": 2}, {"inc": 3}]}'
    expected: '{"value":10,"store":{"count":"10"}}'
    hidden: false
    weight: 1
  - stdin: '{"store": {"n": "{oops"}, "key": "n", "initial": 1, "updates": []}'
    expected: '{"value":1,"store":{"n":"{oops"}}'
    hidden: true
    weight: 1
  - stdin: '{"store": {"a": "1", "b": "\"x\""}, "key": "b", "initial": "y", "updates": []}'
    expected: '{"value":"x","store":{"a":"1","b":"\"x\""}}'
    hidden: true
    weight: 1
  explanation: 'Wrap storage reads in try/catch: corrupted or hand-edited values must never crash the component. Injecting storage makes the hook testable without a browser.'
- id_key: d34-use-previous
  type: coding
  difficulty: intermediate
  points: 2
  prompt: '**Day 34 — usePrevious (distinct).** Implement the logic of a `usePrevious`-style hook that reports the last value that was different from the current one. Input is a JSON array of values, one per render. For each render output the previous distinct value, or `null` when the value has never changed yet. Example: `[1,1,2,2,3]` gives `[null,null,1,1,2]`. Compare with strict equality on JSON primitives. Print `JSON.stringify` of the result.'
  languages:
  - javascript
  starter_code:
    javascript: |
      const fs = require('fs');
      const input = JSON.parse(fs.readFileSync(0, 'utf8'));

      // Print JSON.stringify of the previous-distinct value for each render.
  test_cases:
  - stdin: '[1, 1, 2, 2, 3]'
    expected: '[null,null,1,1,2]'
    hidden: false
    weight: 1
  - stdin: '["a", "b", "a"]'
    expected: '[null,"a","b"]'
    hidden: false
    weight: 1
  - stdin: '[]'
    expected: '[]'
    hidden: true
    weight: 1
  - stdin: '[5]'
    expected: '[null]'
    hidden: true
    weight: 1
  explanation: A ref updated in an effect lags one render behind; tracking `[prev, current]` and only shifting on change gives the 'previous different value' that UIs usually want.
- id_key: d34-shared-hook
  type: mcq
  difficulty: beginner
  points: 2
  prompt: Two components both call the custom hook `useCounter()`. What is true about their state?
  multiple: false
  options:
  - text: They share one counter, like a singleton
    correct: false
  - text: Each call gets its own independent state; hooks share logic, not state
    correct: true
  - text: State is shared only if both components have the same parent
    correct: false
  - text: React throws, since a hook may only be used once
    correct: false
  explanation: A custom hook is just a function that calls built-in hooks. Every call creates new state and effects belonging to the calling component. Share state with context or a store, not by calling a hook twice.
- id_key: d35-polyfills
  type: coding
  difficulty: advanced
  points: 4
  prompt: '**Day 35 — Array polyfills: reduce and flat.** Week-5 revision with two JS polyfills. Define `Array.prototype.myReduce(cb, init)` that behaves like `reduce`: it uses `arguments.length` (not `init === undefined`) to decide whether an initial value was passed, uses the first element as the accumulator otherwise, calls `cb(acc, item, index, array)`, and throws a `TypeError` on an empty array with no initial value. Define `Array.prototype.myFlat(depth = 1)` that flattens nested arrays to that depth (`Infinity` allowed). Input: `{"nums":[...],"nested":[...],"depth":n|null}` where `null` means `Infinity`. Print `JSON.stringify({sum, max, flat})` where `sum = nums.myReduce((a,b)=>a+b, 0)`, `max = nums.myReduce((a,b)=>Math.max(a,b))` or the string `"TypeError"` when it throws, and `flat = nested.myFlat(depth)`.'
  languages:
  - javascript
  starter_code:
    javascript: |
      const fs = require('fs');
      const input = JSON.parse(fs.readFileSync(0, 'utf8'));

      // Define Array.prototype.myReduce and Array.prototype.myFlat, then print JSON.stringify({ sum, max, flat }).
  test_cases:
  - stdin: '{"nums": [3, 9, 4], "nested": [1, [2, [3, [4]]]], "depth": 1}'
    expected: '{"sum":16,"max":9,"flat":[1,2,[3,[4]]]}'
    hidden: false
    weight: 1
  - stdin: '{"nums": [], "nested": [[1], [2, [3]]], "depth": null}'
    expected: '{"sum":0,"max":"TypeError","flat":[1,2,3]}'
    hidden: false
    weight: 1
  - stdin: '{"nums": [7], "nested": [], "depth": 0}'
    expected: '{"sum":7,"max":7,"flat":[]}'
    hidden: true
    weight: 1
  - stdin: '{"nums": [1, 2, 3], "nested": [[[[1]]], 2], "depth": null}'
    expected: '{"sum":6,"max":3,"flat":[1,2]}'
    hidden: true
    weight: 1
  explanation: Checking `arguments.length` matters because `reduce(cb, undefined)` is a legal initial value. Recursing with `depth - 1` handles `Infinity` for free.
- id_key: d35-rules-of-hooks
  type: mcq
  difficulty: beginner
  points: 2
  prompt: Which snippet breaks the Rules of Hooks?
  multiple: false
  options:
  - text: '`const [a, setA] = useState(0);` at the top of a component'
    correct: false
  - text: '`const id = useId();` at the top of a custom hook named `useThing`'
    correct: false
  - text: '`if (user) { const [tab, setTab] = useState(0); }` inside a component'
    correct: true
  - text: Calling `useEffect` at the top level of a component, after an earlier `useState`
    correct: false
  explanation: Hooks must run in the same order on every render, so they cannot sit inside conditions, loops or nested functions. Put the condition inside the hook (or in the effect body) instead.
---

# Days 29–35: React Basics

Components, state, effects, lists, forms, data fetching and hooks. React cannot run in the judge, so each graded question extracts the pure logic (reducer, validator, state machine, timeline) and checks it with stdin and stdout. Build the matching UI locally as well.

- **Day 29 — JSX, props, state.** Counter, toggle and controlled input as a reducer; graded by exact JSON output. Build the three widgets with `useState`, no `useEffect`.
- **Day 30 — useEffect and cleanup.** Stopwatch tick logic and an effect-log simulator that replays mount, dependency changes and cleanup order; graded by output.
- **Day 31 — Lists, keys, conditional rendering.** Todo reducer (add, toggle, delete, filter); graded by output. Done when each row has a stable key and an empty state.
- **Day 32 — Forms and validation.** Signup validator; graded by output. Done when errors show after blur or submit, the submit button is disabled while invalid, and every input has a label.
- **Day 33 — Data fetching.** Loading, error and success state machine that ignores stale responses; graded by output. Done when the UI shows all three states and a retry button.
- **Day 34 — Custom hooks.** `useDebounce` timeline, `useLocalStorage` and `usePrevious` logic; graded by output.
- **Day 35 — Week-5 revision.** Re-implement `debounce`, `throttle` and friends from memory; graded by output. Re-read your notes on keys, effects and controlled inputs.

Not auto-checked: the in-browser versions. Definition of done for the Week-5 mini app (todo list with fetched initial items): loading and error states, keyed list, validated add form, persisted via a custom hook, no console warnings.
