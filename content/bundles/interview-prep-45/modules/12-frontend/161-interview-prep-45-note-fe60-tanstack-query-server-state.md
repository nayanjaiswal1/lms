---
kind: lesson
stable_key: interview-prep-45/note-fe60-tanstack-query-server-state
course: interview-prep-45
section: frontend
section_title: Frontend
section_position: 12
title: 'Notes: Server State with TanStack Query'
position: 161
estimated_minutes: 25
source:
  - learning/interview-prep-60days/day39-state-management.md
  - learning/interview-prep-60days/day41-rest-day-react-review.md
  - learning/interview-prep-60days/day44-react-interview-qa.md
---

State Management settles local state, Context and Redux-style stores, and the Redux Toolkit notes show `createAsyncThunk` and selectors. Both say "server data belongs in a query library" without showing one. This lesson fills that gap. It covers the four kinds of state you name before picking a tool, how TanStack Query (formerly React Query) caches data, what `staleTime` and `gcTime` actually control, mutations with cache invalidation, an optimistic update that rolls back, and the pagination flash that comes up as a follow-up. It ends with the "architect the state for this dashboard" question.

## Name the kind of state first

Any state question gets a better answer if you start by sorting the data into four buckets. Each one has a different owner:

| Kind | Examples | Owner |
|---|---|---|
| Local UI state | an open modal, a field being typed in, an accordion | `useState` / `useReducer` in the component |
| Global client state | the cart draft, theme, a layout editor, a multi-step wizard | Context (if it rarely changes), Zustand or Redux Toolkit |
| Server state | products, orders, search results, the current user's profile | TanStack Query, RTK Query or SWR |
| URL state | `?q=shoes&page=2`, `/products/:id` | The router (`useSearchParams`, route params) |

Server state is the odd one out. Your app doesn't own it. Someone else can change it at any moment, so the copy in the browser is a *cache* that can go stale. It needs fetching, deduplication, retries, background refresh and invalidation. If you keep it in Redux, you end up writing `isLoading`, `error` and `lastFetched` fields in every slice and building that cache yourself.

URL state has one hard rule: don't copy it into a store. If `page` lives both in the URL and in Redux, the two drift apart and the back button breaks.

## The query cache in one picture

```tsx
import { useQuery } from '@tanstack/react-query';

interface Product { id: number; name: string; price: number }

async function fetchProducts(category: string): Promise<Product[]> {
  const res = await fetch(`/api/products?category=${encodeURIComponent(category)}`);
  if (!res.ok) throw new Error(`HTTP ${res.status}`); // fetch does not reject on 4xx/5xx
  return res.json();
}

export function useProducts(category: string) {
  return useQuery({
    queryKey: ['products', category], // every input to the fetch goes in the key
    queryFn: () => fetchProducts(category),
    staleTime: 5 * 60 * 1000,         // treat data as fresh for 5 minutes
  });
}

function ProductList({ category }: { category: string }) {
  const { data, isPending, isError, error } = useProducts(category);
  if (isPending) return <p>Loading...</p>;
  if (isError) return <p role="alert">{error.message}</p>;
  return <ul>{data.map((p) => <li key={p.id}>{p.name}</li>)}</ul>;
}
```

The **query key** is the cache key. Every component that calls `useProducts('shoes')` shares one cache entry, and if three of them mount at once, they share one network request (deduplication).

A cache entry moves through these states:

```text
no entry --fetch--> fresh --(staleTime passes)--> stale --(no observers for gcTime)--> removed

stale + a "trigger" (new mount, window refocus, network reconnect)
   -> return the cached data at once AND refetch in the background
   -> re-render when fresh data arrives
```

That second line is **stale-while-revalidate**: the user sees the cached list instantly, with no spinner, and it updates quietly.

## staleTime vs gcTime

These are the two settings people mix up in interviews:

| Setting | Question it answers | Default |
|---|---|---|
| `staleTime` | How long until cached data counts as old and may be refetched? | `0`: stale right away |
| `gcTime` (called `cacheTime` before v5) | How long does an entry with **no mounted observers** stay in memory before it is deleted? | 5 minutes |

With the defaults, every new mount or window refocus refetches in the background. That's a safe default, but it's noisy. Raise `staleTime` for data that rarely changes, such as a country list or feature flags. Keep it low for prices and stock levels. `gcTime` only matters after the last component using a key unmounts. It decides whether navigating back shows cached data at once or a spinner.

Other defaults worth knowing: failed queries retry 3 times with exponential backoff, `refetchOnWindowFocus` is `true`, and `refetchOnReconnect` is `true`.

## The query key must contain every input

