---
kind: quiz
id_key: interview-prep-45/code-comeback/react-machine-coding
course: interview-prep-45
section: code-comeback
section_title: 100-Day Code Comeback
section_position: 100
section_group: Personal practice
title: Code Comeback — React Machine Coding
position: 7
estimated_minutes: 120
source:
- 100-Day Coding Comeback Plan (user supplied)
pass_percentage: 70
duration_minutes: 120
questions:
- id_key: d36-cart-reducer
  type: coding
  difficulty: intermediate
  points: 3
  prompt: '**Day 36 — Shopping cart reducer.** Implement the cart reducer that lives in context. Input is `{"actions":[...]}`. Prices are integer paise. Actions: `{"t":"add","id":s,"price":n,"qty":q}` (`qty` optional, default 1; adds a new line or increases an existing line''s qty, keeping the first price); `{"t":"remove","id":s}`; `{"t":"setQty","id":s,"qty":q}` sets the quantity, removing the line when `q <= 0`; unknown ids are ignored for remove/setQty; `{"t":"clear"}` empties the cart. Print `JSON.stringify({items,total,count})` where `items` is `[{id,qty,price}]` in insertion order, `total` is the sum of `price*qty` and `count` the sum of quantities.'
  languages:
  - javascript
  starter_code:
    javascript: |
      const fs = require('fs');
      const input = JSON.parse(fs.readFileSync(0, 'utf8'));

      // Print JSON.stringify({ items, total, count }).
  test_cases:
  - stdin: '{"actions": [{"t": "add", "id": "pen", "price": 1500}, {"t": "add", "id": "book", "price": 29900, "qty": 2}, {"t": "add", "id": "pen", "price": 9999}]}'
    expected: '{"items":[{"id":"pen","qty":2,"price":1500},{"id":"book","qty":2,"price":29900}],"total":62800,"count":4}'
    hidden: false
    weight: 1
  - stdin: '{"actions": [{"t": "add", "id": "a", "price": 100}, {"t": "setQty", "id": "a", "qty": 5}, {"t": "setQty", "id": "a", "qty": 0}, {"t": "setQty", "id": "zzz", "qty": 3}]}'
    expected: '{"items":[],"total":0,"count":0}'
    hidden: false
    weight: 1
  - stdin: '{"actions": [{"t": "add", "id": "a", "price": 100}, {"t": "add", "id": "b", "price": 250, "qty": 3}, {"t": "remove", "id": "a"}, {"t": "remove", "id": "nope"}]}'
    expected: '{"items":[{"id":"b","qty":3,"price":250}],"total":750,"count":3}'
    hidden: true
    weight: 1
  - stdin: '{"actions": [{"t": "add", "id": "a", "price": 100}, {"t": "clear"}]}'
    expected: '{"items":[],"total":0,"count":0}'
    hidden: true
    weight: 1
  explanation: A reducer keeps every transition in one testable place; Context only distributes `state` and `dispatch`. Money stays in integer paise so totals never drift.
- id_key: d36-context-value
  type: mcq
  difficulty: advanced
  points: 2
  prompt: A `CartProvider` renders `<CartContext.Provider value={{ state, dispatch }}>`, and its parent re-renders for an unrelated reason while `state` is unchanged. What happens to components that call `useContext(CartContext)`?
  multiple: false
  options:
  - text: They re-render, because the inline object is a new reference each render; memoising the value with `useMemo` prevents it
    correct: true
  - text: 'Nothing: context compares the object deeply'
    correct: false
  - text: Only components that read `state` re-render
    correct: false
  - text: They unmount and remount
    correct: false
  explanation: Context consumers re-render when the provider's `value` changes by `Object.is`. A fresh object literal always differs. Wrap it in `useMemo(() => ({ state, dispatch }), [state])`.
- id_key: d37-memo-deps
  type: coding
  difficulty: intermediate
  points: 3
  prompt: '**Day 37 — useMemo dependency simulator.** Simulate `useMemo`. Input is a JSON array with one dependency array per render. The computation runs on the first render and on any later render whose dependency array differs from the previous render''s: different length, or any element not `Object.is`-equal (so `NaN` equals `NaN` but `0` and `-0` differ). Print `JSON.stringify({computes, at})` where `computes` is how many times it ran and `at` is the list of zero-based render indexes where it ran.'
  languages:
  - javascript
  starter_code:
    javascript: |
      const fs = require('fs');
      const input = JSON.parse(fs.readFileSync(0, 'utf8'));

      // Print JSON.stringify({ computes, at }).
  test_cases:
  - stdin: '[[1, 2], [1, 2], [1, 3], [1, 3], [2, 3]]'
    expected: '{"computes":3,"at":[0,2,4]}'
    hidden: false
    weight: 1
  - stdin: '[[], [], []]'
    expected: '{"computes":1,"at":[0]}'
    hidden: false
    weight: 1
  - stdin: '[[0],[-0],[-0],[0]]'
    expected: '{"computes":3,"at":[0,1,3]}'
    hidden: true
    weight: 1
  - stdin: '[[1], [1, 2], [1, 2]]'
    expected: '{"computes":2,"at":[0,1]}'
    hidden: true
    weight: 1
  explanation: '`useMemo`/`useCallback` only compare dependencies shallowly with `Object.is`; a dependency that is a new object or array each render defeats them.'
