---
kind: lesson
stable_key: interview-prep-45/note-fereact-redux-toolkit-router
course: interview-prep-45
section: frontend
section_title: Frontend
section_position: 12
title: 'Notes: Redux Toolkit and React Router in Practice'
position: 121
estimated_minutes: 25
source:
  - knowledge/frontend/react/react-ecosystem.md
  - knowledge/frontend/react/02-components-state-lifecycle.md
  - knowledge/frontend/react/08-interview-prep.md
---

The State Management lesson builds a Redux-style store from scratch and explains when Redux, Context or local state fits. This lesson covers how you actually write Redux today, using Redux Toolkit: `configureStore`, `createSlice` with Immer, typed selectors and thunks, and the rule for where logic belongs. It then covers React Router v6, which no other lesson in the course teaches: data routers, nested layouts with `Outlet`, URL params and search params, protected routes, lazy routes, and a v5-to-v6 migration table for older codebases.

## Redux Toolkit: the setup you'd actually write

Plain Redux needed hand-written action types, action creators, immutable spread updates and manual middleware setup. Redux Toolkit (RTK) is the officially recommended way to write Redux, and it removes most of that work.

```js
// store/cartSlice.js
import { createSlice } from "@reduxjs/toolkit";

const cartSlice = createSlice({
  name: "cart",                       // prefix for generated action types: "cart/addItem"
  initialState: { items: [], status: "idle" },
  reducers: {
    addItem(state, action) {
      state.items.push(action.payload); // looks like mutation; Immer turns it into an immutable update
    },
    removeItem(state, action) {
      state.items = state.items.filter((i) => i.id !== action.payload);
    },
    clear() {
      return { items: [], status: "idle" }; // returning a new value also works
    },
  },
});

export const { addItem, removeItem, clear } = cartSlice.actions; // action creators, generated
export default cartSlice.reducer;
```

```js
// store/index.js
import { configureStore } from "@reduxjs/toolkit";
import cartReducer from "./cartSlice";

export const store = configureStore({
  reducer: { cart: cartReducer }, // combineReducers is applied for you
});
```

```jsx
// main.jsx
<Provider store={store}>
  <App />
</Provider>

// any component
const items = useSelector((state) => state.cart.items);
const dispatch = useDispatch();
dispatch(addItem({ id: 1, name: "Book" }));
```

Out of the box, `configureStore` wires up the Redux DevTools and the thunk middleware. In development it also adds checks that warn when you mutate state outside a reducer or put non-serializable values (class instances, promises, functions) in the store.

**The Immer rule.** Inside a `createSlice` reducer, either mutate the `state` draft *or* return a brand-new value, never both. `state = newValue` does nothing, because it only reassigns a local variable. Write `return newValue` instead.

## Selectors and needless re-renders

`useSelector` re-runs your selector after every dispatch and re-renders the component when the result changes by `===` reference. That creates a common trap:

```js
// Re-renders on EVERY dispatch: filter() returns a new array each time
const done = useSelector((s) => s.todos.filter((t) => t.done));

// Fix: memoise derived data with createSelector, so the same input gives the same output reference
import { createSelector } from "@reduxjs/toolkit";
const selectTodos = (s) => s.todos;
const selectDone = createSelector([selectTodos], (todos) => todos.filter((t) => t.done));
const done2 = useSelector(selectDone);
```

Selecting several fields as a new object has the same problem. Either call `useSelector` once per field, or pass `shallowEqual` from `react-redux` as the second argument.

## Where each kind of logic belongs

Reducers must stay **pure and synchronous**: no fetches, no timers, no random IDs, no `Date.now()`. That gives a simple split:

| Logic | Put it in |
|---|---|
| Pure, synchronous state transformation | Reducers ("fat reducers" are good) |
| Async work and side effects (HTTP, storage, analytics) | Thunks, or components for one-off cases |
| Server data that needs caching and refetching | RTK Query or TanStack Query, not hand-written thunks |

A **thunk** is an action creator that returns a function instead of a plain object. The thunk middleware calls that function with `dispatch` and `getState`:

```js
// Plain action creator: returns an object
const setSelected = (item) => ({ type: "media/setSelected", payload: item });

// Thunk: returns a function. Only worth it when it does async work or several dispatches.
const saveAndSelect = (item) => async (dispatch, getState) => {
  await api.save(item);
  dispatch(setSelected(item));
};
```

A thunk that only dispatches one action synchronously is the same as the plain action creator, with extra indirection. Reviewers will flag it.

For the usual loading, success and error lifecycle, `createAsyncThunk` generates the three actions, and the slice handles them in `extraReducers`:

```js
import { createAsyncThunk, createSlice } from "@reduxjs/toolkit";

export const fetchProducts = createAsyncThunk("products/fetch", async (query, { signal }) => {
  const res = await fetch(`/api/products?q=${encodeURIComponent(query)}`, { signal });
  if (!res.ok) throw new Error(`HTTP ${res.status}`);
  return res.json(); // becomes action.payload on "fulfilled"
});

const productsSlice = createSlice({
  name: "products",
  initialState: { list: [], status: "idle", error: null },
  reducers: {},
  extraReducers: (builder) => {
    builder
      .addCase(fetchProducts.pending, (state) => { state.status = "loading"; state.error = null; })
      .addCase(fetchProducts.fulfilled, (state, action) => { state.status = "idle"; state.list = action.payload; })
      .addCase(fetchProducts.rejected, (state, action) => {
        if (action.meta.aborted) return; // a cancelled request isn't an error
        state.status = "failed";
        state.error = action.error.message;
      });
  },
});

// In a component: const promise = dispatch(fetchProducts(q)); return () => promise.abort();
```