This is the most common TanStack Query bug:

```tsx
// WRONG: userId is not in the key
useQuery({ queryKey: ['user'], queryFn: () => fetchUser(userId) });
// When userId changes from 1 to 2, the key is still ['user'], so React Query
// keeps serving user 1 from the cache. Wrong data, and no error.

// RIGHT: the key changes whenever the request changes
useQuery({ queryKey: ['user', userId], queryFn: () => fetchUser(userId) });
```

Treat the key the way you treat a `useEffect` dependency array. If the `queryFn` reads a value, that value goes in the key. Keys are hashed structurally, so `['products', { page: 2, sort: 'price' }]` is fine. Object key order doesn't matter, but array order does.

Keys are also hierarchical, which makes invalidation easy. `invalidateQueries({ queryKey: ['products'] })` matches `['products']`, `['products', 'shoes']` and `['products', { page: 2 }]`, because matching is by prefix.

## Mutations and invalidation

Writes go through `useMutation`. After a successful write, you tell the cache which data is now out of date:

```tsx
import { useMutation, useQueryClient } from '@tanstack/react-query';

function useCreateProduct() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (input: Omit<Product, 'id'>) =>
      fetch('/api/products', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(input),
      }).then((r) => {
        if (!r.ok) throw new Error(`HTTP ${r.status}`);
        return r.json() as Promise<Product>;
      }),
    onSuccess: () => {
      // Marks every products query stale; any that are on screen refetch now.
      queryClient.invalidateQueries({ queryKey: ['products'] });
    },
  });
}

// In a component:
// const create = useCreateProduct();
// create.mutate({ name, price }); then read create.isPending and create.error
```

Invalidation is the simple, always-correct choice: let the server send the truth again. If the mutation response already contains the new entity, you can write it straight into the cache with `queryClient.setQueryData(['product', created.id], created)` and save a round trip.

## Optimistic update with rollback

For a toggle or a like button, waiting for the server feels slow. The optimistic pattern updates the cache first, keeps a snapshot, and restores the snapshot if the request fails:

```tsx
interface Todo { id: string; title: string; done: boolean }

function useToggleTodo() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (todo: Todo) =>
      fetch(`/api/todos/${todo.id}`, {
        method: 'PATCH',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ done: !todo.done }),
      }).then((r) => { if (!r.ok) throw new Error(`HTTP ${r.status}`); }),

    onMutate: async (todo) => {
      // 1. Stop in-flight refetches so they can't overwrite the optimistic value.
      await queryClient.cancelQueries({ queryKey: ['todos'] });
      // 2. Snapshot the current cache.
      const previous = queryClient.getQueryData<Todo[]>(['todos']);
      // 3. Write the guess.
      queryClient.setQueryData<Todo[]>(['todos'], (old = []) =>
        old.map((t) => (t.id === todo.id ? { ...t, done: !t.done } : t)),
      );
      // 4. Whatever you return becomes `context` in onError/onSettled.
      return { previous };
    },
    onError: (_err, _todo, context) => {
      queryClient.setQueryData(['todos'], context?.previous); // roll back
    },
    onSettled: () => {
      queryClient.invalidateQueries({ queryKey: ['todos'] }); // resync with the server either way
    },
  });
}
```

Interviewers listen for the `cancelQueries` step. Without it, a background refetch that started before the click can land after the optimistic write and briefly flip the checkbox back.

## The pagination flash

A common follow-up: "When the user clicks Next page, the table flashes a spinner even though we just showed page 1. How do you fix it?"

Each page has its own key, `['users', { page: 2 }]`. The first time page 2 is requested, its entry is empty, so `data` is `undefined` and the component falls back to its loading branch. Keep the previous page on screen while the next one loads:

```tsx
import { keepPreviousData, useQuery } from '@tanstack/react-query';

const { data, isPlaceholderData, isFetching } = useQuery({
  queryKey: ['users', { page }],
  queryFn: () => fetchUsers(page),
  placeholderData: keepPreviousData, // v5 (v4 used `keepPreviousData: true`)
});

// Render `data` (page 1) dimmed while isPlaceholderData is true, and disable
// the Next button so the user can't skip ahead before page 2 arrives.
```

You can also prefetch the next page as soon as the current one renders, `queryClient.prefetchQuery({ queryKey: ['users', { page: page + 1 }], queryFn: ... })`, so the click usually hits a warm cache.

## When you are still on thunks: rejectWithValue

In a codebase that keeps server data in Redux Toolkit thunks, know how error details reach the reducer. If the thunk throws, the `rejected` action carries only a serialized `action.error` (message, name, stack). Any structured body from the API, such as field-level validation errors or a status code, is lost. `rejectWithValue` passes your own payload through instead:

```ts
export const saveProfile = createAsyncThunk<
  Profile,                                              // fulfilled payload
  ProfileInput,                                         // argument
  { rejectValue: { status: number; fieldErrors: Record<string, string> } }
>('profile/save', async (input, { rejectWithValue }) => {
  const res = await fetch('/api/profile', {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input),
  });
  if (!res.ok) return rejectWithValue({ status: res.status, fieldErrors: await res.json() });
  return res.json();
});

// In extraReducers:
// .addCase(saveProfile.rejected, (state, action) => {
//   state.fieldErrors = action.payload?.fieldErrors ?? {};    // from rejectWithValue
//   state.error = action.payload ? null : action.error.message; // a thrown error
// })
```

Always handle the `rejected` case. A slice with only `pending` and `fulfilled` shows a spinner forever when the request fails.

## Putting it together: "architect the state for this dashboard"

Prompt: a dashboard with (a) the logged-in user, (b) ten widgets that each call an API, (c) a drag-and-drop layout editor, (d) a theme toggle.

A strong answer goes bucket by bucket:

- **Widgets → TanStack Query.** One query per widget with its own key. Each widget gets its own loading and error state, shared requests are deduplicated, and data refreshes on focus. Tune `staleTime` per widget (stock prices low, monthly reports high). Wrap each widget in its own error boundary so one failing API doesn't blank the dashboard.
- **Layout editor → Zustand or Redux Toolkit.** Positions change many times a second while dragging. You need selectors so that moving widget A re-renders only A, not every component that reads the store. Context would re-render every consumer on every mouse move. Persist the final layout with a mutation when the drag ends, not on every move.
- **Current user → a query, exposed through a small Context or hook.** It comes from the server, so fetch it with `useQuery({ queryKey: ['me'], queryFn: fetchMe })`. It changes rarely, so reading it through Context is fine.
- **Theme → a CSS class or `data-theme` attribute on `<html>`, set from one `useState` (or Context) at the root.** The CSS variables do the restyling, so toggling the theme doesn't re-render React components.
- **Filters and date range → the URL.** That makes the view shareable and keeps the back button working.

```knowledge-check
{ "questions": [
    { "id": "ip45-fe60-tanstack-key-q1", "type": "mcq",
      "prompt": "useQuery({ queryKey: ['orders'], queryFn: () => fetchOrders(customerId) }). After customerId changes from 7 to 9, the page still shows customer 7's orders. Why?",
      "options": [
        {"id":"a","text":"staleTime is too high"},
        {"id":"b","text":"The query key doesn't include customerId, so both customers map to the same cache entry and the cached customer-7 data is served"},
        {"id":"c","text":"useQuery only fetches once per page load"},
        {"id":"d","text":"gcTime must be set to 0"}
      ],
      "correct": "b",
      "explanation": "The key identifies the cache entry. Every input the queryFn reads must be in the key, here ['orders', customerId], so that a new customer gets a new entry and a new fetch." },
    { "id": "ip45-fe60-tanstack-times-q1", "type": "mcq",
      "prompt": "A query uses staleTime: 0 and gcTime: 5 minutes. The user leaves the page (no component uses the query any more) and comes back 2 minutes later. What happens?",
      "options": [
        {"id":"a","text":"A spinner shows while the data is fetched from scratch"},
        {"id":"b","text":"The cached data shows immediately, and because it is stale a background refetch runs and updates it"},
        {"id":"c","text":"The cached data shows and no request is made"},
        {"id":"d","text":"The query throws because the entry was garbage-collected"}
      ],
      "correct": "b",
      "explanation": "gcTime (5 minutes) has not passed, so the entry still exists and is shown at once. staleTime is 0, so the entry is stale and the new mount triggers a background refetch: stale-while-revalidate." },
    { "id": "ip45-fe60-tanstack-optimistic-q1", "type": "mcq",
      "prompt": "In an optimistic update, why call queryClient.cancelQueries in onMutate before writing the optimistic value?",
      "options": [
        {"id":"a","text":"To stop the mutation request from being sent twice"},
        {"id":"b","text":"So an older refetch that is already in flight can't finish after the optimistic write and overwrite it with pre-mutation data"},
        {"id":"c","text":"It is required before setQueryData can be called"},
        {"id":"d","text":"To clear the cache so the rollback snapshot is empty"}
      ],
      "correct": "b",
      "explanation": "A background refetch started before the click returns the old server state. If it resolves after setQueryData, the UI flips back. Cancelling it first protects the optimistic value until onSettled invalidates and refetches properly." }
] }
```