- id_key: d37-memo-rerender
  type: coding
  difficulty: advanced
  points: 4
  prompt: '**Day 37 — React.memo re-render predictor.** Predict re-renders of a `React.memo` child. Input is a JSON array with the props the parent passes on each render. A prop value of the form `{"$ref":"name"}` stands for one stable reference (for example a `useCallback` result), identical across renders for the same name. Any other object or array is a new reference on every render (an inline literal). Primitives compare by value. The child re-renders on the first render, and afterwards when the props object has a different set of keys or any prop is not `Object.is`-equal to the previous render''s prop. Print `JSON.stringify` of a boolean array: did the child render at each parent render?'
  languages:
  - javascript
  starter_code:
    javascript: |
      const fs = require('fs');
      const input = JSON.parse(fs.readFileSync(0, 'utf8'));

      // Print JSON.stringify of one boolean per parent render.
  test_cases:
  - stdin: '[{"n": 1, "onClick": {"$ref": "h"}}, {"n": 1, "onClick": {"$ref": "h"}}, {"n": 2, "onClick": {"$ref": "h"}}]'
    expected: '[true,false,true]'
    hidden: false
    weight: 1
  - stdin: '[{"style": {"color": "red"}}, {"style": {"color": "red"}}]'
    expected: '[true,true]'
    hidden: false
    weight: 1
  - stdin: '[{"items": {"$ref": "list"}, "label": "a"}, {"items": {"$ref": "list"}, "label": "a"}, {"items": {"$ref": "other"}, "label": "a"}]'
    expected: '[true,false,true]'
    hidden: true
    weight: 1
  - stdin: '[{"a": 1}, {"a": 1, "b": 2}, {"a": 1, "b": 2}]'
    expected: '[true,true,false]'
    hidden: true
    weight: 1
  explanation: Inline objects and functions are new references every render, which silently defeats `memo`. Stabilise them with `useMemo`/`useCallback` or move them outside the component.
- id_key: d37-callback-memo
  type: mcq
  difficulty: intermediate
  points: 2
  prompt: '`Row` is wrapped in `React.memo`. The parent has a `count` state and renders `<Row onSelect={() => select(id)} />`. A button increments `count`. How many times does `Row` re-render per click?'
  multiple: false
  options:
  - text: 'Zero: `memo` blocks re-renders from the parent'
    correct: false
  - text: 'Once: the inline arrow is a new function each render, so the shallow prop comparison fails'
    correct: true
  - text: Only when `id` changes
    correct: false
  - text: 'Twice: once for the state update and once for the effect'
    correct: false
  explanation: A new function identity makes `onSelect` differ every render. Wrap it in `useCallback(() => select(id), [id])` to let `memo` skip the render.
- id_key: d37-when-not-memo
  type: mcq
  difficulty: intermediate
  points: 2
  prompt: 'Your notes on when NOT to memoise: which case is the best candidate to leave un-memoised?'
  multiple: false
  options:
  - text: A cheap component whose props change on nearly every parent render
    correct: true
  - text: A 5,000-row list whose rows rarely change
    correct: false
  - text: An expensive chart that receives the same data object for long periods
    correct: false
  - text: A component re-rendered often by an unrelated parent state
    correct: false
  explanation: Memoisation costs comparisons and memory. It pays off for expensive subtrees with stable props. If props change every render or the render is trivial, the comparison is pure overhead; measure with the Profiler first.
