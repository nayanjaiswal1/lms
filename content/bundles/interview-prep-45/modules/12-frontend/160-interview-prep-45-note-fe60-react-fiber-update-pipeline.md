---
kind: lesson
stable_key: interview-prep-45/note-fe60-react-fiber-update-pipeline
course: interview-prep-45
section: frontend
section_title: Frontend
section_position: 12
title: 'Notes: Fiber Nodes, Double Buffering and the setState Pipeline'
position: 160
estimated_minutes: 20
source:
  - learning/interview-prep-60days/day36-react-fundamentals.md
  - learning/interview-prep-60days/day41-rest-day-react-review.md
  - learning/interview-prep-60days/day44-react-interview-qa.md
---

React Rendering Fundamentals explains the virtual DOM, the two diffing heuristics, keys and why Fiber made rendering interruptible. React Hooks Internals shows where hook state lives, and the class-lifecycle notes cover `useLayoutEffect` and scheduling lanes. This lesson goes one level deeper, for the senior follow-up "what actually happens between `setState` and the DOM update?": what a fiber node stores, how React keeps two trees and swaps them, the work loop that walks them, and the commit sub-phases that decide exactly when each effect fires.

## What a fiber node stores

Every component instance, host element (`div`) and text node gets one fiber. It is a plain object, and these are the fields worth naming in an interview:

| Field | What it holds |
|---|---|
| `type` | The component function or class, or a string such as `'div'` |
| `key` | The key used to match it against the previous render |
| `stateNode` | The real DOM node for host elements, or the class instance |
| `child`, `sibling`, `return` | Pointers to the first child, the next sibling and the parent |
| `pendingProps`, `memoizedProps` | The props for this render and the props from the last commit |
| `memoizedState` | For function components, the head of the hook linked list |
| `updateQueue` | Pending state updates (and, for function components, effects) |
| `flags` | A bitmask of the work needed at commit: placement, update, deletion, has-effect (older articles call this `effectTag`) |
| `lanes` | The priority of the pending work on this fiber |
| `alternate` | The matching fiber in the other tree (next section) |

The `child` / `sibling` / `return` trio is why people call the fiber tree a linked list. React can walk it with a plain loop instead of recursion, so it can stop after any single fiber and pick up again later. A recursive walk keeps its progress on the JavaScript call stack, and you can't pause that halfway.

```text
        App
         | child
       Header --sibling--> Main
                            | child
                          NavBar --sibling--> Content

Every node also has .return pointing to its parent.
```

## Two trees and double buffering

React keeps two fiber trees at once:

- the **current** tree, which matches what is on screen;
- the **work-in-progress** (WIP) tree, which a render builds.

Each fiber's `alternate` points to its counterpart in the other tree. When a render starts, React clones fibers from current into WIP (reusing the old alternates where they exist) and applies the updates there. If the render is interrupted or thrown away, the current tree has not been touched, so the screen stays consistent. When the commit finishes, React swaps one root pointer: WIP becomes current, and the old current becomes the pool for the next WIP. Graphics engines do the same thing to avoid tearing, which is where the name **double buffering** comes from.

This is also why the render phase must be pure. React may build a WIP tree, throw it away for a higher-priority update, and build it again. Your component function can run several times for a single commit (Strict Mode does this on purpose in development to expose impure renders).

## The work loop: beginWork and completeWork

The render phase walks the WIP tree depth first, in two steps per fiber:

