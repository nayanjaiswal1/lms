---
kind: lesson
stable_key: interview-prep-45/note-fe60-live-coding-userlist-combobox
course: interview-prep-45
section: frontend
section_title: Frontend
section_position: 12
title: 'Notes: Live Coding a Searchable Paginated List and an ARIA 1.2 Combobox'
position: 166
estimated_minutes: 30
source:
  - learning/interview-prep-60days/day45-frontend-mock.md
---


The Rapid Recall lesson's mock rounds include an autocomplete search and a todo app, and the machine-coding lesson lists the common prompts. This lesson adds a second full round: a searchable, paginated user list with a custom data hook. It shows the process that keeps a 45-minute round on track, uses a correct `AbortController` setup (a commonly broken detail), and covers the follow-ups interviewers ask about. It then improves the earlier autocomplete to the current ARIA 1.2 combobox pattern, with `useId`, click-outside handling, not reopening after a selection, and keeping the active option scrolled into view.

## The process interviewers grade

1. **Clarify for 2-3 minutes.** Is search done on the server or the client? What is the page size? Should the search be debounced? What should the empty, loading and error states look like? Should search and page go in the URL?
2. **Write the types first.** The data shape and the hook's return type. That lays out the design before any JSX exists.
3. **Build vertically.** Get one ugly but working path from fetch to render first, then add search, then pagination, then polish. A working simple version beats a half-finished fancy one.
4. **Handle the unhappy paths without being asked:** loading, error, empty, out-of-order responses, and a disabled Next button on the last page.
5. **Talk while you type,** and say what you're leaving out: "In production I'd use TanStack Query here; I'm writing it by hand to show the mechanics."

## Searchable paginated list

```tsx
import { useEffect, useState } from 'react';

interface User { id: number; name: string; email: string }
interface Page<T> { items: T[]; total: number }

interface UsersState {
  data: Page<User> | null;
  loading: boolean;
  error: string | null;
}

const PAGE_SIZE = 20;

function useUsers(search: string, page: number): UsersState {
  const [state, setState] = useState<UsersState>({ data: null, loading: true, error: null });

  useEffect(() => {
    // The controller is created inside the effect, so the cleanup aborts exactly this request.
    const controller = new AbortController();
    setState((s) => ({ ...s, loading: true, error: null })); // keep old data visible while loading

    const params = new URLSearchParams({ q: search, page: String(page), size: String(PAGE_SIZE) });
    fetch(`/api/users?${params}`, { signal: controller.signal })
      .then((res) => {
        if (!res.ok) throw new Error(`HTTP ${res.status}`);
        return res.json() as Promise<Page<User>>;
      })
      .then((data) => setState({ data, loading: false, error: null }))
      .catch((err: unknown) => {
        if (err instanceof DOMException && err.name === 'AbortError') return; // superseded, ignore
        setState((s) => ({ ...s, loading: false, error: err instanceof Error ? err.message : 'Request failed' }));
      });

    return () => controller.abort(); // a new search or page, or unmount, cancels the old request
  }, [search, page]);

  return state;
}

function useDebouncedValue<T>(value: T, ms: number): T {
  const [v, setV] = useState(value);
  useEffect(() => {
    const id = setTimeout(() => setV(value), ms);
    return () => clearTimeout(id);
  }, [value, ms]);
  return v;
}

export function UserList() {
  const [input, setInput] = useState('');
  const [page, setPage] = useState(1);
  const search = useDebouncedValue(input.trim(), 300);
  const { data, loading, error } = useUsers(search, page);

  // A new search starts again at page 1. Resetting in the change handler avoids
  // an extra render and an extra request for (new search, old page).
  const onSearchChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    setInput(e.target.value);
    setPage(1);
  };

  const totalPages = data ? Math.max(1, Math.ceil(data.total / PAGE_SIZE)) : 1;

  return (
    <section aria-labelledby="users-heading">
      <h2 id="users-heading">Users</h2>
      <label htmlFor="user-search">Search users</label>
      <input id="user-search" type="search" value={input} onChange={onSearchChange} />

      <p role="status" aria-live="polite">
        {loading ? 'Loading...' : data ? `${data.total} users found` : ''}
      </p>
      {error && <p role="alert">Could not load users: {error}</p>}

      {data && data.items.length === 0 && !loading && <p>No users match "{search}".</p>}
      <ul aria-busy={loading} style={{ opacity: loading ? 0.6 : 1 }}>
        {data?.items.map((u) => <li key={u.id}>{u.name} ({u.email})</li>)}
      </ul>

      <nav aria-label="Pagination">
        <button onClick={() => setPage((p) => p - 1)} disabled={page <= 1 || loading}>Previous</button>
        <span>Page {page} of {totalPages}</span>
        <button onClick={() => setPage((p) => p + 1)} disabled={page >= totalPages || loading}>Next</button>
      </nav>
    </section>
  );
}
```