- id_key: d38-highlight-match
  type: coding
  difficulty: intermediate
  points: 3
  prompt: '**Day 38 — Highlight matching text.** Write the function that splits a suggestion for highlighting. Input: `{"text":s,"query":q}`. Find every non-overlapping, case-insensitive occurrence of `q` in `text` (scan left to right; do not use regular expressions so special characters in `q` are safe) and print `JSON.stringify` of an array of segments `{"text":...,"match":bool}` that, concatenated, reproduce `text` exactly (original casing). Segments alternate between non-matching and matching parts, and never include empty segments. An empty query gives one non-matching segment with the whole text; an empty text gives `[]`.'
  languages:
  - javascript
  starter_code:
    javascript: |
      const fs = require('fs');
      const input = JSON.parse(fs.readFileSync(0, 'utf8'));

      // Print JSON.stringify of [{ text, match }, ...].
  test_cases:
  - stdin: '{"text": "JavaScript", "query": "script"}'
    expected: '[{"text":"Java","match":false},{"text":"Script","match":true}]'
    hidden: false
    weight: 1
  - stdin: '{"text": "banana", "query": "an"}'
    expected: '[{"text":"b","match":false},{"text":"an","match":true},{"text":"an","match":true},{"text":"a","match":false}]'
    hidden: false
    weight: 1
  - stdin: '{"text": "a.b.c", "query": "."}'
    expected: '[{"text":"a","match":false},{"text":".","match":true},{"text":"b","match":false},{"text":".","match":true},{"text":"c","match":false}]'
    hidden: true
    weight: 1
  - stdin: '{"text": "", "query": "x"}'
    expected: '[]'
    hidden: true
    weight: 1
  - stdin: '{"text": "abc", "query": ""}'
    expected: '[{"text":"abc","match":false}]'
    hidden: true
    weight: 1
  - stdin: '{"text": "React", "query": "react"}'
    expected: '[{"text":"React","match":true}]'
    hidden: true
    weight: 1
  explanation: Returning segments (not an HTML string) lets React render `<mark>` safely with no `dangerouslySetInnerHTML`; avoiding regex dodges escaping bugs.
- id_key: d38-listbox-keys
  type: coding
  difficulty: advanced
  points: 4
  prompt: '**Day 38 — Autocomplete keyboard navigation.** Implement the keyboard reducer for the autocomplete listbox. Input: `{"items":[...strings],"keys":[...]}`. State starts closed with no active option (`index` -1) and no selection. Keys: `ArrowDown` — if closed, open and set index 0; if open, move to the next option, wrapping from the last to the first; `ArrowUp` — if closed, open and set index to the last option; if open, move up, wrapping from the first (or from no active option) to the last; `Enter` — if open with an active option, select it, close and reset index to -1, otherwise nothing; `Escape` — close and reset index to -1; `Type` — typing a character opens the list and resets index to -1. With no items, ArrowDown/ArrowUp do nothing. Print `JSON.stringify({index, open, selected})` where `selected` is the last chosen item or `null`.'
  languages:
  - javascript
  starter_code:
    javascript: |
      const fs = require('fs');
      const input = JSON.parse(fs.readFileSync(0, 'utf8'));

      // Print JSON.stringify({ index, open, selected }).
  test_cases:
  - stdin: '{"items": ["a", "b", "c"], "keys": ["ArrowDown", "ArrowDown", "Enter"]}'
    expected: '{"index":-1,"open":false,"selected":"b"}'
    hidden: false
    weight: 1
  - stdin: '{"items": ["a", "b", "c"], "keys": ["ArrowUp", "ArrowUp", "ArrowUp", "ArrowUp"]}'
    expected: '{"index":2,"open":true,"selected":null}'
    hidden: false
    weight: 1
  - stdin: '{"items": ["a", "b"], "keys": ["Type", "ArrowUp", "Escape", "Enter"]}'
    expected: '{"index":-1,"open":false,"selected":null}'
    hidden: true
    weight: 1
  - stdin: '{"items": [], "keys": ["ArrowDown", "Enter"]}'
    expected: '{"index":-1,"open":false,"selected":null}'
    hidden: true
    weight: 1
  - stdin: '{"items": ["x", "y"], "keys": ["ArrowDown", "ArrowDown", "ArrowDown", "Type", "Enter"]}'
    expected: '{"index":-1,"open":true,"selected":null}'
    hidden: true
    weight: 1
  explanation: Keeping the active index and open flag in a reducer makes wrap-around and Escape behaviour easy to test; the component only maps `onKeyDown` to these keys and sets `aria-activedescendant`.
- id_key: d38-debounce-throttle
  type: mcq
  difficulty: beginner
  points: 2
  prompt: For a search box that calls an API as the user types, which technique fits and why?
  multiple: false
  options:
  - text: 'Debounce: wait until typing pauses, then fire once with the latest text'
    correct: true
  - text: 'Throttle: fire at a fixed rate while typing so intermediate text is searched'
    correct: false
  - text: 'Neither: fire a request on every keystroke and let the server cope'
    correct: false
  - text: '`setTimeout` without clearing the previous timer'
    correct: false
  explanation: Debounce collapses a burst into one trailing call with the final value. Pair it with request cancellation or a latest-request check so a slow earlier response cannot overwrite a newer one.
