---
kind: lesson
stable_key: interview-prep-45/note-fereact-lifecycle-portals-core
course: interview-prep-45
section: frontend
section_title: Frontend
section_position: 12
title: 'Notes: Class Lifecycle, Layout Effects, Portals and React Core Q&A'
position: 120
estimated_minutes: 25
source:
  - knowledge/frontend/react/02-components-state-lifecycle.md
  - knowledge/frontend/react/03-hooks.md
  - knowledge/frontend/react/04-internals.md
  - knowledge/frontend/react/01-tooling-build.md
  - knowledge/frontend/react/react.md
---

React Rendering Fundamentals covers the virtual DOM, reconciliation, Fiber and the basic mount/update/unmount mapping. React Hooks Internals covers how `useState` and `useEffect` store their data. This lesson adds the core-API questions those two lessons skip: the rarer class lifecycle methods (`getDerivedStateFromProps`, `shouldComponentUpdate`, `getSnapshotBeforeUpdate`), `useLayoutEffect`, why `useEffect` can't be polyfilled, refs as instance variables, fragments and portals, how React wires up events and context, and a few "compare X with Y" answers interviewers like to open with.

## Short answers to the opening questions

- **Library or framework?** The difference is who is in control. You call a library, and you own the app's flow. A framework calls your code and decides the structure. React is a UI library for the view layer. Routing, data fetching and global state come from other packages. Next.js and Remix are frameworks built on top of it.
- **`react` versus `react-dom`.** `react` defines components, hooks and elements, and doesn't know about any platform. `react-dom` is a *renderer* that turns those elements into browser DOM nodes, and `react-dom/server` turns them into HTML strings or streams. React Native is a different renderer for the same `react` package.
- **Why `super(props)` in a class constructor?** It runs `React.Component`'s constructor. You can't use `this` in a subclass constructor before `super()` runs. Passing `props` makes `this.props` available inside the constructor itself.
- **Development versus production builds.** Dev builds keep warnings, the extra Strict Mode checks and readable component names. They're served unminified, with source maps and HMR. Production builds set `NODE_ENV=production`, which strips React's dev-only checks, and they minify, tree-shake, split chunks and optimise assets. Never benchmark a dev build. It can be several times slower than the production build.

| | Development | Production |
|---|---|---|
| File watching and HMR | yes | no, one-off build |
| Minification and tree shaking | no | yes |
| Source maps | yes | optional, often uploaded privately to an error tracker |
| Code splitting | minimal | vendor and route chunks for caching |
| React warnings | yes | stripped |

## The full class lifecycle

The short table in React Rendering Fundamentals covers `componentDidMount`, `componentDidUpdate` and `componentWillUnmount`. The full order is:

- **Mounting:** `constructor` → `static getDerivedStateFromProps` → `render` → (DOM commit) → `componentDidMount`
- **Updating:** `static getDerivedStateFromProps` → `shouldComponentUpdate` → `render` → `getSnapshotBeforeUpdate` → (DOM commit) → `componentDidUpdate(prevProps, prevState, snapshot)`
- **Unmounting:** `componentWillUnmount`
- **Errors:** `static getDerivedStateFromError` (render a fallback) and `componentDidCatch` (log it)

`shouldComponentUpdate(nextProps, nextState)` returns `false` to skip the render. `React.PureComponent` implements it for you with a shallow comparison of props and state, which makes it the class version of `React.memo`.

`getDerivedStateFromProps` is static, so it has no `this`. It returns a partial state object, or `null`, before every render. It exists for rare cases where state really must follow a prop. Usually you're better off computing the value during render, or resetting the component with a `key`.

`getSnapshotBeforeUpdate` runs after `render` but before the DOM is mutated. Whatever it returns is passed to `componentDidUpdate` as the third argument. The textbook use is keeping a chat log's scroll position when new messages arrive:

```jsx
class ChatLog extends React.Component {
  listRef = React.createRef();

  getSnapshotBeforeUpdate(prevProps) {
    if (prevProps.messages.length < this.props.messages.length) {
      const list = this.listRef.current;
      return list.scrollHeight - list.scrollTop; // distance from the bottom, read before the DOM changes
    }
    return null;
  }

  componentDidUpdate(prevProps, prevState, snapshot) {
    if (snapshot !== null) {
      const list = this.listRef.current;
      list.scrollTop = list.scrollHeight - snapshot; // keep the same distance after the new rows are in
    }
  }

  render() {
    return (
      <ul ref={this.listRef}>
        {this.props.messages.map((m) => <li key={m.id}>{m.text}</li>)}
      </ul>
    );
  }
}
```