### The AbortController bug to avoid

A version that is often written under pressure wraps the fetch in `useCallback(async () => { const controller = new AbortController(); ...; return () => controller.abort(); })` and calls it from the effect. An `async` function always returns a **Promise**, so the effect receives a Promise instead of a cleanup function. React ignores it (and warns), so nothing is ever aborted, and a slow response for "jo" can arrive after the one for "john" and overwrite it. The rule: create the controller **inside the effect** and abort it from the effect's **synchronous** cleanup. If you need `async/await`, declare an inner async function inside the effect and call it.

If the API can't be cancelled (a third-party SDK), fall back to the `ignore`/`cancelled` flag from React Hooks Internals: it doesn't stop the request, but it stops the stale result from being applied.

### Follow-ups and good answers

- **"Should the row's onClick be wrapped in useCallback?"** Only if the row is `React.memo`. A stable callback passed to a component that isn't memoized saves nothing, and the `useCallback` itself has a cost.
- **"Avoid refetching a page the user has already seen."** Keep a `Map` cache keyed by `${search}|${page}` that stores `{ data, fetchedAt }`, and serve from it while `Date.now() - fetchedAt < TTL`. Then point out that this is the start of a query library (deduplication, invalidation, background refresh), which is why you'd use TanStack Query in production.
- **"Make it shareable."** Store `q` and `page` in the URL (`useSearchParams`) instead of `useState`. Then refresh, the back button and links all work.
- **"10,000 results on one page?"** Virtualize the list, or keep server pagination. Never render all the rows.
- **"Accessibility?"** The `role="status"` live region announces result counts, `role="alert"` announces errors, the search input has a real label, the pagination is a labelled `nav`, and disabled buttons are real `disabled` attributes, not styling.

## Autocomplete, upgraded to the ARIA 1.2 combobox

The earlier mock autocomplete puts `role="combobox"` on a wrapping `div` and uses `aria-owns`. That's the older ARIA 1.1 pattern. In **ARIA 1.2**, the `<input>` itself is the combobox, and it points to the popup with `aria-controls`. Focus stays in the input the whole time, and `aria-activedescendant` tells assistive technology which option is highlighted.