- id_key: d39-paginate
  type: coding
  difficulty: intermediate
  points: 3
  prompt: '**Day 39 — Pagination window.** Compute the paginator for a table. Input: `{"total":items,"pageSize":n,"current":page}`. `totalPages = ceil(total / pageSize)`; clamp `current` into `1..totalPages` (when `totalPages` is 0 everything is 0 and `pages` is `[]`). `from` and `to` are the 1-based first and last item numbers on the page. `pages` lists the page numbers to render: when `totalPages <= 7` all pages; otherwise page 1, the last page and `current-1, current, current+1` (kept within range, sorted, unique), with the string `"..."` inserted wherever consecutive entries differ by more than 1. Print `JSON.stringify({totalPages, current, from, to, pages})`.'
  languages:
  - javascript
  starter_code:
    javascript: |
      const fs = require('fs');
      const input = JSON.parse(fs.readFileSync(0, 'utf8'));

      // Print JSON.stringify({ totalPages, current, from, to, pages }).
  test_cases:
  - stdin: '{"total": 95, "pageSize": 10, "current": 1}'
    expected: '{"totalPages":10,"current":1,"from":1,"to":10,"pages":[1,2,"...",10]}'
    hidden: false
    weight: 1
  - stdin: '{"total": 95, "pageSize": 10, "current": 5}'
    expected: '{"totalPages":10,"current":5,"from":41,"to":50,"pages":[1,"...",4,5,6,"...",10]}'
    hidden: false
    weight: 1
  - stdin: '{"total": 30, "pageSize": 10, "current": 9}'
    expected: '{"totalPages":3,"current":3,"from":21,"to":30,"pages":[1,2,3]}'
    hidden: false
    weight: 1
  - stdin: '{"total": 0, "pageSize": 10, "current": 1}'
    expected: '{"totalPages":0,"current":0,"from":0,"to":0,"pages":[]}'
    hidden: true
    weight: 1
  - stdin: '{"total": 200, "pageSize": 10, "current": 19}'
    expected: '{"totalPages":20,"current":19,"from":181,"to":190,"pages":[1,"...",18,19,20]}'
    hidden: true
    weight: 1
  - stdin: '{"total": 101, "pageSize": 10, "current": 0}'
    expected: '{"totalPages":11,"current":1,"from":1,"to":10,"pages":[1,2,"...",11]}'
    hidden: true
    weight: 1
  explanation: Keep paging math pure and clamp `current` so a stale URL (`?page=99`) cannot show an empty table.
- id_key: d39-infinite-merge
  type: coding
  difficulty: advanced
  points: 4
  prompt: '**Day 39 — Infinite scroll page merging.** Implement how the infinite list accumulates pages. Input: `{"pages":[{"page":n,"items":[{"id":x}...]}...]}` in the order responses arrive (they may arrive out of order or twice). A page number already loaded is ignored entirely. Otherwise its items are stored; an item whose id was already seen on any loaded page is dropped (first one wins). A loaded page with an empty `items` array means there is no more data. The final list is ordered by page number, then by position inside the page. Print `JSON.stringify({ids, nextPage, done})` where `ids` is the ordered id list, `nextPage` is the smallest page number >= 1 not loaded yet, and `done` is true if any loaded page was empty.'
  languages:
  - javascript
  starter_code:
    javascript: |
      const fs = require('fs');
      const input = JSON.parse(fs.readFileSync(0, 'utf8'));

      // Print JSON.stringify({ ids, nextPage, done }).
  test_cases:
  - stdin: '{"pages": [{"page": 1, "items": [{"id": 1}, {"id": 2}]}, {"page": 2, "items": [{"id": 3}, {"id": 4}]}]}'
    expected: '{"ids":[1,2,3,4],"nextPage":3,"done":false}'
    hidden: false
    weight: 1
  - stdin: '{"pages": [{"page": 2, "items": [{"id": 3}, {"id": 4}]}, {"page": 1, "items": [{"id": 1}, {"id": 4}]}, {"page": 2, "items": [{"id": 9}]}]}'
    expected: '{"ids":[1,3,4],"nextPage":3,"done":false}'
    hidden: false
    weight: 1
  - stdin: '{"pages": [{"page": 1, "items": [{"id": 1}]}, {"page": 2, "items": []}]}'
    expected: '{"ids":[1],"nextPage":3,"done":true}'
    hidden: true
    weight: 1
  - stdin: '{"pages": []}'
    expected: '{"ids":[],"nextPage":1,"done":false}'
    hidden: true
    weight: 1
  explanation: 'Late, duplicate or overlapping responses are normal with infinite scroll: key the cache by page number, dedupe by id, and guard the observer callback so one load runs at a time.'
- id_key: d39-intersection-observer
  type: mcq
  difficulty: intermediate
  points: 2
  prompt: An infinite list uses an `IntersectionObserver` on a sentinel `<div>` at the bottom. What belongs in the effect?
  multiple: false
  options:
  - text: Observe the sentinel and return a cleanup that calls `observer.disconnect()`; skip loading while a request is in flight or when there is no more data
    correct: true
  - text: Create a new observer on every render and never disconnect
    correct: false
  - text: Attach a `scroll` listener and compute `scrollTop` yourself without cleanup
    correct: false
  - text: Call `loadMore()` directly during render
    correct: false
  explanation: Observers hold references and keep firing; disconnect in cleanup. The callback also needs a loading/hasMore guard, otherwise the sentinel fires repeatedly and fetches the same page.
