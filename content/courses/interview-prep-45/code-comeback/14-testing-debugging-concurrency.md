---
kind: quiz
id_key: interview-prep-45/code-comeback/testing-debugging-concurrency
course: interview-prep-45
section: code-comeback
section_title: "100-Day Code Comeback"
section_position: 100
section_group: Personal practice
title: "Code Comeback — Testing, Debugging & Concurrency"
position: 14
estimated_minutes: 420
source:
  - "100-Day Coding Comeback Plan (user supplied)"
pass_percentage: 70
duration_minutes: 420
questions:
  - id_key: d78-pytest-lru
    type: coding
    difficulty: intermediate
    points: 5
    prompt: |-
      **Day 78 — Write tests that catch broken LRU caches.** An LRU cache of `capacity` entries evicts the least recently used key when full. Both `get` (a hit) and `put` (new key or update of an existing key) count as a use. `get` of a missing key returns `None`.

      Fill in `CASES`, a list of test cases for the harness below. Each case is `{"name": str, "capacity": int, "ops": [...], "expected": [...]}` where `ops` are `["put", key, value]` or `["get", key]`, and `expected` is the result of every `get`, in order.

      How it is judged: stdin is the name of one implementation, as a JSON string. For `"correct"` all of your cases must pass (output `ALL PASS`); for every other name at least one case must fail (output `CAUGHT`; `MISSED` means the bug slips through your tests). Run shows the visible implementations, Submit adds the hidden ones, so write cases that catch bugs you have not seen.

      Visible implementations: `correct`, `get-no-refresh`, `put-update-no-refresh`, `evict-newest`. Hidden ones include a wrong capacity bound and an update that is ignored.
    languages: [python]
    starter_code:
      python: |
        # ===== YOUR CODE: fill in the test table =====
        # Each case: {"name": str, "capacity": int, "ops": [...], "expected": [...]}
        #   ops: ["put", key, value] or ["get", key]
        #   expected: the result of every "get" in order (None for a miss)
        CASES = [
            # {"name": "example", "capacity": 1, "ops": [["put", "a", 1], ["get", "a"]], "expected": [1]},
        ]

        # ===== HARNESS (provided: do not edit below this line) =====
        import json
        import sys

        def report(name, failed):
            if name == "correct":
                print("FALSE FAILURE " + " ".join(failed) if failed else "ALL PASS")
            else:
                print("CAUGHT" if failed else "MISSED")

        from collections import OrderedDict


        class LRU:
            def __init__(self, capacity):
                self.capacity = capacity
                self.d = OrderedDict()

            def get(self, key):
                if key not in self.d:
                    return None
                self.d.move_to_end(key)
                return self.d[key]

            def put(self, key, value):
                if key in self.d:
                    self.d.move_to_end(key)
                self.d[key] = value
                while len(self.d) > self.capacity:
                    self.d.popitem(last=False)


        class GetNoRefresh(LRU):
            def get(self, key):
                return self.d.get(key)


        class PutUpdateNoRefresh(LRU):
            def put(self, key, value):
                if key in self.d:
                    self.d[key] = value
                    return
                super().put(key, value)


        class EvictNewest(LRU):
            def put(self, key, value):
                if key in self.d:
                    self.d.move_to_end(key)
                self.d[key] = value
                while len(self.d) > self.capacity:
                    self.d.popitem(last=True)


        class CapacityOffByOne(LRU):
            def __init__(self, capacity):
                super().__init__(capacity + 1)


        class UpdateIgnored(LRU):
            def put(self, key, value):
                if key in self.d:
                    return
                super().put(key, value)


        IMPLS = {
            "correct": LRU,
            "get-no-refresh": GetNoRefresh,
            "put-update-no-refresh": PutUpdateNoRefresh,
            "evict-newest": EvictNewest,
            "capacity-off-by-one": CapacityOffByOne,
            "update-ignored": UpdateIgnored,
        }


        def run_case(cls, case):
            cache = cls(case["capacity"])
            out = []
            for op in case["ops"]:
                if op[0] == "put":
                    cache.put(op[1], op[2])
                else:
                    out.append(cache.get(op[1]))
            return out


        def main():
            name = json.loads(sys.stdin.read())
            failed = []
            for case in CASES:
                try:
                    ok = run_case(IMPLS[name], case) == case["expected"]
                except Exception:
                    ok = False
                if not ok:
                    failed.append(case["name"])
            report(name, failed)


        main()
    test_cases:
      - stdin: "\"correct\""
        expected: "ALL PASS"
        hidden: false
        weight: 1
      - stdin: "\"get-no-refresh\""
        expected: "CAUGHT"
        hidden: false
        weight: 1
      - stdin: "\"put-update-no-refresh\""
        expected: "CAUGHT"
        hidden: false
        weight: 1
      - stdin: "\"evict-newest\""
        expected: "CAUGHT"
        hidden: false
        weight: 1
      - stdin: "\"capacity-off-by-one\""
        expected: "CAUGHT"
        hidden: true
        weight: 1
      - stdin: "\"update-ignored\""
        expected: "CAUGHT"
        hidden: true
        weight: 1
    explanation: "A good table has one case per behaviour: eviction order, get refreshes recency, update refreshes recency, update replaces the value. Each mutant breaks exactly one of these, so a case that mixes several behaviours points to the wrong culprit when it fails."
  - id_key: d78-pytest-ratelimiter
    type: coding
    difficulty: intermediate
    points: 5
    prompt: |-
      **Day 78 — Write tests that catch broken rate limiters.** `allow(user, now)` implements a per-user sliding window: a request at time `now` is allowed if fewer than `limit` allowed requests by that user fall in the half-open window `(now - window, now]`. Denied requests are not recorded.

      Fill in `CASES`: each case is `{"name": str, "limit": int, "window": int, "calls": [[ts, user], ...], "expected": [bool, ...]}`, with one expected boolean per call. Timestamps are non-decreasing integers.

      How it is judged: stdin is the name of one implementation, as a JSON string. For `"correct"` all of your cases must pass (output `ALL PASS`); for every other name at least one case must fail (output `CAUGHT`; `MISSED` means the bug slips through your tests). Run shows the visible implementations, Submit adds the hidden ones, so write cases that catch bugs you have not seen.

      Visible implementations: `correct`, `boundary-inclusive`, `global-counter`. Hidden ones include a limiter that records denied requests and one that allows one request too many.
    languages: [python]
    starter_code:
      python: |
        # ===== YOUR CODE: fill in the test table =====
        # Each case: {"name": str, "limit": int, "window": int, "calls": [[ts, user], ...], "expected": [bool, ...]}
        CASES = [
            # {"name": "example", "limit": 1, "window": 10, "calls": [[0, "a"]], "expected": [True]},
        ]

        # ===== HARNESS (provided: do not edit below this line) =====
        import json
        import sys

        def report(name, failed):
            if name == "correct":
                print("FALSE FAILURE " + " ".join(failed) if failed else "ALL PASS")
            else:
                print("CAUGHT" if failed else "MISSED")


        class SlidingWindow:
            def __init__(self, limit, window):
                self.limit = limit
                self.window = window
                self.log = {}

            def _key(self, user):
                return user

            def allow(self, user, now):
                log = self.log.setdefault(self._key(user), [])
                log[:] = [t for t in log if t > now - self.window]
                if len(log) < self.limit:
                    log.append(now)
                    return True
                return False


        class BoundaryInclusive(SlidingWindow):
            def allow(self, user, now):
                log = self.log.setdefault(user, [])
                log[:] = [t for t in log if t >= now - self.window]
                if len(log) < self.limit:
                    log.append(now)
                    return True
                return False


        class GlobalCounter(SlidingWindow):
            def _key(self, user):
                return "all"


        class CountDenied(SlidingWindow):
            def allow(self, user, now):
                log = self.log.setdefault(user, [])
                log[:] = [t for t in log if t > now - self.window]
                ok = len(log) < self.limit
                log.append(now)
                return ok


        class OffByOneLimit(SlidingWindow):
            def __init__(self, limit, window):
                super().__init__(limit + 1, window)


        IMPLS = {
            "correct": SlidingWindow,
            "boundary-inclusive": BoundaryInclusive,
            "global-counter": GlobalCounter,
            "count-denied": CountDenied,
            "off-by-one-limit": OffByOneLimit,
        }


        def main():
            name = json.loads(sys.stdin.read())
            failed = []
            for case in CASES:
                try:
                    rl = IMPLS[name](case["limit"], case["window"])
                    ok = [rl.allow(user, ts) for ts, user in case["calls"]] == case["expected"]
                except Exception:
                    ok = False
                if not ok:
                    failed.append(case["name"])
            report(name, failed)


        main()
    test_cases:
      - stdin: "\"correct\""
        expected: "ALL PASS"
        hidden: false
        weight: 1
      - stdin: "\"boundary-inclusive\""
        expected: "CAUGHT"
        hidden: false
        weight: 1
      - stdin: "\"global-counter\""
        expected: "CAUGHT"
        hidden: false
        weight: 1
      - stdin: "\"count-denied\""
        expected: "CAUGHT"
        hidden: true
        weight: 1
      - stdin: "\"off-by-one-limit\""
        expected: "CAUGHT"
        hidden: true
        weight: 1
    explanation: "Boundary bugs need a call exactly `window` after an earlier one. 'Denied calls do not count' needs a denied call between two allowed ones, spaced so the wrongly recorded denial would still be inside the window."
  - id_key: d78-fixture-scope
    type: mcq
    difficulty: intermediate
    points: 2
    prompt: |-
      A pytest fixture is declared `@pytest.fixture(scope="module")` and returns a new empty list. Two tests in the same file each append one item and assert the list has length 1. What happens?
    multiple: false
    options:
      - text: "Whichever test runs second fails, because both receive the same list object."
        correct: true
      - text: "Both pass, because every test receives a fresh list."
        correct: false
      - text: "Both fail, because module-scoped fixtures cannot return mutable objects."
        correct: false
      - text: "pytest raises an error at collection, because the scope is not valid for a list."
        correct: false
    explanation: "The fixture scope is the isolation boundary. With `scope=\"module\"` the setup runs once and the list is shared, so state leaks between tests. The default function scope builds a new list per test."
  - id_key: d78-parametrize
    type: mcq
    difficulty: beginner
    points: 2
    prompt: |-
      You have 12 input/expected pairs for one function. Why is `@pytest.mark.parametrize` better than a `for` loop with an `assert` inside a single test?
    multiple: false
    options:
      - text: "It makes the function under test run faster."
        correct: false
      - text: "It removes the need for `assert` statements."
        correct: false
      - text: "Each pair is collected and reported as its own test, so one failing pair does not stop the others and the failure names the exact input."
        correct: true
      - text: "It runs the pairs in parallel threads."
        correct: false
    explanation: "A loop stops at the first failing assert and reports one test. Parametrize generates one test per pair, each with its own id and result."
  - id_key: d79-mock-fetch
    type: coding
    difficulty: advanced
    points: 6
    prompt: |-
      **Day 79 — Test a weather client with mocks.** The function under test is `weather(city)`. It must:
      - call `api.fetch_json("https://api.example.test/weather?city=<city>", timeout=5)`;
      - on `ConnectionError`, retry; make at most 3 attempts in total, then raise `ServiceUnavailable(city)`;
      - on success return `"<city>: <temp>C"` using `data["temp"]`.

      You never call the real network: patch `api.fetch_json` with `unittest.mock.patch.object`. Write test functions with the signature `def test_x(weather, api)` and put them in the `TESTS` list. The harness calls each one with the implementation under test and the shared `api` object.

      How it is judged: stdin is the name of one implementation, as a JSON string. For `"correct"` all of your cases must pass (output `ALL PASS`); for every other name at least one case must fail (output `CAUGHT`; `MISSED` means the bug slips through your tests). Run shows the visible implementations, Submit adds the hidden ones, so write cases that catch bugs you have not seen.

      Visible implementations: `correct`, `wrong-url`, `no-timeout`, `no-retry`, `retry-4`. Hidden ones include a version that swallows the final error and one that formats the wrong unit.
    languages: [python]
    starter_code:
      python: |
        from unittest import mock

        # ===== YOUR CODE: write test functions and list them in TESTS =====
        # Each test is `def test_something(weather, api)`. Use mock.patch.object(api, "fetch_json", ...)
        # and plain `assert` (or raise AssertionError). ServiceUnavailable is defined by the harness.
        # A test that raises any exception counts as failed.
        TESTS = []

        # ===== HARNESS (provided: do not edit below this line) =====
        import json
        import sys
        import types

        def report(name, failed):
            if name == "correct":
                print("FALSE FAILURE " + " ".join(failed) if failed else "ALL PASS")
            else:
                print("CAUGHT" if failed else "MISSED")


        class ServiceUnavailable(Exception):
            pass


        def _no_network(url, timeout=5):
            raise RuntimeError("real network call: patch api.fetch_json in your test")


        api = types.SimpleNamespace(fetch_json=_no_network)
        URL = "https://api.example.test/weather?city={}"


        def make_weather(url=URL, timeout=True, tries=3, swallow=False, unit="C"):
            def weather(city):
                for _ in range(tries):
                    try:
                        if timeout:
                            data = api.fetch_json(url.format(city), timeout=5)
                        else:
                            data = api.fetch_json(url.format(city))
                    except ConnectionError:
                        continue
                    return f"{city}: {data['temp']}{unit}"
                if swallow:
                    return f"{city}: unavailable"
                raise ServiceUnavailable(city)
            return weather


        IMPLS = {
            "correct": make_weather(),
            "wrong-url": make_weather(url="https://api.example.test/forecast?city={}"),
            "no-timeout": make_weather(timeout=False),
            "no-retry": make_weather(tries=1),
            "retry-4": make_weather(tries=4),
            "swallow": make_weather(swallow=True),
            "wrong-unit": make_weather(unit="F"),
        }


        def main():
            name = json.loads(sys.stdin.read())
            failed = []
            for test in TESTS:
                try:
                    test(IMPLS[name], api)
                except Exception:
                    failed.append(test.__name__)
            report(name, failed)


        main()
    test_cases:
      - stdin: "\"correct\""
        expected: "ALL PASS"
        hidden: false
        weight: 1
      - stdin: "\"wrong-url\""
        expected: "CAUGHT"
        hidden: false
        weight: 1
      - stdin: "\"no-timeout\""
        expected: "CAUGHT"
        hidden: false
        weight: 1
      - stdin: "\"no-retry\""
        expected: "CAUGHT"
        hidden: false
        weight: 1
      - stdin: "\"retry-4\""
        expected: "CAUGHT"
        hidden: false
        weight: 1
      - stdin: "\"swallow\""
        expected: "CAUGHT"
        hidden: true
        weight: 1
      - stdin: "\"wrong-unit\""
        expected: "CAUGHT"
        hidden: true
        weight: 1
    explanation: "`assert_called_once_with` pins both the URL and the timeout in one assertion. `side_effect` with a list scripts a sequence of failures then success. The give-up test needs `call_count == 3` to catch both too few and too many attempts, and the try/except/else form is what `pytest.raises` does for you."
  - id_key: d79-patch-where-used
    type: mcq
    difficulty: advanced
    points: 3
    prompt: |-
      `orders.py` contains `from payments import charge` and calls `charge(order)`. A test does `mock.patch("payments.charge")` but the real `charge` still runs. Why, and what is the fix?
    multiple: false
    options:
      - text: "`orders` already bound its own name `charge` at import time; patch `orders.charge`, the name where it is looked up."
        correct: true
      - text: "`mock.patch` only works on classes; wrap `charge` in a class first."
        correct: false
      - text: "The patch must be started before Python imports `payments` for the first time in the process."
        correct: false
      - text: "`from ... import` copies the function so it cannot be patched; call `payments.charge` through `importlib` instead."
        correct: false
    explanation: "Patch the name in the namespace of the code under test. `from payments import charge` creates a separate reference inside `orders`, so replacing `payments.charge` leaves it untouched."
  - id_key: d79-permission-test
    type: mcq
    difficulty: intermediate
    points: 3
    prompt: |-
      A DRF endpoint `POST /api/courses/` requires the `course.create` permission. Which test proves the permission is actually enforced?
    multiple: false
    options:
      - text: "Authenticate as an admin, expect 201, and assert the response body contains the course title."
        correct: false
      - text: "Send the request without a body and expect 400."
        correct: false
      - text: "Authenticate as a user without the permission, expect 403, and assert no course row was created."
        correct: true
      - text: "Call the serializer directly with valid data and assert `is_valid()` is true."
        correct: false
    explanation: "The happy path passes whether or not the permission check exists. Only an authenticated user who lacks the permission, a 403, and an unchanged database show the check works."
  - id_key: d80-debounce
    type: coding
    difficulty: advanced
    points: 5
    prompt: |-
      **Day 80 — Test a debounce helper with a fake clock.** `debounce(fn, delay, clock)` returns a wrapper. Every call to the wrapper cancels the pending timer and schedules a new one `delay` ms later; when a timer finally fires, `fn` is called once with the arguments of the **last** wrapper call (trailing edge, no leading call).

      The harness supplies `FakeClock` with `set_timeout(fn, delay)`, `clear_timeout(id)` and `advance(ms)`. Time only moves when you call `advance`, so tests are instant and deterministic. Write test functions `def test_x(debounce, FakeClock)` and list them in `TESTS`.

      How it is judged: stdin is the name of one implementation, as a JSON string. For `"correct"` all of your cases must pass (output `ALL PASS`); for every other name at least one case must fail (output `CAUGHT`; `MISSED` means the bug slips through your tests). Run shows the visible implementations, Submit adds the hidden ones, so write cases that catch bugs you have not seen.

      Visible implementations: `correct`, `no-reset`, `first-args`. Hidden ones include a leading-edge debounce and one that fires a millisecond early.
    languages: [python]
    starter_code:
      python: |
        # ===== YOUR CODE: write test functions and list them in TESTS =====
        # Each test is `def test_something(debounce, FakeClock)`.
        #   clock = FakeClock()            # clock.advance(ms) runs due timers; clock.now is the current time
        #   fn = debounce(callback, 100, clock)   # delay in ms; calling fn(*args) debounces callback(*args)
        # Record callback calls in a list and assert on it. A test that raises any exception counts as failed.
        TESTS = []

        # ===== HARNESS (provided: do not edit below this line) =====
        import json
        import sys

        def report(name, failed):
            if name == "correct":
                print("FALSE FAILURE " + " ".join(failed) if failed else "ALL PASS")
            else:
                print("CAUGHT" if failed else "MISSED")


        class FakeClock:
            def __init__(self):
                self.now = 0
                self._timers = {}
                self._next = 1

            def set_timeout(self, fn, delay):
                tid = self._next
                self._next += 1
                self._timers[tid] = (self.now + delay, tid, fn)
                return tid

            def clear_timeout(self, tid):
                self._timers.pop(tid, None)

            def advance(self, ms):
                target = self.now + ms
                while True:
                    due = sorted(t for t in self._timers.values() if t[0] <= target)
                    if not due:
                        break
                    when, tid, fn = due[0]
                    del self._timers[tid]
                    self.now = when
                    fn()
                self.now = target


        def make_debounce(mode="correct"):
            def debounce(fn, delay, clock):
                state = {"id": None}
                eff = delay - 1 if mode == "early" else delay

                def wrapper(*args):
                    if mode == "leading":
                        if state["id"] is None:
                            fn(*args)
                            state["id"] = clock.set_timeout(lambda: state.update(id=None), eff)
                        return
                    if state["id"] is not None:
                        if mode == "first-args":
                            return
                        if mode != "no-reset":
                            clock.clear_timeout(state["id"])

                    def fire():
                        state["id"] = None
                        fn(*args)
                    state["id"] = clock.set_timeout(fire, eff)
                return wrapper
            return debounce


        IMPLS = {m: make_debounce(m) for m in ["correct", "no-reset", "first-args", "leading", "early"]}


        def main():
            name = json.loads(sys.stdin.read())
            failed = []
            for test in TESTS:
                try:
                    test(IMPLS[name], FakeClock)
                except Exception:
                    failed.append(test.__name__)
            report(name, failed)


        main()
    test_cases:
      - stdin: "\"correct\""
        expected: "ALL PASS"
        hidden: false
        weight: 1
      - stdin: "\"no-reset\""
        expected: "CAUGHT"
        hidden: false
        weight: 1
      - stdin: "\"first-args\""
        expected: "CAUGHT"
        hidden: false
        weight: 1
      - stdin: "\"leading\""
        expected: "CAUGHT"
        hidden: true
        weight: 1
      - stdin: "\"early\""
        expected: "CAUGHT"
        hidden: true
        weight: 1
    explanation: "Debounce tests are timeline assertions: act, advance to just before the deadline and assert nothing happened, advance the last millisecond and assert the call. Checking `delay - 1` and `delay` is what catches an early timer."
  - id_key: d80-getbyrole
    type: mcq
    difficulty: intermediate
    points: 2
    prompt: |-
      In React Testing Library, which query best finds a submit button labelled "Save" the way a user (and a screen reader) would?
    multiple: false
    options:
      - text: "`screen.getByRole(\"button\", { name: /save/i })`"
        correct: true
      - text: "`screen.getByTestId(\"save-btn\")`"
        correct: false
      - text: "`container.querySelector(\".btn-primary\")`"
        correct: false
      - text: "`screen.getByText(\"Save\").parentElement`"
        correct: false
    explanation: "`getByRole` with an accessible `name` asserts the element exposes the right role and label, so it fails when accessibility breaks. Test ids and CSS classes check neither."
  - id_key: d80-async-query
    type: mcq
    difficulty: intermediate
    points: 2
    prompt: |-
      A component fetches data on mount and then renders a list item "Ada". `expect(screen.getByText("Ada"))` fails because the item is not there yet. What is the correct fix?
    multiple: false
    options:
      - text: "Wrap the assertion in `setTimeout` for one second."
        correct: false
      - text: "Use `await screen.findByText(\"Ada\")`, which retries until the element appears or times out."
        correct: true
      - text: "Switch to `queryByText` and assert the result is truthy."
        correct: false
      - text: "Call `render` a second time after the fetch finishes."
        correct: false
    explanation: "`findBy*` is `getBy*` plus `waitFor`, built for elements that appear asynchronously. A fixed sleep is slow and flaky, and `queryBy*` still reads the DOM only once."
  - id_key: d80-userevent-fake-timers
    type: mcq
    difficulty: advanced
    points: 3
    prompt: |-
      A test uses `jest.useFakeTimers()` and `await user.click(button)` from `@testing-library/user-event` v14, and the test hangs until Jest times out. What is the right fix?
    multiple: false
    options:
      - text: "Replace `await user.click` with `button.click()`."
        correct: false
      - text: "Remove `jest.useFakeTimers()` from every test in the repository."
        correct: false
      - text: "Create the user with `userEvent.setup({ advanceTimers: jest.advanceTimersByTime })` so its internal delays advance the fake clock."
        correct: true
      - text: "Increase the Jest timeout to 60 seconds."
        correct: false
    explanation: "`userEvent` waits between actions with `setTimeout`. Under fake timers that wait never ends unless you tell it how to advance the fake clock through `advanceTimers`."
  - id_key: d81-window-sums
    type: coding
    difficulty: beginner
    points: 3
    prompt: |-
      **Day 81 — Fix the off-by-one.** The starter is a complete program with one bug. Input is JSON `{"nums": [...], "k": int}` (with `k >= 1`). It must print, as a JSON list, the sum of every contiguous window of `k` numbers, left to right. If `k` is larger than the list it prints `[]`.

      Fix the bug without changing the input or output format.
    languages: [python]
    starter_code:
      python: |
        import json
        import sys


        def window_sums(nums, k):
            out = []
            for i in range(len(nums) - k):
                out.append(sum(nums[i:i + k]))
            return out


        data = json.loads(sys.stdin.read())
        print(json.dumps(window_sums(data["nums"], data["k"])))
    test_cases:
      - stdin: "{\"nums\": [1, 2, 3, 4], \"k\": 2}"
        expected: "[3, 5, 7]"
        hidden: false
        weight: 1
      - stdin: "{\"nums\": [5, 1, 4], \"k\": 3}"
        expected: "[10]"
        hidden: false
        weight: 1
      - stdin: "{\"nums\": [7, 8], \"k\": 5}"
        expected: "[]"
        hidden: false
        weight: 1
      - stdin: "{\"nums\": [3, -1, 2, 9, 4], \"k\": 1}"
        expected: "[3, -1, 2, 9, 4]"
        hidden: true
        weight: 1
    explanation: "A list of n items has n - k + 1 windows of size k. The loop bound `len(nums) - k` skips the last window; the case `k == len(nums)` is the quickest way to expose it. When `k > len(nums)` the range is empty, so `[]` comes out correctly."
  - id_key: d81-record-defaults
    type: coding
    difficulty: intermediate
    points: 4
    prompt: |-
      **Day 81 — Fix the shared default.** The starter is a complete program with a bug that has two symptoms. `make_record(name, tags)` must return `{"name": name, "tags": [...]}` where the tags are a **new** list: the given tags (if any) followed by `"new"`. The caller's own list must never be changed.

      Input is a JSON list of objects `{"name": str, "tags": [..]}` (`tags` may be missing). For each object the program prints the record as JSON, a space, and the caller's `tags` list after the call, as JSON (`null` if there was none). Fix `make_record` only.
    languages: [python]
    starter_code:
      python: |
        import json
        import sys


        def make_record(name, tags=[]):
            tags.append("new")
            return {"name": name, "tags": tags}


        items = json.loads(sys.stdin.read())
        for item in items:
            given = item.get("tags")
            rec = make_record(item["name"], given) if given is not None else make_record(item["name"])
            print(json.dumps(rec), json.dumps(given))
    test_cases:
      - stdin: "[{\"name\": \"a\"}, {\"name\": \"b\"}]"
        expected: "{\"name\": \"a\", \"tags\": [\"new\"]} null\n{\"name\": \"b\", \"tags\": [\"new\"]} null"
        hidden: false
        weight: 1
      - stdin: "[{\"name\": \"a\", \"tags\": [\"x\"]}, {\"name\": \"b\", \"tags\": []}]"
        expected: "{\"name\": \"a\", \"tags\": [\"x\", \"new\"]} [\"x\"]\n{\"name\": \"b\", \"tags\": [\"new\"]} []"
        hidden: false
        weight: 1
      - stdin: "[{\"name\": \"a\"}, {\"name\": \"b\", \"tags\": [\"y\", \"z\"]}, {\"name\": \"c\"}]"
        expected: "{\"name\": \"a\", \"tags\": [\"new\"]} null\n{\"name\": \"b\", \"tags\": [\"y\", \"z\", \"new\"]} [\"y\", \"z\"]\n{\"name\": \"c\", \"tags\": [\"new\"]} null"
        hidden: true
        weight: 1
    explanation: "Two bugs hide in one function. A default `[]` is created once and shared by every call that omits the argument, so records leak tags into each other. Appending to the argument also changes the caller's list. Build a new list from `tags or []`; use `None` as the default."
  - id_key: d81-prune-sessions
    type: coding
    difficulty: advanced
    points: 5
    prompt: |-
      **Day 81 — Fix the prune.** The starter is a complete program with bugs. Input is JSON `{"sessions": {"<id>": {"parent": "<id>" or null}, ...}, "expired": ["<id>", ...]}`.

      Remove every expired session, and every session whose parent has been removed (repeating, so grandchildren and deeper descendants go too). Ids in `expired` that do not exist are ignored. Print the remaining ids sorted, as a JSON list. Fix `prune` without changing the input or output format.
    languages: [python]
    starter_code:
      python: |
        import json
        import sys


        def prune(sessions, expired):
            for sid in expired:
                sessions.pop(sid, None)
            for sid, s in sessions.items():
                if s["parent"] is not None and s["parent"] not in sessions:
                    del sessions[sid]
            return sorted(sessions)


        data = json.loads(sys.stdin.read())
        print(json.dumps(prune(data["sessions"], data["expired"])))
    test_cases:
      - stdin: "{\"sessions\": {\"a\": {\"parent\": null}, \"b\": {\"parent\": \"a\"}}, \"expired\": [\"zz\"]}"
        expected: "[\"a\", \"b\"]"
        hidden: false
        weight: 1
      - stdin: "{\"sessions\": {\"a\": {\"parent\": null}, \"b\": {\"parent\": \"a\"}, \"c\": {\"parent\": \"b\"}, \"d\": {\"parent\": null}}, \"expired\": [\"a\"]}"
        expected: "[\"d\"]"
        hidden: false
        weight: 1
      - stdin: "{\"sessions\": {\"a\": {\"parent\": null}, \"b\": {\"parent\": \"a\"}, \"c\": {\"parent\": \"b\"}, \"d\": {\"parent\": \"c\"}, \"e\": {\"parent\": null}}, \"expired\": [\"b\"]}"
        expected: "[\"a\", \"e\"]"
        hidden: true
        weight: 1
    explanation: "Deleting from a dict while iterating it raises `RuntimeError: dictionary changed size during iteration`, so iterate over `list(sessions)`. One pass also misses descendants whose parent is removed later in the same pass, so loop until a full pass changes nothing."
  - id_key: d81-pdb-next
    type: mcq
    difficulty: beginner
    points: 2
    prompt: |-
      You are stopped in `pdb` on the line `total = compute(items)`. You want to run that whole line, including everything `compute` does, and stop at the next line of the current function. Which command?
    multiple: false
    options:
      - text: "`s` (step), which enters `compute` line by line."
        correct: false
      - text: "`n` (next)"
        correct: true
      - text: "`c` (continue), which runs until the next breakpoint."
        correct: false
      - text: "`l` (list), which runs the line and prints the source."
        correct: false
    explanation: "`n` executes the current line, calling functions without entering them. `s` steps into the call, `c` runs to the next breakpoint, and `l` only prints source."
  - id_key: d81-logging-vs-print
    type: mcq
    difficulty: intermediate
    points: 2
    prompt: |-
      Why do libraries use `logging.getLogger(__name__)` instead of `print` for diagnostics?
    multiple: false
    options:
      - text: "`print` is slower than logging because it flushes after every character."
        correct: false
      - text: "`logging` always writes to a file, which makes output permanent."
        correct: false
      - text: "The application using the library decides the level, destination and format, and can filter by module without editing the library."
        correct: true
      - text: "`print` cannot be used inside functions called by other modules."
        correct: false
    explanation: "Logging separates emitting a message from deciding what happens to it. Levels, handlers and formatters are configured once by the application, which `print` cannot offer."
  - id_key: d82-async-fetcher
    type: coding
    difficulty: advanced
    points: 6
    prompt: |-
      **Day 82 — Bounded concurrency with asyncio.** Implement `async def fetch_all(names, limit, fetch)`. It must call `await fetch(name)` for every name, never having more than `limit` calls running at the same time, and return the list of results in the **same order as `names`** (not completion order).

      Use `asyncio.Semaphore` and `asyncio.gather`; do not call `time.sleep` or `asyncio.sleep` yourself. The harness provides `fetch`, which sleeps on a virtual clock (time jumps instantly to the next wake-up, so runs are fast and exact). It prints a timeline such as `t=3 done a`, then `RESULTS [...]`, then `max_in_flight N`. Names are submitted in the order the costs appear in the input; the input is JSON `{"limit": int, "costs": {name: cost}}`.
    languages: [python]
    starter_code:
      python: |
        import asyncio


        # ===== YOUR CODE: implement fetch_all below =====
        async def fetch_all(names, limit, fetch):
            """Call `await fetch(name)` for every name, with at most `limit` calls in flight at once.
            Return the results as a list in the same order as `names`."""

        # ===== HARNESS (provided: do not edit below this line) =====
        import asyncio
        import heapq
        import json
        import sys


        class VClock:
            def __init__(self):
                self.now = 0
                self.heap = []
                self.seq = 0

            async def sleep(self, n):
                fut = asyncio.get_running_loop().create_future()
                self.seq += 1
                heapq.heappush(self.heap, (self.now + n, self.seq, fut))
                await fut


        async def drive(clock, task):
            while not task.done():
                for _ in range(200):
                    await asyncio.sleep(0)
                if task.done():
                    break
                if not clock.heap:
                    raise RuntimeError("deadlock: nothing is waiting on the clock")
                when, _, fut = heapq.heappop(clock.heap)
                clock.now = when
                fut.set_result(None)


        async def main():
            cfg = json.loads(sys.stdin.read())
            costs = cfg["costs"]
            clock = VClock()
            state = {"in_flight": 0, "max": 0}

            async def fetch(name):
                print(f"t={clock.now} start {name}")
                state["in_flight"] += 1
                state["max"] = max(state["max"], state["in_flight"])
                await clock.sleep(costs[name])
                state["in_flight"] -= 1
                print(f"t={clock.now} done {name}")
                return name.upper()

            task = asyncio.ensure_future(fetch_all(list(costs), cfg["limit"], fetch))
            await drive(clock, task)
            print("RESULTS", json.dumps(task.result()))
            print("max_in_flight", state["max"])


        asyncio.run(main())
    test_cases:
      - stdin: "{\"limit\": 2, \"costs\": {\"a\": 3, \"b\": 5, \"c\": 1, \"d\": 4}}"
        expected: "t=0 start a\nt=0 start b\nt=3 done a\nt=3 start c\nt=4 done c\nt=4 start d\nt=5 done b\nt=8 done d\nRESULTS [\"A\", \"B\", \"C\", \"D\"]\nmax_in_flight 2"
        hidden: false
        weight: 1
      - stdin: "{\"limit\": 1, \"costs\": {\"a\": 3, \"b\": 5, \"c\": 1}}"
        expected: "t=0 start a\nt=3 done a\nt=3 start b\nt=8 done b\nt=8 start c\nt=9 done c\nRESULTS [\"A\", \"B\", \"C\"]\nmax_in_flight 1"
        hidden: false
        weight: 1
      - stdin: "{\"limit\": 10, \"costs\": {\"a\": 3, \"b\": 5, \"c\": 1}}"
        expected: "t=0 start a\nt=0 start b\nt=0 start c\nt=1 done c\nt=3 done a\nt=5 done b\nRESULTS [\"A\", \"B\", \"C\"]\nmax_in_flight 3"
        hidden: false
        weight: 1
      - stdin: "{\"limit\": 3, \"costs\": {\"a\": 7, \"b\": 2, \"c\": 9, \"d\": 4, \"e\": 2}}"
        expected: "t=0 start a\nt=0 start b\nt=0 start c\nt=2 done b\nt=2 start d\nt=6 done d\nt=6 start e\nt=7 done a\nt=8 done e\nt=9 done c\nRESULTS [\"A\", \"B\", \"C\", \"D\", \"E\"]\nmax_in_flight 3"
        hidden: true
        weight: 1
    explanation: "A semaphore held around the awaited call is the standard bounded-concurrency pattern: all tasks are created at once, but only `limit` get past `async with sem` until one finishes and the next waiter in FIFO order starts. `gather` returns results in argument order regardless of finish order."
  - id_key: d82-gil-cpu
    type: mcq
    difficulty: intermediate
    points: 3
    prompt: |-
      You must hash 200 large files with a pure-Python CPU-heavy function and use all 8 cores. Which approach actually speeds it up?
    multiple: false
    options:
      - text: "`concurrent.futures.ProcessPoolExecutor`, because separate processes each have their own interpreter and GIL."
        correct: true
      - text: "`ThreadPoolExecutor` with 8 workers, because threads run Python bytecode in parallel."
        correct: false
      - text: "`asyncio.gather` over 200 coroutines, because coroutines use all cores."
        correct: false
      - text: "Adding `async` and `await` keywords to the hashing function."
        correct: false
    explanation: "The GIL lets only one thread run Python bytecode at a time, so threads and coroutines give no CPU parallelism for pure-Python work. Processes do, at the cost of pickling arguments and results."
  - id_key: d82-io-bound
    type: mcq
    difficulty: intermediate
    points: 2
    prompt: |-
      A service must call 500 slow HTTP endpoints (each takes about 2 seconds, almost all of it waiting). Which approach fits best?
    multiple: false
    options:
      - text: "500 processes, one per request, so each gets its own core."
        correct: false
      - text: "A single loop with `time.sleep(2)` between calls to avoid overloading the servers."
        correct: false
      - text: "`multiprocessing` with a shared list that all workers append to."
        correct: false
      - text: "`asyncio` with an async HTTP client and a semaphore, since the time is spent waiting and one thread can overlap all the waits."
        correct: true
    explanation: "I/O-bound work overlaps well in one event loop or a thread pool. Processes would add memory and startup cost for no CPU gain."
  - id_key: d82-counter-race
    type: mcq
    difficulty: advanced
    points: 3
    prompt: |-
      Four threads each run `counter += 1` a million times on a shared global int, and the final value is below 4,000,000. Why, and what is the fix?
    multiple: false
    options:
      - text: "Python integers overflow after about a million additions per thread; use a float."
        correct: false
      - text: "`+=` is a read, add, write sequence that threads can interleave, losing updates; guard it with a `threading.Lock`."
        correct: true
      - text: "The GIL makes each thread run on its own copy of `counter`; declare it `global` in each thread."
        correct: false
      - text: "Threads are killed when the main thread ends; call `join()` to avoid this and the count will be exact."
        correct: false
    explanation: "Two threads can read the same value, both add one and both write it back, so one increment disappears. The GIL does not make a multi-step update atomic; a lock around the update does."
  - id_key: d83-extend-eventbus
    type: coding
    difficulty: advanced
    points: 6
    prompt: |-
      **Day 83 — Extend code you did not write.** The starter contains a 50-line `EventBus`. Read it, then change it so `on(...)` takes `limit=None` instead of `once=False`:
      - `limit=None` means the handler fires every time;
      - `limit=N` means it is removed after it has fired `N` times (`limit=1` is the old `once`);
      - a muted handler neither fires nor uses up its limit.

      Keep everything else exactly as it is: handlers run in priority order (highest first, ties by registration order), glob patterns match with `fnmatch`, and registering an existing name replaces that handler (and its remaining count). Remove the `once` parameter completely.

      The harness reads a JSON list of operations (`["on", pattern, name, priority, limit]`, `["emit", event]`, `["off", name]`, `["mute", name]`, `["unmute", name]`) and prints the handler names fired by each emit and the total deliveries. Edit only the class in the marked area.
    languages: [python]
    starter_code:
      python: |
        # ===== YOUR CODE: modify the class below (replace `once` with `limit`) =====
        import fnmatch


        class EventBus:
            def __init__(self):
                self._handlers = []
                self._seq = 0

            def on(self, pattern, name, fn, priority=0, once=False):
                self.off(name)
                self._seq += 1
                self._handlers.append({"pattern": pattern, "name": name, "fn": fn, "priority": priority,
                                       "once": once, "seq": self._seq, "muted": False})

            def off(self, name):
                self._handlers = [h for h in self._handlers if h["name"] != name]

            def mute(self, name):
                self._set_muted(name, True)

            def unmute(self, name):
                self._set_muted(name, False)

            def _set_muted(self, name, flag):
                for h in self._handlers:
                    if h["name"] == name:
                        h["muted"] = flag

            def _matching(self, event):
                hs = [h for h in self._handlers if not h["muted"] and fnmatch.fnmatchcase(event, h["pattern"])]
                return sorted(hs, key=lambda h: (-h["priority"], h["seq"]))

            def emit(self, event, payload=None):
                fired = []
                for h in self._matching(event):
                    h["fn"](event, payload)
                    fired.append(h["name"])
                    if h["once"]:
                        self.off(h["name"])
                return fired

        # ===== HARNESS (provided: do not edit below this line) =====
        import json
        import sys


        def main():
            ops = json.loads(sys.stdin.read())
            bus = EventBus()
            log = []
            for op in ops:
                kind = op[0]
                if kind == "on":
                    _, pattern, name, priority, limit = op
                    bus.on(pattern, name, lambda event, payload: log.append(event), priority=priority, limit=limit)
                elif kind == "emit":
                    print("emit", op[1], json.dumps(bus.emit(op[1])))
                else:
                    getattr(bus, kind)(op[1])
            print("deliveries", len(log))


        main()
    test_cases:
      - stdin: "[[\"on\", \"user.*\", \"a\", 0, 2], [\"emit\", \"user.login\"], [\"emit\", \"user.logout\"], [\"emit\", \"user.login\"]]"
        expected: "emit user.login [\"a\"]\nemit user.logout [\"a\"]\nemit user.login []\ndeliveries 2"
        hidden: false
        weight: 1
      - stdin: "[[\"on\", \"*\", \"x\", 0, null], [\"on\", \"user.login\", \"y\", 5, 1], [\"on\", \"user.*\", \"z\", 5, null], [\"emit\", \"user.login\"], [\"emit\", \"user.login\"], [\"off\", \"x\"], [\"emit\", \"user.login\"]]"
        expected: "emit user.login [\"y\", \"z\", \"x\"]\nemit user.login [\"z\", \"x\"]\nemit user.login [\"z\"]\ndeliveries 6"
        hidden: false
        weight: 1
      - stdin: "[[\"on\", \"ev\", \"a\", 0, 2], [\"mute\", \"a\"], [\"emit\", \"ev\"], [\"emit\", \"ev\"], [\"unmute\", \"a\"], [\"emit\", \"ev\"], [\"emit\", \"ev\"], [\"emit\", \"ev\"]]"
        expected: "emit ev []\nemit ev []\nemit ev [\"a\"]\nemit ev [\"a\"]\nemit ev []\ndeliveries 2"
        hidden: true
        weight: 1
      - stdin: "[[\"on\", \"ev\", \"a\", 0, 1], [\"on\", \"ev\", \"a\", 0, 3], [\"emit\", \"ev\"], [\"emit\", \"ev\"], [\"emit\", \"ev\"], [\"emit\", \"ev\"]]"
        expected: "emit ev [\"a\"]\nemit ev [\"a\"]\nemit ev [\"a\"]\nemit ev []\ndeliveries 3"
        hidden: true
        weight: 1
    explanation: "The change touches three places: the signature, the stored field and the post-fire bookkeeping. Muting needs no new code because `_matching` already filters muted handlers before `emit` runs the loop, so they never reach the counter. Re-registering a name goes through `off`, which discards the old remaining count."
  - id_key: d83-trace-default
    type: mcq
    difficulty: intermediate
    points: 2
    prompt: |-
      What does this program print?

      ```python
      def f(x, seen=[]):
          seen.append(x)
          return len(seen)


      print(f(1), f(2), f(3, []), f(4))
      ```
    multiple: false
    options:
      - text: "1 1 1 1"
        correct: false
      - text: "1 2 1 3"
        correct: true
      - text: "1 2 3 4"
        correct: false
      - text: "1 2 1 1"
        correct: false
    explanation: "The default list is created once, so calls 1, 2 and 4 share it (lengths 1, 2, 3); the third call passes its own fresh list (length 1). Output: 1 2 1 3."
  - id_key: d83-trace-closure
    type: mcq
    difficulty: advanced
    points: 3
    prompt: |-
      What does this program print?

      ```python
      fns = [lambda: i * 10 for i in range(3)]
      gen = (i * 10 for i in range(3))
      i = 7
      print([f() for f in fns], list(gen))
      ```
    multiple: false
    options:
      - text: "[0, 10, 20] [0, 10, 20]"
        correct: false
      - text: "[70, 70, 70] [0, 10, 20]"
        correct: false
      - text: "[20, 20, 20] [0, 10, 20]"
        correct: true
      - text: "[0, 10, 20] [70, 70, 70]"
        correct: false
    explanation: "All three lambdas close over the same variable `i` of the comprehension, which is 2 after the loop ends, so each returns 20. The generator expression has its own scope, so the later `i = 7` does not touch it. Output: [20, 20, 20] [0, 10, 20]."
  - id_key: d84-lru-suite
    type: coding
    difficulty: expert
    points: 7
    prompt: |-
      **Day 84 — The full LRU test suite.** The LRU now has `put(key, value)`, `get(key)` (value or `None`), `delete(key)` (returns `True` if the key existed, else `False`) and `size()`. Recency is updated by `get` hits and by `put`; the least recently used key is evicted when the size would exceed `capacity`. With capacity 0 nothing is ever stored.

      Fill in `CASES` (same format as Day 78, with the extra ops `["delete", key]` and `["size"]`). The `expected` list holds the result of every `get`, `delete` and `size` op, in order.

      How it is judged: stdin is the name of one implementation, as a JSON string. For `"correct"` all of your cases must pass (output `ALL PASS`); for every other name at least one case must fail (output `CAUGHT`; `MISSED` means the bug slips through your tests). Run shows the visible implementations, Submit adds the hidden ones, so write cases that catch bugs you have not seen.

      Visible implementations: `correct`, `delete-always-true`, `size-counts-evicted`, `evict-newest`. Hidden ones include a stale update, a capacity-0 cache that stores one item, and a delete that leaves the slot behind.
    languages: [python]
    starter_code:
      python: |
        # ===== YOUR CODE: fill in the test table =====
        # Each case: {"name": str, "capacity": int, "ops": [...], "expected": [...]}
        #   ops: ["put", key, value], ["get", key], ["delete", key], ["size"]
        #   expected: the result of every get / delete / size op in order
        #     (get -> value or None, delete -> True if the key existed else False, size -> int)
        # put never raises. A capacity of 0 stores nothing.
        CASES = [
            # {"name": "example", "capacity": 1, "ops": [["put", "a", 1], ["get", "a"]], "expected": [1]},
        ]

        # ===== HARNESS (provided: do not edit below this line) =====
        import json
        import sys

        def report(name, failed):
            if name == "correct":
                print("FALSE FAILURE " + " ".join(failed) if failed else "ALL PASS")
            else:
                print("CAUGHT" if failed else "MISSED")

        from collections import OrderedDict


        class LRU:
            def __init__(self, capacity):
                self.capacity = capacity
                self.d = OrderedDict()

            def get(self, key):
                if key not in self.d:
                    return None
                self.d.move_to_end(key)
                return self.d[key]

            def put(self, key, value):
                if key in self.d:
                    self.d.move_to_end(key)
                self.d[key] = value
                while len(self.d) > self.capacity:
                    self.d.popitem(last=False)

            def delete(self, key):
                return self.d.pop(key, MISSING) is not MISSING

            def size(self):
                return len(self.d)


        MISSING = object()


        class DeleteAlwaysTrue(LRU):
            def delete(self, key):
                self.d.pop(key, None)
                return True


        class SizeCountsEvicted(LRU):
            def __init__(self, capacity):
                super().__init__(capacity)
                self.evicted = 0

            def put(self, key, value):
                full = key not in self.d and len(self.d) >= self.capacity
                super().put(key, value)
                if full:
                    self.evicted += 1

            def size(self):
                return len(self.d) + self.evicted


        class EvictNewest(LRU):
            def put(self, key, value):
                if key in self.d:
                    self.d.move_to_end(key)
                self.d[key] = value
                while len(self.d) > self.capacity:
                    self.d.popitem(last=True)


        class PutUpdateNoRefresh(LRU):
            def put(self, key, value):
                if key in self.d:
                    self.d[key] = value
                    return
                super().put(key, value)


        class Cap0Stores(LRU):
            def __init__(self, capacity):
                super().__init__(max(capacity, 1))


        class DeleteKeepsSlot(LRU):
            def delete(self, key):
                if key in self.d:
                    self.d[key] = None
                    return True
                return False


        IMPLS = {
            "correct": LRU,
            "delete-always-true": DeleteAlwaysTrue,
            "size-counts-evicted": SizeCountsEvicted,
            "evict-newest": EvictNewest,
            "put-update-no-refresh": PutUpdateNoRefresh,
            "cap0-stores": Cap0Stores,
            "delete-keeps-slot": DeleteKeepsSlot,
        }


        def run_case(cls, case):
            cache = cls(case["capacity"])
            out = []
            for op in case["ops"]:
                if op[0] == "put":
                    cache.put(op[1], op[2])
                elif op[0] == "get":
                    out.append(cache.get(op[1]))
                elif op[0] == "delete":
                    out.append(cache.delete(op[1]))
                else:
                    out.append(cache.size())
            return out


        def main():
            name = json.loads(sys.stdin.read())
            failed = []
            for case in CASES:
                try:
                    ok = run_case(IMPLS[name], case) == case["expected"]
                except Exception:
                    ok = False
                if not ok:
                    failed.append(case["name"])
            report(name, failed)


        main()
    test_cases:
      - stdin: "\"correct\""
        expected: "ALL PASS"
        hidden: false
        weight: 1
      - stdin: "\"delete-always-true\""
        expected: "CAUGHT"
        hidden: false
        weight: 1
      - stdin: "\"size-counts-evicted\""
        expected: "CAUGHT"
        hidden: false
        weight: 1
      - stdin: "\"evict-newest\""
        expected: "CAUGHT"
        hidden: false
        weight: 1
      - stdin: "\"put-update-no-refresh\""
        expected: "CAUGHT"
        hidden: true
        weight: 1
      - stdin: "\"cap0-stores\""
        expected: "CAUGHT"
        hidden: true
        weight: 1
      - stdin: "\"delete-keeps-slot\""
        expected: "CAUGHT"
        hidden: true
        weight: 1
    explanation: "Each mutant is a different failure mode: wrong return value (delete result), wrong bookkeeping (size), wrong policy (eviction, recency) and a boundary (capacity 0). A `size` check after a delete and after an eviction, plus a second delete of the same key, separates the bookkeeping bugs from each other."