> **Remember:** reducers are pure, thunks hold the side effects, and server-cache data belongs in a query library. If a thunk only dispatches one plain action, delete the thunk.

```knowledge-check
{ "questions": [
    { "id": "ip45-fereact-rtk-q1", "type": "mcq",
      "prompt": "A component re-renders on every Redux dispatch, even when unrelated parts of the store change. It uses useSelector(s => s.items.filter(i => i.active)). Why?",
      "options": [
        {"id":"a","text":"useSelector always re-renders on every dispatch"},
        {"id":"b","text":"filter returns a new array reference every time the selector runs, and useSelector compares results with ===, so it always looks changed"},
        {"id":"c","text":"Immer is creating new state objects for every slice"},
        {"id":"d","text":"The component needs React.memo"}
      ],
      "correct": "b",
      "explanation": "useSelector re-runs the selector after every dispatch and re-renders when the result's reference changes. A fresh array each time defeats that check. Memoise the derived value with createSelector." }
] }
```

## React Router v6: data routers and nested layouts

React Router handles URL changes on the client. After the first HTML request, navigating swaps components instead of fetching a new page. Since v6.4 the recommended setup is a data router declared as an object tree:

```jsx
import { createBrowserRouter, RouterProvider, Outlet, Link, NavLink } from "react-router-dom";

function AppLayout() {
  return (
    <>
      <nav>
        <NavLink to="/" end>Home</NavLink>          {/* NavLink adds an active class */}
        <NavLink to="/products">Products</NavLink>
      </nav>
      <Outlet />                                     {/* the matched child route renders here */}
    </>
  );
}

const router = createBrowserRouter([
  {
    path: "/",
    element: <AppLayout />,
    errorElement: <ErrorPage />,                    // thrown errors and 404s inside this branch land here
    children: [
      { index: true, element: <Home /> },           // renders at exactly "/"
      { path: "products", element: <Products /> },
      { path: "products/:productId", element: <ProductDetail /> },
      { path: "*", element: <NotFound /> },
    ],
  },
]);

export default function App() {
  return <RouterProvider router={router} />;
}
```

`<Link to>` renders an `<a>`, but intercepts the click so the browser doesn't do a full page load. A plain `<a href>` inside an SPA reloads the whole app and loses all in-memory state.

## Reading the URL: params, search params, navigation

```jsx
import { useParams, useSearchParams, useNavigate, useLocation } from "react-router-dom";

function ProductList() {
  const [searchParams, setSearchParams] = useSearchParams(); // ?sort=price&page=2
  const sort = searchParams.get("sort") ?? "name";
  const navigate = useNavigate();

  const changeSort = (value) =>
    setSearchParams((prev) => {
      prev.set("sort", value);
      prev.set("page", "1"); // reset paging when the sort changes
      return prev;
    });

  return <button onClick={() => navigate("/products/42")}>Open 42</button>;
}

function ProductDetail() {
  const { productId } = useParams(); // always a string; convert it yourself
  const location = useLocation();    // { pathname, search, hash, state }
  // ...
}
```

`navigate(path)` pushes a history entry. `navigate(path, { replace: true })` replaces the current one, which is what you want after a login redirect so Back doesn't return to the login form. `navigate(-1)` goes back.

Keep filters, sort and page in search params rather than component state. The view can then be bookmarked, shared and restored with Back, and it survives a refresh.

## Protected routes and lazy routes

```jsx
import { Navigate, useLocation } from "react-router-dom";

function RequireAuth({ children }) {
  const { user } = useAuth();
  const location = useLocation();
  if (!user) {
    // remember where they were going, and don't leave /login in the history
    return <Navigate to="/login" replace state={{ from: location }} />;
  }
  return children;
}

// { path: "settings", element: <RequireAuth><Settings /></RequireAuth> }
```

A client-side guard only hides UI. The API must still check authorisation on every request.

Route-level code splitting is the easiest win: each page becomes its own chunk.

```jsx
const Reports = lazy(() => import("./pages/Reports"));
// { path: "reports", element: <Suspense fallback={<Spinner />}><Reports /></Suspense> }
```

Data routers also support a route-level `lazy` property, `loader` functions that fetch before the route renders, and `useBlocker` to warn about unsaved changes before leaving a page.

## Migrating v5 code

Plenty of production code still uses the v5 API. The mapping:

| v5 | v6 |
|---|---|
| `<Switch>` | `<Routes>` (or a data router); routes are ranked by specificity, so order matters less |
| `<Route path="/x" exact>` | No `exact`. Matching is exact by default; use `path="x/*"` for prefix matching |
| `<Route path="/x"><X /></Route>` | `<Route path="x" element={<X />} />` |
| `<Redirect to="/a" />` | `<Navigate to="/a" replace />` |
| `useHistory()`, then `history.push` or `history.replace` | `useNavigate()`, then `navigate(to)` or `navigate(to, { replace: true })` |
| `match.path` / `match.url` for nested routes | Relative paths plus `<Outlet />` |
| `<Prompt>` | `useBlocker` (data routers) |
| `new URLSearchParams(location.search)` | `useSearchParams()` |

React Router v7 merges the packages, so new code imports from `react-router`. `react-router-dom` still works as a re-export.