- id_key: d40-tabs-roving
  type: coding
  difficulty: intermediate
  points: 3
  prompt: '**Day 40 — Tabs with roving tabindex.** Implement keyboard behaviour for an accessible tab list with manual activation. Input: `{"count":n,"keys":[...]}`. Focus and selection both start on tab 0. `ArrowRight` moves focus to the next tab, wrapping from last to first; `ArrowLeft` moves to the previous, wrapping; `Home` focuses the first; `End` the last; `Enter` and `Space` select the focused tab (arrows alone only move focus). Roving tabindex: the focused tab has `tabIndex` 0, all others -1. Print `JSON.stringify({focus, selected, tabIndex})`.'
  languages:
  - javascript
  starter_code:
    javascript: |
      const fs = require('fs');
      const input = JSON.parse(fs.readFileSync(0, 'utf8'));

      // Print JSON.stringify({ focus, selected, tabIndex }).
  test_cases:
  - stdin: '{"count": 3, "keys": ["ArrowRight", "ArrowRight", "Enter"]}'
    expected: '{"focus":2,"selected":2,"tabIndex":[-1,-1,0]}'
    hidden: false
    weight: 1
  - stdin: '{"count": 4, "keys": ["ArrowLeft", "End", "ArrowRight", "Space"]}'
    expected: '{"focus":0,"selected":0,"tabIndex":[0,-1,-1,-1]}'
    hidden: false
    weight: 1
  - stdin: '{"count": 1, "keys": ["ArrowRight", "ArrowLeft", "Home", "End"]}'
    expected: '{"focus":0,"selected":0,"tabIndex":[0]}'
    hidden: true
    weight: 1
  - stdin: '{"count": 5, "keys": ["End", "Home", "ArrowLeft"]}'
    expected: '{"focus":4,"selected":0,"tabIndex":[-1,-1,-1,-1,0]}'
    hidden: true
    weight: 1
  explanation: Only one tab is in the page tab order; arrow keys move within the group, matching the WAI-ARIA tabs pattern.
- id_key: d40-accordion
  type: coding
  difficulty: beginner
  points: 2
  prompt: '**Day 40 — Accordion single and multi mode.** Model accordion open state. Input: `{"mode":"single"|"multi","count":n,"clicks":[indexes]}`. All panels start closed. Clicking a closed panel opens it; clicking an open panel closes it. In `single` mode opening a panel first closes any other open panel. Print `JSON.stringify` of the sorted array of open panel indexes.'
  languages:
  - javascript
  starter_code:
    javascript: |
      const fs = require('fs');
      const input = JSON.parse(fs.readFileSync(0, 'utf8'));

      // Print JSON.stringify of the sorted open indexes.
  test_cases:
  - stdin: '{"mode": "single", "count": 3, "clicks": [0, 1]}'
    expected: '[1]'
    hidden: false
    weight: 1
  - stdin: '{"mode": "multi", "count": 3, "clicks": [2, 0, 2]}'
    expected: '[0]'
    hidden: false
    weight: 1
  - stdin: '{"mode": "single", "count": 3, "clicks": [1, 1]}'
    expected: '[]'
    hidden: true
    weight: 1
  - stdin: '{"mode": "multi", "count": 2, "clicks": [5, -1, 1]}'
    expected: '[1]'
    hidden: true
    weight: 1
  explanation: A Set of open indexes works for both modes; single mode just clears it before adding.
- id_key: d40-star-rating
  type: coding
  difficulty: intermediate
  points: 3
  prompt: '**Day 40 — Star rating hover and keyboard.** Model a keyboard-accessible star rating. Input: `{"max":n,"events":[...]}`. State: `rating` (0..max, starts 0) and `hover` (null or a star number). Events: `{"t":"hover","i":k}` sets hover to k; `{"t":"leave"}` clears hover; `{"t":"click","i":k}` sets rating to k, but clicking the current rating clears it to 0 (and clears hover); `{"t":"key","k":name}` where `ArrowRight`/`ArrowUp` adds 1 (capped at max), `ArrowLeft`/`ArrowDown` subtracts 1 (floor 0), `Home` sets 0, `End` sets max. The number of filled stars to display is `hover` when it is not null, otherwise `rating`. Print `JSON.stringify({rating, hover, display})`.'
  languages:
  - javascript
  starter_code:
    javascript: |
      const fs = require('fs');
      const input = JSON.parse(fs.readFileSync(0, 'utf8'));

      // Print JSON.stringify({ rating, hover, display }).
  test_cases:
  - stdin: '{"max": 5, "events": [{"t": "hover", "i": 4}, {"t": "click", "i": 4}, {"t": "hover", "i": 2}]}'
    expected: '{"rating":4,"hover":2,"display":2}'
    hidden: false
    weight: 1
  - stdin: '{"max": 5, "events": [{"t": "click", "i": 3}, {"t": "click", "i": 3}]}'
    expected: '{"rating":0,"hover":null,"display":0}'
    hidden: false
    weight: 1
  - stdin: '{"max": 3, "events": [{"t": "key", "k": "End"}, {"t": "key", "k": "ArrowRight"}, {"t": "key", "k": "ArrowDown"}, {"t": "hover", "i": 1}, {"t": "leave"}]}'
    expected: '{"rating":2,"hover":null,"display":2}'
    hidden: true
    weight: 1
  - stdin: '{"max": 5, "events": [{"t": "key", "k": "ArrowLeft"}, {"t": "key", "k": "ArrowUp"}, {"t": "key", "k": "Home"}]}'
    expected: '{"rating":0,"hover":null,"display":0}'
    hidden: true
    weight: 1
  explanation: Separating committed `rating` from transient `hover` keeps preview behaviour out of the saved value; keyboard handlers reuse the same setter as clicks.