Hooks have no direct equivalent to `getSnapshotBeforeUpdate`. That's one reason the method still comes up in interviews.

**Legacy methods:** `componentWillMount`, `componentWillReceiveProps` and `componentWillUpdate` are now prefixed `UNSAFE_`. They ran during the render phase. Once Fiber made rendering interruptible, they could fire more than once for a single commit, so side effects inside them were never safe.

> **Remember:** "before the DOM changes" means `getSnapshotBeforeUpdate`. "After the DOM changes" means `componentDidUpdate`. The snapshot is how the first passes data to the second.

## useLayoutEffect versus useEffect

Both run after React has mutated the DOM. They differ in *when relative to paint*:

- `useEffect` runs after the browser has painted, and doesn't block it. Use it by default for fetching, subscriptions and logging.
- `useLayoutEffect` runs synchronously after the DOM mutation but **before** paint. Use it when you need to measure layout and then adjust it, so the user never sees the wrong frame.

```jsx
function Tooltip({ anchorRect, children }) {
  const ref = useRef(null);
  const [top, setTop] = useState(0);

  useLayoutEffect(() => {
    const { height } = ref.current.getBoundingClientRect();
    // Flip above the anchor if there's no room below. With useEffect the
    // tooltip would paint in the wrong place for one frame, then jump.
    const below = anchorRect.bottom + height < window.innerHeight;
    setTop(below ? anchorRect.bottom : anchorRect.top - height);
  }, [anchorRect]);

  return <div ref={ref} style={{ position: "fixed", top }}>{children}</div>;
}
```

The cost: everything inside `useLayoutEffect` delays the frame, so keep it short. It also does nothing during server rendering, because there's no layout on the server. Code that has to run on the server can't depend on it.

**Can you polyfill `useEffect` with `useRef` and a dependency comparison?** No. A hook's body runs *during render*. A home-made version would run the side effect in the render phase, where React may call it, throw the result away and call it again. Nothing would ever run its cleanup, because only the renderer knows when a commit happened or when a component unmounted. That scheduling belongs to React's reconciler. A custom effect hook has to wrap `useEffect` or `useLayoutEffect`.

```knowledge-check
{ "questions": [
    { "id": "ip45-fereact-layouteffect-q1", "type": "mcq",
      "prompt": "A popover measures its own height and repositions itself. Users see it flash in the wrong spot for one frame. What's the fix?",
      "options": [
        {"id":"a","text":"Move the measurement into the render body"},
        {"id":"b","text":"Do the measurement and repositioning in useLayoutEffect, which runs after DOM mutation but before the browser paints"},
        {"id":"c","text":"Wrap the component in React.memo"},
        {"id":"d","text":"Add the height to useEffect's dependency array"}
      ],
      "correct": "b",
      "explanation": "useEffect runs after paint, so the first frame shows the unadjusted position. useLayoutEffect runs synchronously before paint, so the corrected position is the first thing the user sees." }
] }
```

## Refs are instance variables, not only DOM handles

`useRef` returns the same `{ current }` object on every render. Writing to `.current` doesn't re-render.

| `useState` | `useRef` |
|---|---|
| Setter schedules a re-render, and the UI shows the new value | Assigning `.current` changes nothing on screen until something else re-renders |
| Use for anything the UI displays | Use for timer IDs, previous values, DOM nodes, "is mounted" flags |

A common interview helper is `usePrevious`. It works because the effect writes to the ref *after* render, so during render the ref still holds the last committed value:

```jsx
function usePrevious(value) {
  const ref = useRef();
  useEffect(() => {
    ref.current = value;
  }, [value]);
  return ref.current; // the value from the previous commit
}
```

Don't read or write `ref.current` during render for anything the UI depends on. Render must stay pure, and a ref change gives React no signal to update.

## Fragments and portals

A component must return one root, and a **fragment** satisfies that without adding a wrapper `<div>`. The `<>...</>` shorthand can't take props. When you map a list to fragments, use the long form so you can pass a key:

```jsx
{terms.map((t) => (
  <React.Fragment key={t.id}>
    <dt>{t.word}</dt>
    <dd>{t.meaning}</dd>
  </React.Fragment>
))}
```

A **portal** renders children into a different DOM node, outside the parent's DOM subtree. Modals, toasts and tooltips use portals so that a parent's `overflow: hidden` or `z-index` stacking context can't clip them.

