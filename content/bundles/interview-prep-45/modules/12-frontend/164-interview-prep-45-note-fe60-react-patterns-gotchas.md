---
kind: lesson
stable_key: interview-prep-45/note-fe60-react-patterns-gotchas
course: interview-prep-45
section: frontend
section_title: Frontend
section_position: 12
title: 'Notes: React Re-render Escapes, Hook Gotchas and Form Validation'
position: 164
estimated_minutes: 25
source:
  - learning/interview-prep-60days/day37-react-hooks.md
  - learning/interview-prep-60days/day38-react-performance.md
  - learning/interview-prep-60days/day41-rest-day-react-review.md
  - learning/interview-prep-60days/day44-react-interview-qa.md
---

React Performance covers `memo`, `useMemo`, `useCallback`, the Profiler and transitions. React Hooks Internals explains why hooks rely on call order. Custom Hooks and Composition builds the usual reusable hooks. This lesson collects the follow-up questions that come after those topics: why a memoized child still re-renders, two fixes that need no memoization at all, splitting Context so dispatch-only consumers stop re-rendering, a custom `memo` comparator, using the `setState` bail-out on purpose, the exact hook-rule error messages, the `useUpdateEffect` and latest-ref hooks, how Suspense pauses rendering, and a typed React Hook Form + Zod form (the Formik notes only mention React Hook Form in passing).

## Why a memo'd child still re-renders

`React.memo` only skips a render that was caused by the **parent** passing props that are shallowly equal to the previous ones. The child still re-renders when:

1. **A prop is a new reference on every render.** Inline objects, arrays and arrow functions (`style={{...}}`, `onClick={() => ...}`) are new each time.
2. **`children` is JSX.** `<Card><p>Hi</p></Card>` creates a new element object on every parent render, so `children` is never equal and `memo(Card)` never skips.
3. **It reads a Context whose value changed.** Context bypasses `memo` completely.
4. **Its own state, or a hook it uses (a store subscription, `useSyncExternalStore`), changes.** `memo` doesn't stop updates the component triggers itself.

Confirm which case you are in with the React DevTools Profiler setting "Record why each component rendered".

## Two fixes that need no memo

**Move state down.** If only a small part of the tree uses some fast-changing state, move that state into a small component, and the expensive sibling stops re-rendering:

```tsx
// Before: typing re-renders <ExpensiveChart /> on every keystroke.
function Page() {
  const [text, setText] = useState('');
  return (<><input value={text} onChange={(e) => setText(e.target.value)} /><ExpensiveChart /></>);
}

// After: the state lives in SearchBox; Page and ExpensiveChart never re-render while typing.
function SearchBox() {
  const [text, setText] = useState('');
  return <input value={text} onChange={(e) => setText(e.target.value)} />;
}
function Page() {
  return (<><SearchBox /><ExpensiveChart /></>);
}
```

**Lift content up as `children`.** If the state has to wrap the expensive part, pass the expensive part in as `children`. The element is created by the *grandparent*, so when the wrapper's state changes, React sees the same `children` reference and skips that subtree:

```tsx
function ScrollTracker({ children }: { children: React.ReactNode }) {
  const [y, setY] = useState(0);
  useEffect(() => {
    const onScroll = () => setY(window.scrollY);
    window.addEventListener('scroll', onScroll, { passive: true });
    return () => window.removeEventListener('scroll', onScroll);
  }, []);
  return <div data-scrolled={y > 0}>{children}</div>; // children don't re-render on scroll
}

<ScrollTracker><ExpensiveChart /></ScrollTracker>;
```

These structural fixes cost nothing at runtime and don't break when someone adds an inline prop later, so try them before reaching for `memo`.

## Custom comparator for React.memo

The second argument to `memo` returns `true` when the props are **equal**, meaning "skip the render". That's the opposite of the old `shouldComponentUpdate`:

```tsx
const Row = React.memo(
  function Row({ item, onSelect }: { item: Item; onSelect: (id: string) => void }) {
    return <li onClick={() => onSelect(item.id)}>{item.name} v{item.version}</li>;
  },
  (prev, next) => prev.item.id === next.item.id && prev.item.version === next.item.version,
);
```

The danger: this comparator ignores `onSelect`. If the parent passes a new `onSelect` that closes over new state, the row keeps calling the **old** function, which is a stale closure. Only leave a prop out of the comparator if you know it never changes, for example a callback that is stable thanks to `useCallback` with no dependencies.

## Split Context into state and dispatch

Every consumer of a Context re-renders when its value changes. A provider that passes `{ state, dispatch }` re-renders the buttons that only dispatch every time the state changes. `dispatch` from `useReducer` never changes, so give it its own Context:

```tsx
const CartStateContext = createContext<CartState | undefined>(undefined);
const CartDispatchContext = createContext<React.Dispatch<CartAction> | undefined>(undefined);

export function CartProvider({ children }: { children: React.ReactNode }) {
  const [state, dispatch] = useReducer(cartReducer, initialCart);
  return (
    <CartDispatchContext.Provider value={dispatch}>
      <CartStateContext.Provider value={state}>{children}</CartStateContext.Provider>
    </CartDispatchContext.Provider>
  );
}

// <AddToCartButton> uses only CartDispatchContext, so it never re-renders when the cart changes.
```

When the value has to be an object, wrap it in `useMemo`. Otherwise every render of the provider creates a new object and re-renders every consumer, even if nothing inside changed:

```tsx
const value = useMemo(() => ({ user, login, logout }), [user, login, logout]);
```

Splitting also works across concerns: an `AuthContext` that rarely changes and a `NotificationsContext` that changes often should be separate providers, not one "AppContext".

## When setState skips the render

React Hooks Internals and State Management already explain the `Object.is` bail-out and why mutating state in place never re-renders. The interview follow-up is using that bail-out on purpose:

```tsx
// A poll returns the same user every 5 s; keep the old reference so nothing re-renders.
setUser((prev) => (prev && prev.id === next.id && prev.updatedAt === next.updatedAt ? prev : next));
```

`useState` also **replaces** the state; it never merges. `setForm({ email })` drops every other field. Write `setForm((f) => ({ ...f, email }))`. Only class `this.setState` merged a shallow object.

## The hook-rule errors you will see

| Message | Cause |
|---|---|
| "Rendered more hooks than during the previous render" / "Rendered fewer hooks than expected" | A hook call inside a condition or a loop, or after an early `return`, so the number of hook calls changed between renders |
| "Invalid hook call. Hooks can only be called inside of the body of a function component" | A hook called inside a plain function, a class or an event handler, **or** two copies of React in the bundle (often a linked package or a library that bundles its own React) |
| "React has detected a change in the order of Hooks" | Same as the first row: a conditional hook call that happens to keep the count the same |

The fix is always the same: call every hook at the top level, unconditionally, and move the condition *inside* the hook (`useEffect(() => { if (!id) return; ... }, [id])`).

## Two small hooks interviewers ask for

**Skip the effect on mount (`useUpdateEffect`):**

```tsx
function useUpdateEffect(effect: React.EffectCallback, deps: React.DependencyList) {
  const mounted = useRef(false);
  useEffect(() => {
    if (!mounted.current) { mounted.current = true; return; }
    return effect();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, deps);
}
```

Caveat: in development, Strict Mode mounts, unmounts and remounts every component. The ref survives that remount, so the effect runs on the second development mount. Production is unaffected. Many "run only on update" needs disappear if you instead do the work in the event handler that caused the change.

**Latest ref: read fresh values from a stable callback.** It's useful for an interval or a subscription that should be set up only once but must call the latest handler:

```tsx
function useLatest<T>(value: T) {
  const ref = useRef(value);
  useLayoutEffect(() => { ref.current = value; }); // update after every commit
  return ref;
}

function useInterval(callback: () => void, delayMs: number | null) {
  const saved = useLatest(callback);
  useEffect(() => {
    if (delayMs === null) return;
    const id = setInterval(() => saved.current(), delayMs); // always the latest callback
    return () => clearInterval(id);
  }, [delayMs, saved]);
}
```

Write the ref in an effect, not during render. Writing to a ref during render breaks the rule that rendering is pure, and it misbehaves under concurrent rendering, where a render can be thrown away. In an SSR app, `useLayoutEffect` warns on the server. Use `useEffect` there, or a hook that switches between the two.

## Lifecycle timing, stated precisely

`componentDidMount` / `componentDidUpdate` run **synchronously during the commit, before the browser paints**. Their timing matches `useLayoutEffect`, not `useEffect`. `useEffect` runs after paint (unless a discrete event such as a click forces it to run earlier). That's why a class component that measures the DOM in `componentDidMount` causes no flicker, and why the hook version of that code needs `useLayoutEffect`.

## How Suspense actually pauses

A component that isn't ready **throws a promise**. React catches it at the closest `<Suspense>` boundary, shows the boundary's `fallback`, and renders the subtree again when the promise settles. `React.lazy` works this way: until the chunk has loaded, rendering the lazy component throws the import promise.

```tsx
// A simplified model of what lazy() does
function lazy<P>(load: () => Promise<{ default: React.ComponentType<P> }>) {
  let status: 'pending' | 'done' | 'error' = 'pending';
  let Comp: React.ComponentType<P>;
  let error: unknown;
  const promise = load().then(
    (m) => { status = 'done'; Comp = m.default; },
    (e) => { status = 'error'; error = e; },
  );
  return function Lazy(props: P) {
    if (status === 'pending') throw promise; // Suspense catches this
    if (status === 'error') throw error;     // an error boundary catches this
    return <Comp {...(props as any)} />;
  };
}
```