- id_key: d40-modal-focus
  type: coding
  difficulty: intermediate
  points: 3
  prompt: '**Day 40 — Modal focus trap.** Model keyboard focus inside a modal dialog that has `n` focusable elements (n >= 1). When the modal opens focus is on element 0. `Tab` moves to the next focusable element, wrapping from the last to the first; `Shift+Tab` moves to the previous, wrapping from the first to the last; `Escape` closes the modal and returns focus to the element that opened it. After the modal closes every later key is ignored. Input: `{"count":n,"keys":[...]}`. Print `JSON.stringify({open, focus})` where `focus` is the element index while open, or the string `"trigger"` once closed.'
  languages:
  - javascript
  starter_code:
    javascript: |
      const fs = require('fs');
      const input = JSON.parse(fs.readFileSync(0, 'utf8'));

      // Print JSON.stringify({ open, focus }).
  test_cases:
  - stdin: '{"count": 3, "keys": ["Tab", "Tab", "Tab"]}'
    expected: '{"open":true,"focus":0}'
    hidden: false
    weight: 1
  - stdin: '{"count": 3, "keys": ["Shift+Tab"]}'
    expected: '{"open":true,"focus":2}'
    hidden: false
    weight: 1
  - stdin: '{"count": 2, "keys": ["Tab", "Escape", "Tab"]}'
    expected: '{"open":false,"focus":"trigger"}'
    hidden: true
    weight: 1
  - stdin: '{"count": 1, "keys": ["Tab", "Shift+Tab"]}'
    expected: '{"open":true,"focus":0}'
    hidden: true
    weight: 1
  explanation: A real modal also sets `role="dialog"`, `aria-modal`, locks background scroll and restores focus; the wrap-around index math is the testable part.
- id_key: d40-modal-a11y
  type: mcq
  difficulty: intermediate
  points: 2
  prompt: Which set of behaviours makes a modal dialog accessible?
  multiple: false
  options:
  - text: Move focus into the dialog on open, trap Tab inside, close on Escape, and return focus to the trigger on close
    correct: true
  - text: 'Show it with `display: block` and leave focus on the page behind it'
    correct: false
  - text: Close it only by clicking the backdrop
    correct: false
  - text: Give the backdrop `tabIndex={0}` so keyboard users can reach it
    correct: false
  explanation: 'Focus management is the heart of an accessible modal: screen reader and keyboard users must land inside it, stay inside it, and come back to where they were.'