```tsx
import { useEffect, useId, useRef, useState } from 'react';

interface Option { id: string; label: string }

export function Combobox({ fetchOptions, onSelect, label }: {
  fetchOptions: (q: string, signal: AbortSignal) => Promise<Option[]>;
  onSelect: (o: Option) => void;
  label: string;
}) {
  const baseId = useId();                    // unique per instance; no hardcoded ids
  const listId = `${baseId}-listbox`;
  const optionId = (i: number) => `${baseId}-opt-${i}`;

  const [query, setQuery] = useState('');
  const [options, setOptions] = useState<Option[]>([]);
  const [open, setOpen] = useState(false);
  const [active, setActive] = useState(-1);
  const rootRef = useRef<HTMLDivElement>(null);
  const listRef = useRef<HTMLUListElement>(null);
  const justSelected = useRef(false);

  // Debounced fetch with cancellation
  useEffect(() => {
    // Picking an option writes its label into the input. Don't search for it
    // again, or the list would reopen right after the user chose something.
    if (justSelected.current) { justSelected.current = false; return; }
    const q = query.trim();
    if (!q) { setOptions([]); setOpen(false); return; }
    const controller = new AbortController();
    const timer = setTimeout(() => {
      fetchOptions(q, controller.signal)
        .then((res) => { setOptions(res); setOpen(true); setActive(-1); })
        .catch((e) => { if (e.name !== 'AbortError') { setOptions([]); setOpen(false); } });
    }, 250);
    return () => { clearTimeout(timer); controller.abort(); };
  }, [query, fetchOptions]); // callers must pass a stable fetchOptions (module function or useCallback)

  // Close when the user clicks outside the component
  useEffect(() => {
    if (!open) return;
    const onPointerDown = (e: PointerEvent) => {
      if (!rootRef.current?.contains(e.target as Node)) setOpen(false);
    };
    document.addEventListener('pointerdown', onPointerDown);
    return () => document.removeEventListener('pointerdown', onPointerDown);
  }, [open]);

  // Keep the active option scrolled into view during keyboard navigation
  useEffect(() => {
    if (active < 0) return;
    listRef.current?.querySelector(`#${CSS.escape(optionId(active))}`)?.scrollIntoView({ block: 'nearest' });
  }, [active]); // eslint-disable-line react-hooks/exhaustive-deps

  const choose = (o: Option) => {
    justSelected.current = true;
    onSelect(o); setQuery(o.label); setOpen(false); setActive(-1);
  };

  const onKeyDown = (e: React.KeyboardEvent<HTMLInputElement>) => {
    if (e.key === 'ArrowDown') {
      e.preventDefault();
      if (!open && options.length) setOpen(true);
      setActive((i) => (options.length ? (i + 1) % options.length : -1));      // wraps around
    } else if (e.key === 'ArrowUp') {
      e.preventDefault();
      setActive((i) => (options.length ? (i <= 0 ? options.length - 1 : i - 1) : -1));
    } else if (e.key === 'Enter' && open && active >= 0) {
      e.preventDefault();
      choose(options[active]);
    } else if (e.key === 'Escape') {
      if (open) setOpen(false); else setQuery('');                             // second Escape clears
    }
  };

  return (
    <div ref={rootRef} className="combobox">
      <label htmlFor={`${baseId}-input`}>{label}</label>
      <input
        id={`${baseId}-input`}
        role="combobox"
        aria-expanded={open}
        aria-controls={listId}
        aria-autocomplete="list"
        aria-activedescendant={open && active >= 0 ? optionId(active) : undefined}
        value={query}
        onChange={(e) => setQuery(e.target.value)}
        onKeyDown={onKeyDown}
        autoComplete="off"
      />
      <ul id={listId} role="listbox" ref={listRef} hidden={!open}>
        {options.map((o, i) => (
          <li
            key={o.id}
            id={optionId(i)}
            role="option"
            aria-selected={i === active}
            // mousedown + preventDefault keeps focus in the input, so the input
            // doesn't blur (and close the list) before the click lands
            onMouseDown={(e) => e.preventDefault()}
            onClick={() => choose(o)}
            onMouseEnter={() => setActive(i)}
          >
            {o.label}
          </li>
        ))}
      </ul>
      <div role="status" aria-live="polite" className="visually-hidden">
        {open ? `${options.length} suggestions available` : ''}
      </div>
    </div>
  );
}
```

What changed compared with a first draft, and why:

- **`useId`** instead of `id="listbox"`: two comboboxes on one page would otherwise share ids, and `aria-controls` / `aria-activedescendant` would point at the wrong element. `useId` is also stable between server and client rendering.
- **`onMouseDown={e => e.preventDefault()}` plus `onClick`**: the click handler stays a normal click (it works with assistive technology that sends clicks), and blocking the default mousedown action stops the input from losing focus.
- **Click-outside on `pointerdown`** covers mouse, touch and pen. The listener is attached only while the list is open.
- **`scrollIntoView({ block: 'nearest' })`** keeps the highlighted option visible in a scrolling list without jumping the page.
- **The `justSelected` ref** stops the selected label from triggering a new search that reopens the list, a bug the first draft has too.
- **The live region** announces how many results there are, because a sighted user sees the list appear and a screen-reader user otherwise gets no signal.

```knowledge-check
{ "questions": [
    { "id": "ip45-fe60-live-abort-q1", "type": "mcq",
      "prompt": "useEffect(() => { load(); }, [q]) where `const load = useCallback(async () => { const c = new AbortController(); await fetch(url, { signal: c.signal }); return () => c.abort(); }, [q])`. Why are stale requests never cancelled?",
      "options": [
        {"id":"a","text":"useCallback stops AbortController from working"},
        {"id":"b","text":"The cleanup is returned from an async function (so it's wrapped in a Promise), and the effect doesn't even return it; React only runs a function returned synchronously from the effect"},
        {"id":"c","text":"fetch ignores the signal option"},
        {"id":"d","text":"The dependency array should be empty"}
      ],
      "correct": "b",
      "explanation": "An effect's cleanup must be a function returned synchronously by the effect. Create the controller inside the effect and return () => controller.abort() from it." },
    { "id": "ip45-fe60-live-combobox-q1", "type": "mcq",
      "prompt": "In the ARIA 1.2 combobox pattern, how does a screen reader know which suggestion is highlighted while focus stays in the text input?",
      "options": [
        {"id":"a","text":"Focus moves to each li as the user presses ArrowDown"},
        {"id":"b","text":"The input (role=combobox) has aria-activedescendant set to the id of the highlighted option, and that option has aria-selected=true"},
        {"id":"c","text":"The listbox has aria-live=assertive"},
        {"id":"d","text":"tabIndex=0 on every option"}
      ],
      "correct": "b",
      "explanation": "aria-activedescendant lets the focused input point at a descendant element by id, so assistive technology announces that option while typing focus stays in the input." }
] }
```
