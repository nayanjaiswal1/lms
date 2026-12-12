---
kind: lesson
stable_key: interview-prep-45/note-fe60-jest-rtl-async-hooks-toolkit
course: interview-prep-45
section: frontend
section_title: Frontend
section_position: 12
title: 'Notes: Jest and RTL Toolkit: Mocks, Async UI, Hooks and act()'
position: 163
estimated_minutes: 20
source:
  - learning/interview-prep-60days/day43-react-testing.md
  - learning/interview-prep-60days/day45-frontend-mock.md
---

React Testing covers the philosophy, query priority and MSW. The Jest and RTL mechanics notes cover the pyramid, matchers, `jest.fn`/`jest.mock`/`spyOn`, fake timers with `userEvent`, basic `renderHook` and snapshots. This lesson fills the remaining gaps that come up when you write async React tests: how the three mock resets differ, typed module mocks, what each query family does with several matches, testing a loading state, `waitFor` vs `findBy`, the `act()` warning, and `renderHook` for async hooks and hooks that need a provider. Examples use Jest. In Vitest, swap `jest.` for `vi.`; the API is the same.

## Mock functions and the three resets

Interviewers often ask how the three resets differ:

| Method | Clears recorded calls | Removes mocked implementation | Restores the original (spyOn only) |
|---|---|---|---|
| `mockClear()` / `jest.clearAllMocks()` | yes | no | no |
| `mockReset()` / `jest.resetAllMocks()` | yes | yes | no |
| `mockRestore()` / `jest.restoreAllMocks()` | yes | yes | yes |

Set `clearMocks: true` (or `restoreMocks: true`) in the Jest config instead of remembering a `beforeEach`. Otherwise a `mockResolvedValueOnce` left over from one test can make the next one pass for the wrong reason.

## Mocking a module, with types

When a component imports an API helper, mock the module and get a typed handle on it:

```tsx
import { loginUser } from '../api/auth';
jest.mock('../api/auth'); // hoisted above the imports; every export becomes a jest.fn()

const mockLoginUser = jest.mocked(loginUser); // typed: mockResolvedValueOnce knows the return shape

it('calls onSuccess with the token', async () => {
  const user = userEvent.setup();
  const onSuccess = jest.fn();
  mockLoginUser.mockResolvedValueOnce({ token: 'abc' });

  render(<LoginForm onSuccess={onSuccess} />);
  await user.type(screen.getByLabelText(/email/i), 'a@b.co');
  await user.type(screen.getByLabelText(/password/i), 'secret1');
  await user.click(screen.getByRole('button', { name: /log in/i }));

  expect(mockLoginUser).toHaveBeenCalledWith({ email: 'a@b.co', password: 'secret1' });
  await waitFor(() => expect(onSuccess).toHaveBeenCalledWith('abc'));
});
```

In plain JavaScript you call `loginUser.mockResolvedValueOnce(...)` directly. In TypeScript that fails to compile, because `loginUser` still has its original type; `jest.mocked()` returns the same function typed as a mock. Keep in mind that a module mock replaces your request code, so a bug inside `loginUser` itself (wrong URL, bad error parsing) goes unnoticed; that is the case for MSW in integration tests.

## Query families: the full rules

| Query | 0 matches | 1 match | more than 1 | Async |
|---|---|---|---|---|
| `getBy*` | throws | element | **throws** | no |
| `queryBy*` | `null` | element | **throws** | no |
| `findBy*` | rejects after timeout | element | rejects | yes, retries until a match or the timeout (default 1000 ms) |
| `getAllBy*` | throws | `[el]` | array | no |
| `queryAllBy*` | `[]` | `[el]` | array | no |
| `findAllBy*` | rejects after timeout | `[el]` | array | yes |

Two traps: a single-element query throws when it finds *several* matches (use the `All` variant or make the query more specific with `{ name: ... }`), and `queryBy*` is only for asserting absence. For presence, `getBy*` gives a better error message, because it prints the current DOM.

## Testing the loading state

To assert what the UI shows *while* a request is in flight, give the mock a promise that never settles:

```tsx
it('disables the button while logging in', async () => {
  const user = userEvent.setup();
  mockLoginUser.mockImplementation(() => new Promise(() => {})); // stays pending

  render(<LoginForm onSuccess={jest.fn()} />);
  await user.type(screen.getByLabelText(/email/i), 'a@b.co');
  await user.type(screen.getByLabelText(/password/i), 'secret1');
  await user.click(screen.getByRole('button', { name: /log in/i }));

  expect(screen.getByRole('button', { name: /logging in/i })).toBeDisabled();
});
```

If you need to check the loading state *and* then the result, use a deferred promise that you resolve yourself:

```ts
let resolve!: (v: { token: string }) => void;
mockLoginUser.mockImplementation(() => new Promise((r) => { resolve = r; }));
// ...click submit, assert the spinner...
resolve({ token: 'abc' });
expect(await screen.findByText(/welcome/i)).toBeInTheDocument();
```