- id_key: d41-folder-tree
  type: coding
  difficulty: advanced
  points: 4
  prompt: '**Day 41 — Nested folder tree add/delete/render.** Implement the recursive file explorer logic. Input: `{"tree":{"name":s,"children":[...]},"ops":[...]}`. A path is the folder names from below the root joined with `/` (empty string = the root). `{"op":"add","path":p,"name":n}` appends a new empty folder `n` as the last child of the folder at `p`; ignored if `p` does not exist or a sibling is already named `n`. `{"op":"delete","path":p}` removes the folder at `p` with its whole subtree; ignored if it does not exist or `p` is empty (the root cannot be deleted). Do not mutate shared nodes in place unnecessarily is fine, but the result must be correct. After all operations print the tree as indented text, one folder per line, two spaces of indentation per depth, each name followed by `/`, children in order (for example `root/` then `  src/`).'
  languages:
  - javascript
  starter_code:
    javascript: |
      const fs = require('fs');
      const input = JSON.parse(fs.readFileSync(0, 'utf8'));

      // Print the indented tree text.
  test_cases:
  - stdin: '{"tree": {"name": "root", "children": []}, "ops": [{"op": "add", "path": "", "name": "src"}, {"op": "add", "path": "src", "name": "ui"}, {"op": "add", "path": "", "name": "docs"}]}'
    expected: "root/\n  src/\n    ui/\n  docs/"
    hidden: false
    weight: 1
  - stdin: '{"tree": {"name": "root", "children": [{"name": "a", "children": [{"name": "b", "children": []}]}, {"name": "c", "children": []}]}, "ops": [{"op": "delete", "path": "a/b"}, {"op": "delete", "path": "c"}]}'
    expected: "root/\n  a/"
    hidden: false
    weight: 1
  - stdin: '{"tree": {"name": "r", "children": [{"name": "a", "children": []}]}, "ops": [{"op": "add", "path": "", "name": "a"}, {"op": "add", "path": "x/y", "name": "z"}, {"op": "delete", "path": ""}, {"op": "delete", "path": "q"}]}'
    expected: "r/\n  a/"
    hidden: true
    weight: 1
  - stdin: '{"tree": {"name": "r", "children": [{"name": "a", "children": [{"name": "b", "children": [{"name": "c", "children": []}]}]}]}, "ops": [{"op": "add", "path": "a/b/c", "name": "d"}]}'
    expected: "r/\n  a/\n    b/\n      c/\n        d/"
    hidden: true
    weight: 1
  explanation: 'Recursion is the natural fit: render a node, then render its children at depth + 1. In React each node is a component that renders `children.map(...)` keyed by a stable id.'
- id_key: d41-comment-thread
  type: coding
  difficulty: intermediate
  points: 3
  prompt: '**Day 41 — Nested comment thread stats.** Compute the numbers behind a collapsible comment thread. Input: `{"comments":[{"id":n,"replies":[...]}...],"collapsed":[ids]}`. Top-level comments have depth 1. A collapsed comment is itself visible but all of its descendants are hidden (and so are their own replies). Print `JSON.stringify({total, visible, maxDepth})` where `total` counts every comment, `visible` counts comments not hidden by a collapsed ancestor, and `maxDepth` is the deepest depth among all comments (0 for an empty thread).'
  languages:
  - javascript
  starter_code:
    javascript: |
      const fs = require('fs');
      const input = JSON.parse(fs.readFileSync(0, 'utf8'));

      // Print JSON.stringify({ total, visible, maxDepth }).
  test_cases:
  - stdin: '{"comments": [{"id": 1, "replies": [{"id": 2, "replies": []}, {"id": 3, "replies": [{"id": 4, "replies": []}]}]}, {"id": 5, "replies": []}], "collapsed": []}'
    expected: '{"total":5,"visible":5,"maxDepth":3}'
    hidden: false
    weight: 1
  - stdin: '{"comments": [{"id": 1, "replies": [{"id": 2, "replies": []}, {"id": 3, "replies": [{"id": 4, "replies": []}]}]}, {"id": 5, "replies": []}], "collapsed": [1]}'
    expected: '{"total":5,"visible":2,"maxDepth":3}'
    hidden: false
    weight: 1
  - stdin: '{"comments": [], "collapsed": []}'
    expected: '{"total":0,"visible":0,"maxDepth":0}'
    hidden: true
    weight: 1
  - stdin: '{"comments": [{"id": 1, "replies": [{"id": 2, "replies": [{"id": 3, "replies": []}]}]}], "collapsed": [2]}'
    expected: '{"total":3,"visible":2,"maxDepth":3}'
    hidden: true
    weight: 1
  explanation: Pass a `hidden` flag down the recursion so a collapsed node hides its whole subtree without a second traversal.