What follows from this:

- A rejected promise turns into a thrown error, so every Suspense boundary that can fail needs an **error boundary** around it.
- Without a Suspense boundary above it, React 18+ treats the root as the boundary: the whole app renders nothing (or keeps the previous UI during a transition) until the promise settles. React 17 threw an error instead.
- The promise must be cached outside the render (React Performance covers this rule for `use()`); `lazy` satisfies it by creating the import promise once and reusing it. (This model starts the import when `lazy()` is called; the real `React.lazy` waits until the first render, then caches the promise the same way.)
- Inside a transition (`startTransition`), React keeps the old UI on screen instead of falling back to the spinner for content that was already visible.

## Typed form validation: React Hook Form + Zod

React Hook Form keeps inputs **uncontrolled** and reads them through refs, so typing doesn't re-render the whole form. Zod defines the rules once and derives the TypeScript type from them:

```tsx
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';

const signupSchema = z
  .object({
    email: z.string().email('Enter a valid email'),
    password: z.string().min(8, 'At least 8 characters'),
    confirm: z.string(),
  })
  .refine((v) => v.password === v.confirm, { message: 'Passwords do not match', path: ['confirm'] });

type SignupInput = z.infer<typeof signupSchema>; // the type and the rules can't drift apart

export function SignupForm({ onSubmit }: { onSubmit: (v: SignupInput) => Promise<void> }) {
  const {
    register,
    handleSubmit,
    setError,
    formState: { errors, isSubmitting },
  } = useForm<SignupInput>({ resolver: zodResolver(signupSchema), mode: 'onBlur' });

  const submit = handleSubmit(async (values) => {
    try {
      await onSubmit(values);
    } catch {
      setError('root', { message: 'Sign-up failed, please try again' }); // a server error
    }
  });

  return (
    <form onSubmit={submit} noValidate>
      <label htmlFor="email">Email</label>
      <input id="email" type="email" {...register('email')} aria-invalid={!!errors.email}
        aria-describedby={errors.email ? 'email-err' : undefined} />
      {errors.email && <p id="email-err" role="alert">{errors.email.message}</p>}

      <label htmlFor="password">Password</label>
      <input id="password" type="password" {...register('password')} aria-invalid={!!errors.password} />
      {errors.password && <p role="alert">{errors.password.message}</p>}

      <label htmlFor="confirm">Confirm password</label>
      <input id="confirm" type="password" {...register('confirm')} aria-invalid={!!errors.confirm} />
      {errors.confirm && <p role="alert">{errors.confirm.message}</p>}

      {errors.root && <p role="alert">{errors.root.message}</p>}
      <button type="submit" disabled={isSubmitting}>{isSubmitting ? 'Creating...' : 'Sign up'}</button>
    </form>
  );
}
```

Points to say out loud: `refine` with `path` attaches a cross-field error to a specific field. `mode: 'onBlur'` avoids showing an error while the user is still typing. `setError('root')` shows server-side failures. The same Zod schema can validate the request body on a Node backend.

```knowledge-check
{ "questions": [
    { "id": "ip45-fe60-patterns-memochildren-q1", "type": "mcq",
      "prompt": "`const Panel = React.memo(PanelImpl)` is used as `<Panel title=\"Stats\"><Chart data={data} /></Panel>` inside a parent that re-renders every second. data is a stable reference. Why does Panel re-render every second?",
      "options": [
        {"id":"a","text":"React.memo doesn't work on components that have children"},
        {"id":"b","text":"The children prop is a new React element object on every parent render, so the shallow comparison fails"},
        {"id":"c","text":"title is a string, and memo compares strings by reference"},
        {"id":"d","text":"Chart is not memoized"}
      ],
      "correct": "b",
      "explanation": "JSX creates a new element object each time the parent renders, so props.children differs every time. Either memoize the element with useMemo or restructure so the content is created higher up." },
    { "id": "ip45-fe60-patterns-cdm-q1", "type": "mcq",
      "prompt": "Which hook matches the timing of componentDidMount?",
      "options": [
        {"id":"a","text":"useEffect with [], because both run after the browser paints"},
        {"id":"b","text":"useLayoutEffect with [], because componentDidMount runs synchronously during commit, before the browser paints"},
        {"id":"c","text":"useMemo with []"},
        {"id":"d","text":"useInsertionEffect"}
      ],
      "correct": "b",
      "explanation": "Class lifecycle methods run in the commit phase before paint, so DOM measurement in them doesn't flicker. useEffect is deferred until after paint. useEffect(fn, []) is the usual replacement, but only useLayoutEffect matches the timing exactly." }
] }
```
