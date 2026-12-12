---
kind: lesson
stable_key: interview-prep-45/note-fereact-jest-rtl-mechanics
course: interview-prep-45
section: frontend
section_title: Frontend
section_position: 12
title: 'Notes: Jest and RTL Mechanics: Matchers, Mocks, Timers and Snapshots'
position: 124
estimated_minutes: 20
source:
  - knowledge/frontend/react/07-testing-jest.md
  - knowledge/frontend/react/react-ecosystem.md
  - knowledge/frontend/react/08-interview-prep.md
---

React Testing covers the ideas: test behaviour, not implementation, the query priority, `userEvent` over `fireEvent`, MSW at the network boundary, and why coverage is not confidence. This lesson covers the day-to-day Jest mechanics those ideas rest on, which interviewers check with quick "how would you..." follow-ups: how test files are found, Arrange-Act-Assert, the equality matchers people mix up, the `jest-dom` matchers for attributes and values, `describe` with `skip`/`only`, setup and teardown order, mock functions and module mocks, fake timers for debounce and interval code, testing a custom hook with `renderHook`, snapshot tests and when they hurt, and watch-mode keys.

## The test pyramid in one table

| Kind | Scope | How many | Typical tools |
|---|---|---|---|
| Unit | One function or component in isolation | Many (dozens to hundreds) | Jest or Vitest, React Testing Library |
| Integration | Several units working together (a form plus its store plus its API layer) | Fewer | Same tools, with MSW for the network |
| End-to-end | A whole user flow in a real browser | A handful of critical paths | Playwright, Cypress |

Manual testing still has value because you see what the user sees, but it can't systematically cover every combination of states. Automated tests do that and run on every change.

## Where Jest looks, and the shape of a test

Jest picks up files named `*.test.js(x|ts|tsx)` or `*.spec.js(x|ts|tsx)`, and any file inside a `__tests__/` folder. Keep the test next to the code it tests. `test` (alias `it`), `expect` and `describe` are globals, so they need no import. With Vitest you either import them from `vitest` or turn on `globals: true`.

Every test follows **Arrange, Act, Assert**: render and set up (`userEvent.setup()`, mocks), perform the user action, then assert on what the user can see. The counter test in React Testing is the template; keep one behaviour per test so a failure name tells you what broke.

## Equality matchers people mix up

| Matcher | Compares | Use for |
|---|---|---|
| `toBe(x)` | `Object.is` (same value, or same reference for objects) | Primitives |
| `toEqual(x)` | Recursive structural equality. Ignores `undefined` properties and does not check class types | Plain objects and arrays |
| `toStrictEqual(x)` | Like `toEqual`, but `undefined` properties, sparse array holes and class types must also match | When the exact shape matters |

```js
expect({ a: 1 }).toBe({ a: 1 });                       // fails: two different objects
expect({ a: 1 }).toEqual({ a: 1 });                     // passes
expect({ a: 1, b: undefined }).toEqual({ a: 1 });       // passes
expect({ a: 1, b: undefined }).toStrictEqual({ a: 1 }); // fails
expect(0.1 + 0.2).toBeCloseTo(0.3);                     // floats: never toBe
```

## jest-dom matchers for the DOM

`@testing-library/jest-dom` adds DOM-aware matchers. They give much clearer failure messages than checking `element.value` or `className` by hand.

```jsx
// <label htmlFor="userId">User name</label>
// <input type="text" placeholder="Enter user name" name="username"
//        id="userId" defaultValue="guest" />
test("username input has the expected attributes", () => {
  render(<ProfileForm />);
  const input = screen.getByRole("textbox", { name: /user name/i });

  expect(input).toHaveAttribute("name", "username");
  expect(input).toHaveAttribute("type", "text");
  expect(input).toHaveValue("guest");
  expect(input).toBeEnabled();
  expect(screen.getByPlaceholderText("Enter user name")).toBe(input);
});
```

Others you will use all the time: `toBeInTheDocument`, `toBeVisible`, `toBeDisabled`, `toBeChecked`, `toHaveTextContent`, `toHaveClass`, `toHaveFocus`, `toHaveAccessibleName`. For an image or an icon with a `title` and no better accessible name, `getByTitle` is the fallback query.