---

# Days 78–84: Testing, debugging and concurrency

Coding questions here are checked by exact stdout match, and none needs a network or a framework. The testing questions work like mutation testing: the harness holds one correct implementation and several deliberately broken ones (mutants). The command on standard input names which implementation to run; you write the test table or test functions in the marked area at the top. The correct implementation must print `ALL PASS` (a false failure prints `FALSE FAILURE` and the test names), and every mutant must print `CAUGHT`. A mutant that prints `MISSED` means your tests would let that bug ship. Hidden cases run the mutants you cannot see in **Run**.

## Day 78: pytest

- LRU cache tests (auto-checked): write a table of cases that fails every broken LRU (get does not refresh, update does not refresh, evicts the newest, off-by-one capacity, update ignored).
- Rate limiter tests (auto-checked): sliding-window boundary, per-user isolation, denied requests not counted, limit off-by-one.
- Concept checks (auto-checked): fixture scope, `parametrize` versus a loop.
- Not auto-checked, definition of done: run the same tables under real pytest with `@pytest.mark.parametrize`, and add one fixture that builds the object under test.

## Day 79: Mocking and API tests

- Mocking (auto-checked): tests for a weather client with `unittest.mock.patch.object`: exact URL and timeout, retry then success, give up after 3 attempts with `ServiceUnavailable`, and the output format.
- Concept checks (auto-checked): patch where the name is looked up; what a permission test must assert.
- Not auto-checked, definition of done: in one of your Django projects write a DRF `APIClient` test class. Every endpoint it covers needs all five checks below, and the class passes with `pytest` or `manage.py test`.
  - Unauthenticated request returns 401.
  - Authenticated user without the permission returns 403 and the database is unchanged.
  - Authorised request returns the exact status code (200, 201, 204).
  - Response payload keys and values match, not just `status_code`.
  - Queryset scoping: user A cannot see or change user B's rows (404 or filtered out).