```jsx
import { createPortal } from "react-dom";

function Modal({ open, onClose, children }) {
  if (!open) return null;
  return createPortal(
    <div className="backdrop" onClick={onClose}>
      <div role="dialog" aria-modal="true" onClick={(e) => e.stopPropagation()}>
        {children}
      </div>
    </div>,
    document.body
  );
}
```

The detail interviewers probe: a portal leaves the *DOM* tree but stays in the *React* tree. Context still flows into it. React synthetic events bubble up through React ancestors, so a click inside the modal reaches an `onClick` on the component that rendered `<Modal>`, even though the DOM nodes aren't nested. That's why the inner `stopPropagation` matters above.

## How React wires up events and context

**Events.** React doesn't attach a listener to every element. It registers one listener per event type on the root container and dispatches to your handlers itself, passing a cross-browser `SyntheticEvent`. Since React 17 that root is the container you call `createRoot` on, not `document`. This change makes several React apps, or React mixed with other code, on one page behave predictably. Event pooling, where React reused event objects so reading `e.target` inside a `setTimeout` gave `null`, was removed in React 17.

**Context.** A provider stores its value on its fiber. When the value changes by reference, React marks *every* consuming component for update, and `React.memo` on a component in between doesn't stop it. Two habits follow:

```jsx
function AuthProvider({ children }) {
  const [user, setUser] = useState(null);
  // Without useMemo this object is new on every render, so every
  // consumer re-renders even when user hasn't changed.
  const value = useMemo(() => ({ user, setUser }), [user]);
  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}
```

Split contexts that change at different rates, for example theme and the current user, so a change to one doesn't re-render consumers of the other.

**Scheduling priorities.** Updates carry a priority, which React tracks as "lanes". Discrete user input such as clicks and keypresses is handled synchronously. Continuous events such as scroll and pointer moves come next. Network results and transitions are lower, and idle work is lowest. A higher-priority update can interrupt render work at a lower priority. `startTransition` is how you opt an update into the low-priority lane.

## Handling render failures in a table cell

An error boundary replaces the whole subtree with a fallback. That's too coarse when one bad value in a data table would blank the entire grid. When a table library takes column definitions with a `render` function (Ant Design, TanStack and similar), wrap every column once instead of guarding each one by hand:

```js
function safeColumns(columns, fallback = "—") {
  return columns.map((col) => {
    const originalRender = col.render;
    return {
      ...col,
      render: (value, record, index) => {
        try {
          const out = originalRender ? originalRender(value, record, index) : value;
          return out ?? fallback;
        } catch (err) {
          console.error(`Column "${col.title}" failed to render`, err);
          return fallback;
        }
      },
    };
  });
}
```

This works because the table calls `render` as a plain function inside its own render, so an ordinary `try`/`catch` can catch the throw. Keep an error boundary around the table as well, for failures the wrapper can't see.

## React versus Angular

| | Angular | React |
|---|---|---|
| Type | Full framework | UI library |
| Language | TypeScript by default | JavaScript or TypeScript with JSX |
| Data binding | Two-way available (`[(ngModel)]`) | One-way, with state lifted and callbacks passed down |
| Structure | Opinionated: modules or standalone components, dependency injection, RxJS | Unopinionated: you choose the router, state and data libraries |
| Updates | Change detection (Zone.js, moving to signals) | Re-render and reconcile the virtual DOM |
| Built in | Router, forms, HTTP client, CLI | Community packages: React Router, Redux, TanStack Query |
| Learning curve | Steeper | Gentler to start, with more decisions later |

A balanced answer: choose Angular when a large team benefits from one enforced structure. Choose React when you want to pick your own parts, or need its larger ecosystem and hiring pool.

```knowledge-check
{ "questions": [
    { "id": "ip45-fereact-portal-q1", "type": "mcq",
      "prompt": "A modal is rendered with createPortal into document.body. A parent component several levels up has an onClick handler. What happens when the user clicks inside the modal?",
      "options": [
        {"id":"a","text":"Nothing, because the modal's DOM nodes are not inside the parent's DOM nodes"},
        {"id":"b","text":"The parent's onClick fires, because React events bubble through the React component tree, and a portal stays in that tree"},
        {"id":"c","text":"React throws an error for events inside portals"},
        {"id":"d","text":"Only native listeners on document.body fire"}
      ],
      "correct": "b",
      "explanation": "A portal moves the DOM output, not the component's position in the React tree. Synthetic events and context both follow the React tree, so the click bubbles to React ancestors." }
] }
```
