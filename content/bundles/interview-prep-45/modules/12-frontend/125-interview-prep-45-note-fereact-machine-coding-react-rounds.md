---
kind: lesson
stable_key: interview-prep-45/note-fereact-machine-coding-react-rounds
course: interview-prep-45
section: frontend
section_title: Frontend
section_position: 12
title: 'Notes: React Machine Coding: Timer, Box Sequence, Data Table and Quiz'
position: 125
estimated_minutes: 30
source:
  - knowledge/frontend/react/08-interview-prep.md
  - knowledge/frontend/react/03-hooks.md
  - knowledge/frontend/react/react-ecosystem.md
---

Rapid Recall and Mock Frontend Rounds works through an autocomplete and a todo app. Machine Coding: Poll Widget and Star Rating covers component-design prompts, and React Custom Hooks and Composition Patterns builds `useDebounce`, `useFetch` and `useLocalStorage`. This lesson adds four more prompts that are common in 45 to 60 minute React rounds: a start/stop timer, a sequence of boxes that fill and then empty in click order, a fetched data table with debounced search, delete and reset, and a quiz with progress indicators. Each one tests a different piece of timer or state discipline. The lesson closes with server-side pagination math, a UX gotcha for filtered lists, and two hooks that often get asked for mid-round.

## What all four rounds check

- **Timers are cleaned up.** Every `setInterval` or `setTimeout` needs a clear in an effect cleanup, so nothing fires after unmount or after the feature stops.
- **Derived values are derived.** Filtered rows, a circle's colour and a "visible" list are computed during render, not stored in their own state that can drift out of sync.
- **Updates use the previous value.** `setX(prev => ...)` inside timers, because the callback closes over the render it was created in.
- **Loading, error and empty states exist.** Interviewers notice when only the happy path renders.

## Round 1: a start/stop timer

**Prompt:** a counter starts at 0. One button toggles Start and Stop, and it ticks +1 per second while running. Reset sets it back to 0. Pressing Start again continues from the paused value.

Let a `running` flag drive an effect. The effect owns the interval, so stopping, resetting and unmounting all clean up through the same path:

```jsx
import { useEffect, useState } from "react";

export default function Timer() {
  const [seconds, setSeconds] = useState(0);
  const [running, setRunning] = useState(false);

  useEffect(() => {
    if (!running) return;
    const id = setInterval(() => setSeconds((s) => s + 1), 1000);
    return () => clearInterval(id); // runs on stop, and on unmount
  }, [running]);

  const reset = () => {
    setRunning(false);
    setSeconds(0);
  };

  return (
    <div>
      <p aria-live="polite">{seconds}s</p>
      <button onClick={() => setRunning((r) => !r)}>{running ? "Stop" : "Start"}</button>
      <button onClick={reset}>Reset</button>
    </div>
  );
}
```

`setSeconds(seconds + 1)` here would hit the stale-closure bug covered in React Custom Hooks and Composition Patterns. The mistake specific to this prompt is starting a new interval in the click handler with no clear, which stacks intervals on every Start until the counter races. Keeping the interval inside an effect keyed on `running` makes that impossible.

**Follow-up: "the timer drifts."** `setInterval(fn, 1000)` only promises *at least* 1000 ms, and background tabs throttle timers to a second or more. For a stopwatch that must be accurate, store when it started and compute the elapsed time from the clock on each tick:

```jsx
const startRef = useRef(0);       // Date.now() minus the time already elapsed
const [elapsed, setElapsed] = useState(0);

useEffect(() => {
  if (!running) return;
  startRef.current = Date.now() - elapsed;
  const id = setInterval(() => setElapsed(Date.now() - startRef.current), 250);
  return () => clearInterval(id);
}, [running]); // eslint-disable-line react-hooks/exhaustive-deps -- elapsed is read only on start
// display Math.floor(elapsed / 1000)
```