1. **`beginWork(fiber)`** on the way down: compare props and state, call the component function (or `render()`), reconcile the returned children into child fibers, then move to the first child.
2. **`completeWork(fiber)`** on the way up, when a fiber has no more children to visit: create or update the DOM node in memory (it isn't attached to the page yet), mark the flags, then move to the sibling, or `return` to the parent if there is none.

Between units of work, in concurrent rendering, React checks whether it should yield to the browser. If a higher-priority lane has arrived (a keypress during a transition, say), it can drop the WIP tree and start again from the urgent update.

## From setState to pixels, step by step

The answer to "walk me through what happens when you call `setCount(5)`":

1. **Create an update.** React creates an update object (the new value or the updater function) and adds it to the hook's queue (a circular linked list). The update gets a lane from its context: a click gives a discrete, synchronous lane; an update inside `startTransition` gets a transition lane.
2. **Schedule.** React marks the fiber and its ancestors as having pending work in that lane, then asks the scheduler to process the root. Updates in the same tick join the same batch. This is automatic batching, and since React 18 it happens everywhere, not just inside React event handlers.
3. **Render phase (interruptible).** Starting from the root, React skips subtrees with no pending work and calls `beginWork` on fibers that need it. For each `useState` hook it processes the queued updates in order to compute the new state. If the result is `Object.is`-equal to the old value and nothing else changed, React bails out of that subtree.
4. **Commit phase (synchronous, never interrupted).** React walks the fibers that have flags and runs three sub-phases:
   - *before mutation:* read the DOM before it changes (`getSnapshotBeforeUpdate` runs here);
   - *mutation:* insert, update and remove DOM nodes, detach old refs, run `useLayoutEffect` cleanups;
   - *layout:* swap the WIP tree to current, attach refs, run `useLayoutEffect` bodies and `componentDidMount` / `componentDidUpdate`.
5. **Paint.** The browser paints the new frame.
6. **Passive effects.** React runs `useEffect` cleanups from the previous render and then the new `useEffect` bodies, after paint. (If the commit came from a discrete event such as a click, React may flush them earlier, but they still run after the layout effects.)

```text
setState -> update queued with a lane -> root scheduled
  -> render phase: beginWork / completeWork, may restart
  -> commit: before mutation -> mutation -> layout (useLayoutEffect)
  -> browser paint
  -> useEffect cleanup, then useEffect body
```

Two follow-ups often come next:

- **"Is setState async?"** It is *deferred*, not async in the Promise sense. The value you read in the same handler is the snapshot from the current render. Use the updater form when the next value depends on the previous one, because the queued updaters run in order against the latest state:

```tsx
function handleTripleClick() {
  setCount(count + 1); // all three read the same snapshot, result: count + 1
  setCount(count + 1);
  setCount(count + 1);
}

function handleTripleClickFixed() {
  setCount((c) => c + 1); // updaters run in order: +1, +1, +1
  setCount((c) => c + 1);
  setCount((c) => c + 1);
}
```

- **"How do I read the DOM right after a state change?"** Wrap the update in `flushSync`. It forces React to render and commit before the next line runs:

```tsx
import { flushSync } from 'react-dom';

function addMessage(text: string) {
  flushSync(() => {
    setMessages((m) => [...m, text]);
  });
  // The new row is in the DOM now, so this scroll includes it.
  listRef.current!.scrollTop = listRef.current!.scrollHeight;
}
```

`flushSync` skips batching and blocks the main thread, so use it only for cases like this.

## Effect order across a parent and child

Effects run child first, then parent, within each phase. All layout effects across the tree run before any passive effect:

```text
Mount of <Parent><Child/></Parent>:
  render Parent, render Child
  Child  useLayoutEffect
  Parent useLayoutEffect
  -- paint --
  Child  useEffect
  Parent useEffect
```

On a re-render that changes both deps, each cleanup runs before its own new body, and React runs all the cleanups in a phase before any of that phase's new bodies. On unmount, only the cleanups run.

```knowledge-check
{ "questions": [
    { "id": "ip45-fe60-fiber-doublebuffer-q1", "type": "mcq",
      "prompt": "A transition render is halfway through building the work-in-progress tree when the user types a key. Why doesn't the half-built render ever show up on screen?",
      "options": [
        {"id":"a","text":"React hides the DOM until every render finishes"},
        {"id":"b","text":"The render phase only builds the work-in-progress fiber tree and touches no real DOM; the current tree still matches the screen, so React can throw the WIP tree away and handle the urgent update first"},
        {"id":"c","text":"The browser drops partial DOM mutations automatically"},
        {"id":"d","text":"Transitions are always finished before input events are handled"}
      ],
      "correct": "b",
      "explanation": "DOM mutations happen only in the commit phase. During render React works on the WIP tree, and the current tree (the one on screen) is untouched until the commit swaps the root pointer, so dropping the WIP tree leaves no trace." },
    { "id": "ip45-fe60-fiber-effectorder-q1", "type": "mcq",
      "prompt": "On the first mount of <Parent><Child/></Parent>, both components have a useLayoutEffect and a useEffect. Which order is correct?",
      "options": [
        {"id":"a","text":"Parent layout, Child layout, Parent effect, Child effect"},
        {"id":"b","text":"Child layout, Parent layout, paint, Child effect, Parent effect"},
        {"id":"c","text":"Child effect, Child layout, Parent effect, Parent layout"},
        {"id":"d","text":"Parent layout, paint, Parent effect, then the child's effects"}
      ],
      "correct": "b",
      "explanation": "Within each phase effects run child first. Layout effects run during commit, before paint; passive useEffect callbacks run after paint." }
] }
```