## Waiting: findBy, waitFor, waitForElementToBeRemoved

```ts
// An element will appear:
const toast = await screen.findByRole('status');

// Something that isn't an element appearing, such as a mock being called:
await waitFor(() => expect(onSuccess).toHaveBeenCalledWith('abc'));

// A spinner will go away:
await waitForElementToBeRemoved(() => screen.queryByText(/loading/i));
```

Rules for `waitFor`: put **one assertion** inside it, and no side effects. `waitFor` calls the callback repeatedly, so a click inside it runs many times. Assertions after the `await` don't need to be inside it.

## The act() warning

"An update to X inside a test was not wrapped in act(...)" means React state changed when the test wasn't waiting for it, usually because a promise resolved after the test's last `await`. The assertions may have run against an older DOM.

Fixes, in order of preference:

1. Wait for the final UI state: `await screen.findBy...` or `await waitFor(...)`. RTL wraps these in `act` for you.
2. `await` every `userEvent` call (v14's `setup()` API returns promises).
3. For a hook test that triggers an update directly, wrap the call yourself: `act(() => result.current.increment())`, or `await act(async () => { await result.current.load(); })`.

Don't silence the warning. It usually points at a real ordering bug in the test.

## Testing a custom hook with renderHook

```tsx
import { renderHook, waitFor, act } from '@testing-library/react';

it('loads a user', async () => {
  mockFetchUser.mockResolvedValueOnce({ id: 1, name: 'Asha' });
  const { result } = renderHook(() => useUser(1));

  expect(result.current.loading).toBe(true);
  await waitFor(() => expect(result.current.loading).toBe(false));
  expect(result.current.data).toEqual({ id: 1, name: 'Asha' });
});

// A hook that needs context: pass a wrapper.
function createWrapper() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return ({ children }: { children: React.ReactNode }) => (
    <QueryClientProvider client={client}>{children}</QueryClientProvider>
  );
}

it('loads products', async () => {
  const { result } = renderHook(() => useProducts('shoes'), { wrapper: createWrapper() });
  await waitFor(() => expect(result.current.isSuccess).toBe(true));
});
```

Create a **new** `QueryClient` for each test, so cached data from one test can't leak into the next, but create it once per test, outside the wrapper component. Writing `client={new QueryClient()}` inside the wrapper builds a fresh, empty cache every time the wrapper re-renders. Turn `retry` off so a failing request errors immediately instead of after three backoff retries.

## Changing a hook's arguments with rerender

To test how a hook reacts when its input changes, pass `initialProps` and call `rerender` with new props. With fake timers this tests a debounce hook in a few lines:

```tsx
it('updates only after the delay', () => {
  jest.useFakeTimers();
  const { result, rerender } = renderHook(
    ({ value }) => useDebounce(value, 300),
    { initialProps: { value: 'a' } },
  );

  rerender({ value: 'ab' });
  expect(result.current).toBe('a');                     // not yet

  act(() => { jest.advanceTimersByTime(299); });
  expect(result.current).toBe('a');                     // still not yet

  act(() => { jest.advanceTimersByTime(1); });
  expect(result.current).toBe('ab');                    // now
  jest.useRealTimers();
});
```

Calling `renderHook(() => useDebounce('ab', 300))` a second time would not test this. It mounts a brand-new hook instance, with fresh state and no pending timer.

```knowledge-check
{ "questions": [
    { "id": "ip45-fe60-test-reset-q1", "type": "mcq",
      "prompt": "A test uses jest.spyOn(Date, 'now').mockReturnValue(0). Which cleanup makes Date.now return real timestamps again in later tests?",
      "options": [
        {"id":"a","text":"mockClear(), because it clears the spy"},
        {"id":"b","text":"mockRestore() (or restoreMocks: true in the config), because only restore puts the original method back; clear only wipes recorded calls and reset only removes the mocked implementation"},
        {"id":"c","text":"jest.useRealTimers()"},
        {"id":"d","text":"Nothing, spies are removed automatically after each test"}
      ],
      "correct": "b",
      "explanation": "mockClear wipes call records, mockReset also removes the implementation (the spy then returns undefined), and only mockRestore reinstates the original Date.now." },
    { "id": "ip45-fe60-test-multiple-q1", "type": "mcq",
      "prompt": "A page renders two buttons labelled 'Delete'. What does screen.queryByRole('button', { name: 'Delete' }) do?",
      "options": [
        {"id":"a","text":"Returns the first button"},
        {"id":"b","text":"Returns null"},
        {"id":"c","text":"Throws, because single-element queries (getBy and queryBy) throw when more than one element matches"},
        {"id":"d","text":"Returns an array of both"}
      ],
      "correct": "c",
      "explanation": "queryBy returns null only for zero matches. With several matches it throws, like getBy. Use queryAllByRole, or make the query more specific, for example by scoping with within()." }
] }
```