The interval now only triggers a redraw. A late tick can no longer lose time.

## Round 2: boxes that fill, then empty in click order

**Prompt:** seven boxes form a "C" shape. Clicking a box turns it green. Once all seven are green, they turn back to yellow one at a time, one second apart, in the order they were clicked. Clicks are ignored while they are emptying.

Draw the shape from a grid mask, so the layout is data rather than hand-placed markup. One `order` array is the only state you need. A box is green exactly when its index is in `order`:

```jsx
import { useEffect, useState } from "react";

const SHAPE = [
  [1, 1, 1],
  [1, 0, 0],
  [1, 1, 1],
];
const CELLS = SHAPE.flat();
const TOTAL = CELLS.filter(Boolean).length; // 7

export default function BoxSequence() {
  const [order, setOrder] = useState([]);       // indices, in click order
  const [unwinding, setUnwinding] = useState(false);

  const handleClick = (i) => {
    if (unwinding || order.includes(i)) return;
    const next = [...order, i];
    setOrder(next);
    if (next.length === TOTAL) setUnwinding(true);
  };

  useEffect(() => {
    if (!unwinding) return;
    if (order.length === 0) {
      setUnwinding(false);
      return;
    }
    // remove the earliest click; first in, first out
    const id = setTimeout(() => setOrder((o) => o.slice(1)), 1000);
    return () => clearTimeout(id);
  }, [unwinding, order]);

  return (
    <div style={{ display: "grid", gridTemplateColumns: "repeat(3, 60px)", gap: 8 }}>
      {CELLS.map((isBox, i) =>
        isBox ? (
          <button
            key={i}
            aria-label={`Box ${i + 1}`}
            aria-pressed={order.includes(i)}
            disabled={unwinding}
            onClick={() => handleClick(i)}
            style={{ height: 60, background: order.includes(i) ? "green" : "gold" }}
          />
        ) : (
          <span key={i} />
        )
      )}
    </div>
  );
}
```

Why this shape works:

- Each removal changes `order`, which re-runs the effect and schedules the next one. That gives exactly one pending timeout at a time, and unmounting clears it.
- "In the order they were clicked" means first in, first out, so `slice(1)`. If the interviewer flips it to "reverse order", change it to `slice(0, -1)`. Nothing else moves.
- An alternative is one `setInterval` that pops until the array is empty. It works, but you then have to clear it from inside its own callback, which is easy to get wrong.

## Round 3: a fetched table with debounced search, delete and reset

**Prompt:** fetch a list of `{ year, population }` records and show them in a table. Add a search box that filters by year or population (debounced), a Delete button on each row, and a Reset button that restores the data as it was first loaded.

The key design decision is what to store. Keep two lists: `original` (what the API returned) and `rows` (after deletions). The search result is *derived* from `rows` and the debounced query. If you store filtered rows in their own state instead, deleting while a filter is active, or clearing the filter, will put back rows the user already deleted.