A gotcha that shows up while writing such a fixture: `<input value="guest" />` with no `onChange` makes React warn that you rendered a read-only controlled field. For a fixed starting value use `defaultValue` (uncontrolled), or add `readOnly` if the field really is read-only.

## Grouping, focusing and skipping

```js
describe("CartSummary", () => {
  test("shows the item count", () => { /* ... */ });

  describe("when the cart is empty", () => {   // nesting is allowed
    test("shows the empty message", () => { /* ... */ });
  });
});

describe.skip("flaky group", () => {});   // reported as skipped, not run
describe.only("focused group", () => {}); // only `.only` blocks in this file run
test.skip("not ready yet", () => {});
test.only("debug just this one", () => {});
test.todo("handles a network timeout");    // a reminder that shows in the report
```

`.only` is for local debugging. A committed `.only` silently turns off every other test in the file. Many teams add an ESLint rule (`jest/no-focused-tests`) to fail CI on it.

## Setup and teardown, and their order

```js
beforeAll(() => {});   // once, before the first test in this file or describe block
beforeEach(() => {});  // before every test
afterEach(() => {});   // after every test
afterAll(() => {});    // once, after the last test
```

With nested `describe` blocks, `before*` hooks run outside-in and `after*` hooks run inside-out:

```js
beforeEach(() => console.log("outer before"));
afterEach(() => console.log("outer after"));

describe("inner", () => {
  beforeEach(() => console.log("inner before"));
  afterEach(() => console.log("inner after"));
  test("t", () => console.log("test"));
});
// outer before → inner before → test → inner after → outer after
```

Put expensive one-time work (starting an MSW server) in `beforeAll`. Put anything that must be fresh per test (resetting mocks, clearing `localStorage`) in `beforeEach` or `afterEach`, so tests can't leak state into each other. React Testing Library unmounts rendered trees after each test automatically when the test runner exposes `afterEach` globally.

## Mock functions and module mocks

`jest.fn()` creates a function that records its calls and can be told what to return:

```js
const onSave = jest.fn();
onSave("a", 1);
expect(onSave).toHaveBeenCalledTimes(1);
expect(onSave).toHaveBeenCalledWith("a", 1);

const getPrice = jest.fn()
  .mockReturnValueOnce(10)   // first call
  .mockReturnValue(20);      // every later call

const fetchUser = jest.fn().mockResolvedValueOnce({ id: 1, name: "Ana" }); // async success
const fetchFail = jest.fn().mockRejectedValueOnce(new Error("500"));       // async failure
```

To replace a whole module, for example an API client, use `jest.mock`. Jest hoists the call above the imports, so the component under test receives the mock:

```js
import { getProducts } from "./api";
import ProductList from "./ProductList";

jest.mock("./api"); // every export becomes a jest.fn()

test("renders products from the API", async () => {
  getProducts.mockResolvedValueOnce([{ id: 1, name: "Lamp" }]);
  render(<ProductList />);
  expect(await screen.findByText("Lamp")).toBeInTheDocument();
});
```

`jest.spyOn(object, "method")` wraps an existing method so you can watch it or override it, then put it back:

```js
// silence an expected error log, and assert that it happened
const spy = jest.spyOn(console, "error").mockImplementation(() => {});
// ... render something that logs an error ...
expect(spy).toHaveBeenCalled();
spy.mockRestore(); // or call jest.restoreAllMocks() in afterEach
```

Prefer MSW for network calls, as React Testing explains. Use `jest.mock` for your own modules that are slow or non-deterministic (analytics, a date helper). Don't assign `global.fetch = jest.fn()` by hand: nothing ever restores it. (Note that `jest-environment-jsdom` does not provide `fetch` or `Response` at all, which is one more reason MSW plus a fetch polyfill is the usual setup.)

## Fake timers: testing debounce and intervals without waiting

A test that waits a real second per tick is slow and flaky. Fake timers let you move the clock forward on demand:

```jsx
import { render, screen, act } from "@testing-library/react";
import userEvent from "@testing-library/user-event";

beforeEach(() => jest.useFakeTimers());
afterEach(() => jest.useRealTimers());

test("debounced search calls the API once, after typing stops", async () => {
  const search = jest.fn();
  // userEvent itself waits between keystrokes, so it must advance the fake clock too
  const user = userEvent.setup({ advanceTimers: jest.advanceTimersByTime });
  render(<SearchBox onSearch={search} delay={300} />);

  await user.type(screen.getByRole("searchbox"), "lamp");
  expect(search).not.toHaveBeenCalled();

  act(() => jest.advanceTimersByTime(300));
  expect(search).toHaveBeenCalledTimes(1);
  expect(search).toHaveBeenCalledWith("lamp");
});
```

Wrap clock advances in `act` when they trigger React state updates, so React flushes the updates before you assert. Forgetting `advanceTimers` in `userEvent.setup` is the classic reason such a test hangs until it times out.

## Testing a custom hook directly

Most hooks are best tested through a component that uses them. For a reusable hook with no UI, `renderHook` (built into `@testing-library/react` since v13.1; before that it lived in `@testing-library/react-hooks`) renders it inside a throwaway component:

```js
import { renderHook, act } from "@testing-library/react";
import useCounter from "./useCounter";

test("useCounter increments", () => {
  const { result } = renderHook(() => useCounter(5));
  act(() => result.current.increment());
  expect(result.current.count).toBe(6);
});
```

Always read `result.current` after `act`. A value you destructured earlier is a stale snapshot of an older render.

## Snapshot tests, and when they hurt

```jsx
test("Badge renders consistently", () => {
  const { asFragment } = render(<Badge tone="success">Paid</Badge>);
  expect(asFragment()).toMatchSnapshot();
});
```

The first run writes the serialized output to `__snapshots__/Badge.test.jsx.snap`. Later runs diff against it and fail on any change. After an intentional change, update with `u` in watch mode or `jest -u`. `toMatchInlineSnapshot()` writes the snapshot into the test file itself, which keeps it small and visible in review.

Snapshots fit small, stable, presentational output: a formatter's result, a design-system primitive. They go wrong on large components. Every unrelated markup change breaks them, reviewers stop reading 300-line snapshot diffs, and people press `u` by habit, so the test ends up asserting "whatever it renders today." A targeted assertion (`toHaveTextContent`, `toHaveAttribute`) says what actually matters.

## Running tests and watch mode

- `npm test` in a Create React App or Jest setup starts **watch mode**, which re-runs only the tests related to files changed since the last commit.
- Watch keys: `a` run all, `f` run only failed tests, `p` filter by file name pattern, `t` filter by test name pattern, `u` update failing snapshots, `Enter` re-run, `q` quit.
- One file: `npm test -- Button.test.jsx`. One test by name: `npx jest -t "shows the empty message"`.
- Coverage report: `npx jest --coverage`.

```knowledge-check
{ "questions": [
    { "id": "ip45-fereact-jest-fake-timers-q1", "type": "mcq",
      "prompt": "A test enables jest.useFakeTimers(), then calls await userEvent.setup().type(input, 'lamp'). The test hangs until it times out. What is the fix?",
      "options": [
        {"id":"a","text":"Switch to fireEvent.change, because userEvent cannot be used with fake timers"},
        {"id":"b","text":"Create the user with userEvent.setup({ advanceTimers: jest.advanceTimersByTime }), because userEvent waits between keystrokes on the clock that is now frozen"},
        {"id":"c","text":"Add a real setTimeout of 1000 ms before the assertion"},
        {"id":"d","text":"Call jest.runAllTimers() before render"}
      ],
      "correct": "b",
      "explanation": "userEvent inserts small delays between key events. With fake timers those delays never elapse unless userEvent is told how to advance the fake clock." },
    { "id": "ip45-fereact-jest-equality-q1", "type": "mcq",
      "prompt": "expect(result).toBe({ id: 1 }) fails even though result is { id: 1 }. Why?",
      "options": [
        {"id":"a","text":"toBe uses Object.is, which compares object references, and the literal in the test is a different object; use toEqual"},
        {"id":"b","text":"toBe only works with strings"},
        {"id":"c","text":"The result has a hidden undefined property"},
        {"id":"d","text":"toBe needs await"}
      ],
      "correct": "a",
      "explanation": "toBe checks identity. Two separately created objects are never identical, so structural comparison needs toEqual or toStrictEqual." }
] }
```