- id_key: d42-kanban-reducer
  type: coding
  difficulty: expert
  points: 5
  prompt: '**Day 42 — Kanban board reducer.** Week-6 timed build: the Kanban state. Input: `{"columns":{name:[ids...],...},"wip":{name:limit},"ops":[...]}` (`wip` may be empty). `{"op":"move","id":x,"to":col,"index":i}` removes card `x` from the column it is in and inserts it into column `col` at position `i` (clamped to `0..length` of the target after removal). A move to a *different* column is rejected when that column has a `wip` limit and is already at it; moving within the same column is never limited. `{"op":"reorder","col":c,"from":a,"to":b}` removes the card at index `a` and inserts it at index `b` (clamped); ignored when `a` is out of range (count it as rejected). Unknown card, unknown target column or unknown reorder column also count as rejected. Rejected operations leave the board unchanged. Print `JSON.stringify({columns, rejected})` with the column keys in their input order.'
  languages:
  - javascript
  starter_code:
    javascript: |
      const fs = require('fs');
      const input = JSON.parse(fs.readFileSync(0, 'utf8'));

      // Print JSON.stringify({ columns, rejected }).
  test_cases:
  - stdin: '{"columns": {"todo": ["a", "b", "c"], "doing": [], "done": []}, "wip": {}, "ops": [{"op": "move", "id": "b", "to": "doing", "index": 0}, {"op": "reorder", "col": "todo", "from": 0, "to": 1}]}'
    expected: '{"columns":{"todo":["c","a"],"doing":["b"],"done":[]},"rejected":0}'
    hidden: false
    weight: 1
  - stdin: '{"columns": {"todo": ["a", "b"], "doing": ["x"], "done": []}, "wip": {"doing": 1}, "ops": [{"op": "move", "id": "a", "to": "doing", "index": 0}, {"op": "move", "id": "x", "to": "doing", "index": 5}, {"op": "move", "id": "x", "to": "done", "index": 0}]}'
    expected: '{"columns":{"todo":["a","b"],"doing":[],"done":["x"]},"rejected":1}'
    hidden: false
    weight: 1
  - stdin: '{"columns": {"todo": ["a", "b", "c"], "doing": ["x", "y"], "done": []}, "wip": {"doing": 2}, "ops": [{"op": "move", "id": "ghost", "to": "done", "index": 0}, {"op": "move", "id": "a", "to": "nowhere", "index": 0}, {"op": "reorder", "col": "doing", "from": 9, "to": 0}, {"op": "reorder", "col": "doing", "from": 0, "to": 9}, {"op": "move", "id": "c", "to": "doing", "index": 0}]}'
    expected: '{"columns":{"todo":["a","b","c"],"doing":["y","x"],"done":[]},"rejected":4}'
    hidden: true
    weight: 1
  - stdin: '{"columns": {"a": ["1"], "b": ["2"]}, "wip": {}, "ops": [{"op": "move", "id": "1", "to": "b", "index": -3}]}'
    expected: '{"columns":{"a":[],"b":["1","2"]},"rejected":0}'
    hidden: true
    weight: 1
  explanation: 'Build the reducer first: it is the part with real rules (WIP limits, clamping, same-column vs cross-column). Drag and drop then only dispatches `move` with the drop index.'
- id_key: d42-timebox-order
  type: mcq
  difficulty: intermediate
  points: 2
  prompt: In a 90-minute machine-coding round for a Kanban board, which plan is strongest?
  multiple: false
  options:
  - text: State shape and a pure reducer for move/reorder first, then a static board, then drag and drop, then polish, leaving the final minutes to check keyboard use and edge cases
    correct: true
  - text: Style the columns and cards first so the board looks right
    correct: false
  - text: Add drag and drop with a library first, then figure out the state
    correct: false
  - text: Write every feature at once and test everything at the end
    correct: false
  explanation: Interviewers value a working core. A tested reducer gives a correct board even if drag and drop is rough, and you can demo progress at every stage.
---

# Days 36–42: React Machine Coding

Interview-style UI builds. The judge checks the logic that decides correctness; the UI is checked by the acceptance lists below.

- **Day 36 — useReducer and Context cart.** Cart reducer graded by output. Done when: add, remove, quantity stepper (0 removes), clear; totals in paise formatted as rupees only at display; the provider value is memoised so unrelated consumers do not re-render; cart survives reload.
- **Day 37 — Performance.** `useMemo` dependency simulator and `React.memo` re-render predictor, graded by output. Task: open the React Profiler on a 5,000-row list, record before and after, and fix it with `memo`, `useCallback` and stable props. Done when typing in an unrelated input no longer re-renders the rows.
- **Day 38 — Autocomplete.** Highlight splitter and keyboard reducer, graded by output. Done when: debounced input, stale responses ignored, loading and empty states, ArrowUp/ArrowDown with wrap, Enter selects, Escape closes, click selects, `role="combobox"` with `aria-activedescendant`, matches highlighted with `<mark>`.
- **Day 39 — Pagination and infinite scroll.** Paginator window and page merger, graded by output. Done when: table pagination shows ellipsis, disables prev/next at the ends, keeps page in the URL; infinite list uses an `IntersectionObserver` with disconnect on cleanup, no duplicate fetches, an end-of-list message.
- **Day 40 — UI widgets.** Tabs, accordion, star rating and modal focus logic, graded by output. Done when: tabs use roving tabindex with arrows, Home and End; accordion supports single and multi mode with `aria-expanded`; star rating works by hover, click and arrow keys; modal moves focus in, traps Tab, closes on Escape and backdrop click, and returns focus to its trigger.
- **Day 41 — Recursive UI.** Folder tree and comment-thread logic, graded by output. Done when: file explorer expands and collapses, adds and deletes folders, indents by depth; comment thread nests replies, collapses subtrees and shows a reply count.
- **Day 42 — Week-6 Kanban.** Board reducer graded by output. Timed build, 90 minutes. Done when: three columns, add card, move between columns and reorder by drag and drop, a keyboard alternative for moving a card, WIP limit on a column with a visible rejection message, state persisted, and the first 20 minutes spent on the reducer and its test.