```jsx
import { useEffect, useMemo, useState } from "react";
import useDebounce from "./useDebounce"; // value-debounce hook from the custom hooks lesson

export default function PopulationTable({ url }) {
  const [original, setOriginal] = useState([]);
  const [rows, setRows] = useState([]);
  const [status, setStatus] = useState("loading"); // loading | ready | error
  const [query, setQuery] = useState("");
  const debouncedQuery = useDebounce(query, 300);

  useEffect(() => {
    const controller = new AbortController();
    fetch(url, { signal: controller.signal })
      .then((res) => {
        if (!res.ok) throw new Error(`HTTP ${res.status}`);
        return res.json();
      })
      .then((json) => {
        const data = json.data.map((d) => ({ id: String(d.year), year: d.year, population: d.population }));
        setOriginal(data);
        setRows(data);
        setStatus("ready");
      })
      .catch((err) => {
        if (err.name !== "AbortError") setStatus("error");
      });
    return () => controller.abort();
  }, [url]);

  const visible = useMemo(() => {
    const q = debouncedQuery.trim();
    if (!q) return rows;
    return rows.filter((r) => String(r.year).includes(q) || String(r.population).includes(q));
  }, [rows, debouncedQuery]);

  const remove = (id) => setRows((prev) => prev.filter((r) => r.id !== id));
  const reset = () => {
    setRows(original);
    setQuery("");
  };

  if (status === "loading") return <p>Loading…</p>;
  if (status === "error") return <p role="alert">Could not load data.</p>;

  return (
    <>
      <input
        type="search"
        aria-label="Search by year or population"
        value={query}
        onChange={(e) => setQuery(e.target.value)}
      />
      <button onClick={reset}>Reset</button>
      <table>
        <thead>
          <tr><th scope="col">Year</th><th scope="col">Population</th><th scope="col"><span className="sr-only">Actions</span></th></tr>
        </thead>
        <tbody>
          {visible.length === 0 ? (
            <tr><td colSpan={3}>No matching rows</td></tr>
          ) : (
            visible.map((r) => (
              <tr key={r.id}>
                <td>{r.year}</td>
                <td>{r.population.toLocaleString()}</td>
                <td><button onClick={() => remove(r.id)} aria-label={`Delete ${r.year}`}>Delete</button></td>
              </tr>
            ))
          )}
        </tbody>
      </table>
    </>
  );
}
```

Points to say out loud:

- The input is controlled by `query`, so typing feels instant. Only the filtering waits for `debouncedQuery`.
- Keys come from the data (`year`), not the array index. With index keys, deleting row 2 would make React reuse row 2's DOM node for what used to be row 3.
- For thousands of rows, move filtering to the server or virtualize the table (see the Virtualization lesson).

## Server-side pagination: page and offset math

APIs often page with `offset` and `limit`, while table components think in 1-based page numbers. Convert in both directions:

```js
// page (1-based) -> offset for the API
const offset = (page - 1) * pageSize;

// offset from the API -> page for the table component
const page = Math.floor(offset / pageSize) + 1;

const totalPages = Math.ceil(totalCount / pageSize);
```

When the user changes the page size, go back to page 1 (offset 0). Otherwise an offset of 180 with a new page size of 50 lands in the middle of a page and the "current page" number becomes a fraction that gets floored. Keep `page` and `pageSize` in the URL search params so refresh and sharing preserve the view.

## Round 4: a quiz with progress circles

**Prompt:** load ten multiple-choice questions from a trivia API. Show one at a time with Previous and Next buttons. A row of progress circles shows each question's status: no colour for not visited, green for answered, red for visited and left unanswered.