## Day 80: Frontend testing

- Debounce (auto-checked): tests against a `FakeClock`: trailing call with the last arguments only, timer reset on every call, no early firing, separate bursts.
- Concept checks (auto-checked): Testing Library queries, async queries, `userEvent` with fake timers.
- Not auto-checked, definition of done: one React component in a project gets a Jest plus Testing Library test file, and it passes with `npm test`. It must:
  - find every element with `getByRole` (with `name`), and use no `getByTestId`;
  - cover loading, success and error states using `findBy` for the async ones;
  - drive input with `userEvent`, not `fireEvent`;
  - mock the network call at the module boundary, not the whole component.

## Day 81: Debugging

- Three buggy programs (auto-checked): an off-by-one window, a mutable default argument that also mutates the caller's list, and deleting from a dict while iterating plus a cascade that needs to repeat until nothing changes.
- Concept checks (auto-checked): `pdb` stepping commands, `logging` versus `print`.
- Not auto-checked, definition of done: for each of the three bugs, write the one-line symptom, the `pdb` or logging command that exposed it, and the regression test that now fails without the fix.

## Day 82: Concurrency

- Async fetcher (auto-checked): `asyncio.Semaphore` bounded concurrency, results in input order, driven by a virtual clock so the printed timeline is exact.
- Concept checks (auto-checked): GIL and CPU-bound work, I/O-bound waiting, the `counter += 1` race.
- Not auto-checked, definition of done: reproduce the lost-update race with 4 threads and 1,000,000 increments each, show the wrong total, then fix it with `threading.Lock` and show the right total.

## Day 83: Reading unfamiliar code

- Extend an event bus (auto-checked): replace the `once` flag with a fire-count `limit` in a 60-line class you did not write, without breaking priority order, muting or name de-duplication.
- Trace the output (auto-checked): two short modules whose output you predict, then check.
- Not auto-checked, definition of done: pick one 300 to 800 line module from an open-source Python or TypeScript project, and in one page write: the entry point, the three most important functions and what each takes and returns, one data structure everything depends on, and one thing you would change. Another person should be able to find the entry point from your page in under a minute.

## Day 84: Revision

- LRU suite (auto-checked): a full test table for an LRU with `delete`, `size` and capacity 0, which must catch six mutants.
- Not auto-checked, definition of done: write tests for one of your old projects until at least one real bug or untested branch turns up (note it in the commit message), then redo two earlier design patterns (for example the Day 71 limiter and the Day 75 logger) from a blank file in 25 minutes each.