```jsx
import { useEffect, useState } from "react";

const decode = (html) => {
  const el = document.createElement("textarea");
  el.innerHTML = html; // the API returns HTML entities such as &quot; and &#039;
  return el.value;
};

const shuffle = (arr) => {
  const a = [...arr];
  for (let i = a.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1));
    [a[i], a[j]] = [a[j], a[i]];
  }
  return a;
};

export default function Quiz({ url }) {
  const [questions, setQuestions] = useState([]);
  const [index, setIndex] = useState(0);
  const [answers, setAnswers] = useState({});            // question index -> chosen option
  const [visited, setVisited] = useState(() => new Set()); // indices the user has left
  const [error, setError] = useState(null);

  useEffect(() => {
    let ignore = false;
    fetch(url)
      .then((res) => res.json())
      .then((json) => {
        if (ignore) return;
        if (json.response_code !== 0) throw new Error(`API code ${json.response_code}`);
        setQuestions(
          json.results.map((q) => ({
            text: decode(q.question),
            correct: decode(q.correct_answer),
            // shuffle once, at load time; shuffling during render reorders options on every click
            options: shuffle([...q.incorrect_answers, q.correct_answer]).map(decode),
          }))
        );
      })
      .catch((e) => !ignore && setError(e.message));
    return () => { ignore = true; };
  }, [url]);

  const goTo = (next) => {
    if (next === index) return; // clicking the current dot is not "leaving" it
    setVisited((v) => new Set(v).add(index)); // mark the question we are leaving
    setIndex(next);
  };

  const statusOf = (i) =>
    answers[i] !== undefined ? "answered" : visited.has(i) ? "skipped" : "unvisited";

  if (error) return <p role="alert">Could not load questions: {error}</p>;
  if (questions.length === 0) return <p>Loading…</p>;

  const q = questions[index];
  return (
    <div>
      <ol className="progress" aria-label="Progress">
        {questions.map((_, i) => (
          <li key={i} className={`dot ${statusOf(i)} ${i === index ? "current" : ""}`}>
            <button onClick={() => goTo(i)} aria-label={`Question ${i + 1}, ${statusOf(i)}`} />
          </li>
        ))}
      </ol>

      <fieldset>
        <legend>{q.text}</legend>
        {q.options.map((opt) => (
          <label key={opt}>
            <input
              type="radio"
              name={`q-${index}`}
              checked={answers[index] === opt}
              onChange={() => setAnswers((a) => ({ ...a, [index]: opt }))}
            />
            {opt}
          </label>
        ))}
      </fieldset>

      <button disabled={index === 0} onClick={() => goTo(index - 1)}>Previous</button>
      <button disabled={index === questions.length - 1} onClick={() => goTo(index + 1)}>Next</button>
    </div>
  );
}
```

Points interviewers look for:

- **Status is derived.** It comes from `answers` and `visited`. There is no third "colours" array to keep in sync.
- **Mark visited on leave, not on arrival.** Otherwise the current question turns red the moment you open it.
- **Shuffle once.** Shuffling inside render reorders the options every time the user clicks one.
- **Decode entities.** Trivia APIs return `&quot;` and `&#039;`. Decoding through a detached `textarea` turns them into text without running any markup. Never render the raw string with `dangerouslySetInnerHTML`.
- **Strict Mode double fetch.** In development, React 18 mounts, unmounts and remounts components, so the effect runs twice and sends two requests. The `ignore` flag only stops the first response from setting state; it does not stop the request. Open Trivia DB allows one request per IP every 5 seconds, so the second request, the one whose result is kept, comes back with `response_code` 5 (rate limited) and the quiz shows an error in development only. Fixes: cache the request outside the component (a module-level promise, or a data library such as TanStack Query that dedupes it), or retry once after the limit. Showing the API's error code, instead of a blank screen, is what makes this diagnosable.
- Radio inputs inside a `fieldset` with a `legend` give keyboard and screen-reader support for free.

## A UX gotcha for filtered lists: the item that vanishes

In a todo list with All / Active / Completed filters (built in the Rapid Recall lesson), add a todo while the **Completed** filter is on. The new todo is active, so it fails the filter and seems to disappear. Users read that as "my item was not saved."

Don't silently hide it. After adding, check whether the new item passes the current filter. If it doesn't, show a toast such as "Added. It's hidden by the current filter." with a **Show** action that switches the filter (or opens the item), plus a dismiss button. Announce the toast with `aria-live="polite"`. The same applies to any filtered view where users create items: tables with saved filters, kanban columns, search results.

```jsx
const addTodo = (text) => {
  const todo = { id: crypto.randomUUID(), text, completed: false };
  setTodos((prev) => [...prev, todo]);
  if (!matchesFilter(todo, filter)) {
    showToast({
      message: "Added. It's hidden by the current filter.",
      action: { label: "Show", onClick: () => setFilter("all") },
    });
  }
};
```

## Two hooks you may be asked to write mid-round

**`useInView`**, built on `IntersectionObserver`, for lazy-loading a heavy widget or an infinite-scroll sentinel:

```jsx
function useInView({ root = null, rootMargin = "0px", threshold = 0.1 } = {}) {
  const ref = useRef(null);
  const [inView, setInView] = useState(false);

  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    const observer = new IntersectionObserver(([entry]) => setInView(entry.isIntersecting), {
      root, rootMargin, threshold,
    });
    observer.observe(el);
    return () => observer.disconnect();
  }, [root, rootMargin, threshold]); // primitives, not the options object

  return [ref, inView];
}

// const [ref, visible] = useInView();
// <div ref={ref}>{visible && <HeavyChart />}</div>
```

Destructure the options and list the primitives as dependencies. Callers almost always pass an inline object literal, and an object in the dependency array is a new reference every render, which would tear down and recreate the observer each time. (`threshold` can be an array; if you need that, memoize it in the caller.)

**A hardened `useLocalStorage`.** The version in the custom hooks lesson handles falsy values and lazy initialization. Production versions add three things:

```jsx
function useLocalStorage(key, initialValue) {
  const [value, setValue] = useState(() => {
    if (typeof window === "undefined") return initialValue; // SSR: no window on the server
    try {
      const stored = window.localStorage.getItem(key);
      return stored !== null ? JSON.parse(stored) : initialValue;
    } catch {
      return initialValue; // corrupted JSON, or storage blocked in private mode
    }
  });

  useEffect(() => {
    try {
      window.localStorage.setItem(key, JSON.stringify(value));
    } catch {
      /* quota exceeded or storage disabled: keep the in-memory value */
    }
  }, [key, value]);

  return [value, setValue]; // setValue keeps React's functional-update form
}
```

- **SSR safety:** `window` doesn't exist on the server, so the initializer must not touch it there. The guard above prevents the server crash but not a hydration mismatch: the server renders `initialValue`, while the first client render reads storage. In a server-rendered app (Next.js), start from `initialValue` on the client too and load the stored value in an effect after mount (or use `useSyncExternalStore` with a `getServerSnapshot`).
- **Bad data:** `JSON.parse` throws on a corrupted entry. Without the `try`, one bad value crashes the component on every load.
- **Writes can throw:** quota limits and some privacy modes make `setItem` throw.
- Returning React's own `setValue` (rather than a wrapper that computes the next value from a captured `value`) keeps `setValue(prev => ...)` correct when calls are batched.

```knowledge-check
{ "questions": [
    { "id": "ip45-fereact-mc-table-derived-q1", "type": "mcq",
      "prompt": "A table stores filteredRows in its own state and updates it whenever the search query changes. The user filters, deletes a row, then clears the search, and the deleted row comes back. What design fixes this?",
      "options": [
        {"id":"a","text":"Debounce the delete button"},
        {"id":"b","text":"Store only the source rows (after deletions) and derive the filtered list during render from rows plus the debounced query"},
        {"id":"c","text":"Use the array index as the row key"},
        {"id":"d","text":"Refetch the data after every delete"}
      ],
      "correct": "b",
      "explanation": "Two copies of the same data drift apart. When the visible list is derived from a single source, a deletion is reflected under every filter, including no filter." },
    { "id": "ip45-fereact-mc-quiz-visited-q1", "type": "mcq",
      "prompt": "In the quiz, progress circles are red for 'visited but unanswered'. A candidate adds the current index to visited every time a question is shown. What goes wrong?",
      "options": [
        {"id":"a","text":"Nothing, it is equivalent to marking on leave"},
        {"id":"b","text":"The question the user just opened turns red immediately, before they have had a chance to answer it; mark the index as visited when navigating away instead"},
        {"id":"c","text":"The answers object is reset"},
        {"id":"d","text":"React throws because a Set cannot be stored in state"}
      ],
      "correct": "b",
      "explanation": "'Visited and unanswered' only means something once the user has left the question. Marking on arrival colours the current question red the moment it renders." }
] }
```
