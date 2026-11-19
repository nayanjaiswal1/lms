---
kind: quiz
id_key: interview-prep-45/code-comeback/lld-machine-coding
course: interview-prep-45
section: code-comeback
section_title: "100-Day Code Comeback"
section_position: 100
section_group: Personal practice
title: "Code Comeback — LLD & Machine Coding"
position: 13
estimated_minutes: 420
source:
  - "100-Day Coding Comeback Plan (user supplied)"
pass_percentage: 70
duration_minutes: 420
questions:
  - id_key: d71-token-bucket
    type: coding
    difficulty: intermediate
    points: 4
    prompt: |-
      **Day 71 — Token bucket rate limiter.** Implement `TokenBucketLimiter(capacity, refill_per_sec)` with a method `allow(user, now) -> bool`.

      Rules:
      - Every user has a private bucket. A bucket is created full (`capacity` tokens) the first time the user is seen, at that request's timestamp.
      - Before each decision, add `(now - last_seen) * refill_per_sec` tokens, clamped to `capacity`. Timestamps are non-decreasing integers (seconds) and the refill rate is an integer, so tokens are always whole numbers.
      - A request is allowed if at least 1 token is available, and then costs 1 token. A denied request costs nothing.

      Input is JSON: `{"capacity": int, "refill_per_sec": int, "requests": [[ts, user], ...]}`. The harness prints one line per request: `<ts> <user> ALLOW` or `<ts> <user> DENY`.
    languages: [python]
    starter_code:
      python: |
        # ===== YOUR CODE: implement the class below =====
        class TokenBucketLimiter:
            def __init__(self, capacity, refill_per_sec):
                """Store the configuration and any per-user state."""

            def allow(self, user, now):
                """Return True if the request is allowed at time `now`."""

        # ===== HARNESS (provided: do not edit below this line) =====
        import json
        import sys


        def main():
            cfg = json.loads(sys.stdin.read())
            limiter = TokenBucketLimiter(cfg["capacity"], cfg["refill_per_sec"])
            for ts, user in cfg["requests"]:
                print(ts, user, "ALLOW" if limiter.allow(user, ts) else "DENY")


        main()
    test_cases:
      - stdin: "{\"capacity\": 2, \"refill_per_sec\": 1, \"requests\": [[0, \"a\"], [0, \"a\"], [0, \"a\"], [1, \"a\"], [1, \"a\"], [5, \"a\"], [5, \"b\"]]}"
        expected: "0 a ALLOW\n0 a ALLOW\n0 a DENY\n1 a ALLOW\n1 a DENY\n5 a ALLOW\n5 b ALLOW"
        hidden: false
        weight: 1
      - stdin: "{\"capacity\": 3, \"refill_per_sec\": 2, \"requests\": [[0, \"x\"], [0, \"x\"], [0, \"x\"], [0, \"x\"], [100, \"x\"], [100, \"x\"], [100, \"x\"], [100, \"x\"]]}"
        expected: "0 x ALLOW\n0 x ALLOW\n0 x ALLOW\n0 x DENY\n100 x ALLOW\n100 x ALLOW\n100 x ALLOW\n100 x DENY"
        hidden: true
        weight: 1
      - stdin: "{\"capacity\": 1, \"refill_per_sec\": 1, \"requests\": [[0, \"u\"], [0, \"v\"], [0, \"u\"], [1, \"u\"], [1, \"v\"], [1, \"u\"]]}"
        expected: "0 u ALLOW\n0 v ALLOW\n0 u DENY\n1 u ALLOW\n1 v ALLOW\n1 u DENY"
        hidden: true
        weight: 1
    explanation: "Store `(tokens, last_seen)` per user and refill lazily at request time, so there is no background thread. Clamp to capacity before spending the token."
  - id_key: d71-sliding-window
    type: coding
    difficulty: intermediate
    points: 4
    prompt: |-
      **Day 71 — Sliding window rate limiter.** Implement `SlidingWindowLimiter(limit, window)` with `allow(user, now) -> bool`.

      Rules:
      - A user may have at most `limit` allowed requests whose timestamps fall in the half-open window `(now - window, now]`. A request made exactly `window` seconds ago has already expired.
      - Only allowed requests are recorded; denied requests do not count against the user.
      - Users are independent. Timestamps are non-decreasing integers.

      Input is JSON: `{"limit": int, "window": int, "requests": [[ts, user], ...]}`. The harness prints `<ts> <user> ALLOW` or `<ts> <user> DENY` per request.
    languages: [python]
    starter_code:
      python: |
        # ===== YOUR CODE: implement the class below =====
        class SlidingWindowLimiter:
            def __init__(self, limit, window):
                """Store the configuration and any per-user state."""

            def allow(self, user, now):
                """Return True if the request is allowed at time `now`."""

        # ===== HARNESS (provided: do not edit below this line) =====
        import json
        import sys


        def main():
            cfg = json.loads(sys.stdin.read())
            limiter = SlidingWindowLimiter(cfg["limit"], cfg["window"])
            for ts, user in cfg["requests"]:
                print(ts, user, "ALLOW" if limiter.allow(user, ts) else "DENY")


        main()
    test_cases:
      - stdin: "{\"limit\": 2, \"window\": 10, \"requests\": [[0, \"a\"], [1, \"a\"], [2, \"a\"], [10, \"a\"], [11, \"a\"], [11, \"a\"]]}"
        expected: "0 a ALLOW\n1 a ALLOW\n2 a DENY\n10 a ALLOW\n11 a ALLOW\n11 a DENY"
        hidden: false
        weight: 1
      - stdin: "{\"limit\": 1, \"window\": 10, \"requests\": [[0, \"a\"], [5, \"a\"], [10, \"a\"], [10, \"b\"]]}"
        expected: "0 a ALLOW\n5 a DENY\n10 a ALLOW\n10 b ALLOW"
        hidden: true
        weight: 1
      - stdin: "{\"limit\": 3, \"window\": 5, \"requests\": [[0, \"a\"], [1, \"b\"], [1, \"a\"], [2, \"a\"], [3, \"a\"], [5, \"a\"], [6, \"a\"]]}"
        expected: "0 a ALLOW\n1 b ALLOW\n1 a ALLOW\n2 a ALLOW\n3 a DENY\n5 a ALLOW\n6 a ALLOW"
        hidden: true
        weight: 1
    explanation: "Keep a deque of allowed timestamps per user. Evict entries with `ts <= now - window` first, then compare the length with the limit. Denied requests are never appended."
  - id_key: d71-fixed-window-burst
    type: mcq
    difficulty: intermediate
    points: 2
    prompt: |-
      **Day 71 — Fixed window weakness.** A fixed-window counter allows 100 requests per calendar minute and resets at :00. A client sends 100 requests at 12:00:59 and another 100 at 12:01:00. What happens, and which design removes the problem?
    multiple: false
    options:
      - text: "The second batch is denied because the counter never resets"
        correct: false
      - text: "Only 100 are allowed overall; a fixed window is exact"
        correct: false
      - text: "All 200 are allowed within about one second; a sliding window log or a token bucket fixes it"
        correct: true
      - text: "All 200 are allowed, and only a bigger window fixes it"
        correct: false
    explanation: "The counter resets at the boundary, so two full quotas can land back to back (a 2x burst). A sliding log or token bucket looks at a rolling period instead of a calendar bucket."
  - id_key: d72-parking-lot
    type: coding
    difficulty: intermediate
    points: 5
    prompt: |-
      **Day 72 — Parking lot.** Implement `ParkingLot(slot_types)`. `slot_types` is a list of `VehicleType` values (the enum is provided in the harness); slot numbers start at 1 and follow list order.

      Methods:
      - `is_parked(plate) -> bool`
      - `park(plate, vtype) -> int | None` returns the slot number, or `None` if nothing fits.
      - `leave(plate) -> int | None` frees the slot and returns its number, or `None` if the plate is not parked.
      - `free_count() -> int`

      Allocation strategy (best fit): a vehicle fits a slot when `slot_type.value >= vehicle_type.value` (a bike may use a car slot, a car may use a truck slot, never the reverse). Choose the fitting free slot with the smallest `slot_type.value`; break ties by the lowest slot number.

      Input JSON: `{"slots": ["BIKE","CAR",...], "commands": [["PARK", plate, type], ["LEAVE", plate], ["FREE"]]}`. Output lines: `PARKED <plate> slot <n>`, `FULL <plate>`, `DUPLICATE <plate>`, `LEFT <plate> slot <n>`, `UNKNOWN <plate>`, `FREE <free>/<total>`.
    languages: [python]
    starter_code:
      python: |
        # ===== YOUR CODE: implement the class below =====
        # VehicleType (BIKE=1, CAR=2, TRUCK=3) is defined in the harness below.
        class ParkingLot:
            def __init__(self, slot_types):
                """Remember the slot types and which plate occupies each slot."""

            def is_parked(self, plate):
                """True if the plate currently occupies a slot."""

            def park(self, plate, vtype):
                """Return the allocated slot number or None."""

            def leave(self, plate):
                """Return the freed slot number or None."""

            def free_count(self):
                """Number of free slots."""

        # ===== HARNESS (provided: do not edit below this line) =====
        import json
        import sys
        from enum import Enum


        class VehicleType(Enum):
            BIKE = 1
            CAR = 2
            TRUCK = 3


        def main():
            cfg = json.loads(sys.stdin.read())
            lot = ParkingLot([VehicleType[s] for s in cfg["slots"]])
            for cmd in cfg["commands"]:
                if cmd[0] == "PARK":
                    plate, vtype = cmd[1], VehicleType[cmd[2]]
                    if lot.is_parked(plate):
                        print("DUPLICATE", plate)
                        continue
                    slot = lot.park(plate, vtype)
                    print("FULL " + plate if slot is None else f"PARKED {plate} slot {slot}")
                elif cmd[0] == "LEAVE":
                    slot = lot.leave(cmd[1])
                    print("UNKNOWN " + cmd[1] if slot is None else f"LEFT {cmd[1]} slot {slot}")
                else:
                    print(f"FREE {lot.free_count()}/{len(cfg['slots'])}")


        main()
    test_cases:
      - stdin: "{\"slots\": [\"BIKE\", \"CAR\", \"CAR\", \"TRUCK\"], \"commands\": [[\"PARK\", \"B1\", \"BIKE\"], [\"PARK\", \"B2\", \"BIKE\"], [\"PARK\", \"T1\", \"TRUCK\"], [\"PARK\", \"T2\", \"TRUCK\"], [\"FREE\"], [\"LEAVE\", \"B1\"], [\"PARK\", \"B3\", \"BIKE\"], [\"PARK\", \"B3\", \"BIKE\"], [\"LEAVE\", \"ZZ\"], [\"FREE\"]]}"
        expected: "PARKED B1 slot 1\nPARKED B2 slot 2\nPARKED T1 slot 4\nFULL T2\nFREE 1/4\nLEFT B1 slot 1\nPARKED B3 slot 1\nDUPLICATE B3\nUNKNOWN ZZ\nFREE 1/4"
        hidden: false
        weight: 1
      - stdin: "{\"slots\": [\"TRUCK\", \"BIKE\", \"CAR\"], \"commands\": [[\"PARK\", \"C1\", \"CAR\"], [\"PARK\", \"C2\", \"CAR\"], [\"PARK\", \"C3\", \"CAR\"], [\"PARK\", \"B1\", \"BIKE\"], [\"FREE\"], [\"LEAVE\", \"C1\"], [\"PARK\", \"C3\", \"CAR\"], [\"FREE\"]]}"
        expected: "PARKED C1 slot 3\nPARKED C2 slot 1\nFULL C3\nPARKED B1 slot 2\nFREE 0/3\nLEFT C1 slot 3\nPARKED C3 slot 3\nFREE 0/3"
        hidden: true
        weight: 1
      - stdin: "{\"slots\": [\"CAR\", \"CAR\"], \"commands\": [[\"PARK\", \"T1\", \"TRUCK\"], [\"PARK\", \"C1\", \"CAR\"], [\"PARK\", \"B1\", \"BIKE\"], [\"PARK\", \"B2\", \"BIKE\"], [\"LEAVE\", \"C1\"], [\"LEAVE\", \"C1\"], [\"FREE\"]]}"
        expected: "FULL T1\nPARKED C1 slot 1\nPARKED B1 slot 2\nFULL B2\nLEFT C1 slot 1\nUNKNOWN C1\nFREE 1/2"
        hidden: true
        weight: 1
    explanation: "Scan slots once, skip occupied or too small ones and keep the smallest fitting type (strict `<` keeps the lowest number on ties). Keep a plate-to-slot map for O(1) leave. To make the strategy swappable, move the scan into an `AllocationStrategy.choose(slots, vtype)` class."
  - id_key: d73-kv-ttl-transactions
    type: coding
    difficulty: advanced
    points: 6
    prompt: |-
      **Day 73 — In-memory KV store with TTL and transactions.** Implement `KVStore` with:
      - `set(now, key, value, ttl=None)`: a key with a TTL expires when `now >= set_time + ttl`; a key without TTL never expires. Setting a key again replaces both value and TTL.
      - `get(now, key) -> str | None`
      - `delete(now, key) -> bool`: True only if the key existed and had not expired.
      - `count(now) -> int`: number of live keys.
      - `begin()`, `commit() -> bool`, `rollback() -> bool`: transactions nest. Writes inside a transaction are visible to reads inside it. `rollback` discards the innermost transaction; `commit` merges the innermost transaction into its parent (or into the base store when it is the outermost). Both return False when no transaction is open.

      All times come from the commands, never the real clock. Input is a JSON list of commands: `["SET", ts, key, value]`, `["SET", ts, key, value, ttl]`, `["GET", ts, key]`, `["DEL", ts, key]`, `["COUNT", ts]`, `["BEGIN"]`, `["COMMIT"]`, `["ROLLBACK"]`. Output per command: `OK` for SET/BEGIN and for successful COMMIT/ROLLBACK, the value or `(nil)` for GET, `1`/`0` for DEL, the number for COUNT, `NO TRANSACTION` for a COMMIT/ROLLBACK with nothing open.
    languages: [python]
    starter_code:
      python: |
        # ===== YOUR CODE: implement the class below =====
        class KVStore:
            def __init__(self):
                """Create the base store and an empty transaction stack."""

            def set(self, now, key, value, ttl=None):
                """Store value; remember its absolute expiry time."""

            def get(self, now, key):
                """Return the live value or None."""

            def delete(self, now, key):
                """Return True if a live key was removed."""

            def count(self, now):
                """Number of live keys."""

            def begin(self):
                """Open a nested transaction."""

            def commit(self):
                """Merge the innermost transaction down; False if none is open."""

            def rollback(self):
                """Discard the innermost transaction; False if none is open."""

        # ===== HARNESS (provided: do not edit below this line) =====
        import json
        import sys


        def main():
            store = KVStore()
            for cmd in json.loads(sys.stdin.read()):
                op = cmd[0]
                if op == "SET":
                    store.set(cmd[1], cmd[2], cmd[3], cmd[4] if len(cmd) > 4 else None)
                    print("OK")
                elif op == "GET":
                    value = store.get(cmd[1], cmd[2])
                    print("(nil)" if value is None else value)
                elif op == "DEL":
                    print(1 if store.delete(cmd[1], cmd[2]) else 0)
                elif op == "COUNT":
                    print(store.count(cmd[1]))
                elif op == "BEGIN":
                    store.begin()
                    print("OK")
                else:
                    done = store.commit() if op == "COMMIT" else store.rollback()
                    print("OK" if done else "NO TRANSACTION")


        main()
    test_cases:
      - stdin: "[[\"SET\", 0, \"a\", \"1\", 5], [\"GET\", 4, \"a\"], [\"GET\", 5, \"a\"], [\"SET\", 6, \"b\", \"x\"], [\"COUNT\", 100], [\"DEL\", 100, \"a\"], [\"DEL\", 100, \"b\"], [\"GET\", 100, \"b\"], [\"COMMIT\"]]"
        expected: "OK\n1\n(nil)\nOK\n1\n0\n1\n(nil)\nNO TRANSACTION"
        hidden: false
        weight: 1
      - stdin: "[[\"SET\", 0, \"k\", \"v1\"], [\"BEGIN\"], [\"SET\", 1, \"k\", \"v2\"], [\"BEGIN\"], [\"DEL\", 2, \"k\"], [\"GET\", 2, \"k\"], [\"ROLLBACK\"], [\"GET\", 3, \"k\"], [\"COMMIT\"], [\"GET\", 4, \"k\"], [\"ROLLBACK\"]]"
        expected: "OK\nOK\nOK\nOK\n1\n(nil)\nOK\nv2\nOK\nv2\nNO TRANSACTION"
        hidden: false
        weight: 1
      - stdin: "[[\"BEGIN\"], [\"SET\", 0, \"a\", \"1\", 10], [\"BEGIN\"], [\"SET\", 1, \"b\", \"2\"], [\"COUNT\", 2], [\"COMMIT\"], [\"ROLLBACK\"], [\"COUNT\", 2], [\"GET\", 2, \"a\"]]"
        expected: "OK\nOK\nOK\nOK\n2\nOK\nOK\n0\n(nil)"
        hidden: true
        weight: 1
      - stdin: "[[\"SET\", 0, \"a\", \"old\"], [\"SET\", 0, \"t\", \"x\", 3], [\"BEGIN\"], [\"DEL\", 1, \"a\"], [\"SET\", 1, \"t\", \"y\"], [\"COMMIT\"], [\"GET\", 2, \"a\"], [\"GET\", 50, \"t\"], [\"COUNT\", 50]]"
        expected: "OK\nOK\nOK\n1\nOK\nOK\n(nil)\ny\n1"
        hidden: true
        weight: 1
      - stdin: "[[\"SET\", 0, \"a\", \"1\", 10], [\"BEGIN\"], [\"SET\", 5, \"a\", \"2\"], [\"COMMIT\"], [\"GET\", 20, \"a\"], [\"SET\", 20, \"a\", \"3\", 5], [\"BEGIN\"], [\"GET\", 24, \"a\"], [\"GET\", 25, \"a\"], [\"ROLLBACK\"]]"
        expected: "OK\nOK\nOK\nOK\n2\nOK\nOK\n3\n(nil)\nOK"
        hidden: true
        weight: 1
    explanation: "Use a stack of overlay dictionaries: reads walk from the innermost layer down, a `None` entry is a tombstone for a deleted key, and expiry is stored as an absolute deadline so merging layers never needs to recompute it. Commit folds the top layer into the one below; rollback just drops it."
  - id_key: d74-splitwise-splits
    type: coding
    difficulty: advanced
    points: 6
    prompt: |-
      **Day 74 — Splitwise: splits and balances.** Implement `Splitwise` with `add_expense(payer, amount, split) -> bool` and `balances() -> dict[str, int]`. All money is integer paise.

      `split` is one of:
      - `{"type": "EQUAL", "users": [..]}`: every listed user owes `amount // n`; the leftover `amount % n` paise go one each to the first users in list order.
      - `{"type": "EXACT", "amounts": {user: paise, ..}}`: valid only if the amounts sum to `amount`.
      - `{"type": "PERCENT", "percents": {user: pct, ..}}`: valid only if the integer percentages sum to 100. Each base share is `amount * pct // 100`; leftover paise go one each to users in the dict's listed order.

      An expense is rejected (return False, change nothing) when `amount <= 0`, the user list is empty, or the exact/percent sums are wrong. On success: `net[payer] += amount` and `net[user] -= share` for every participant (the payer may or may not be a participant). A positive balance means the person is owed money.

      Input JSON: `{"expenses": [{"payer": str, "amount": int, "split": {...}}, ...]}`. The harness prints `OK` or `ERROR` per expense, then one line `<user> <+/-balance>` for every non-zero balance sorted by name, or `SETTLED` if there are none.
    languages: [python]
    starter_code:
      python: |
        # ===== YOUR CODE: implement the class below =====
        class Splitwise:
            def __init__(self):
                """Create the balance book."""

            def add_expense(self, payer, amount, split):
                """Validate, compute shares in paise, and apply. Return True on success."""

            def balances(self):
                """Return {user: net paise}; positive means owed money."""

        # ===== HARNESS (provided: do not edit below this line) =====
        import json
        import sys


        def main():
            sw = Splitwise()
            for exp in json.loads(sys.stdin.read())["expenses"]:
                print("OK" if sw.add_expense(exp["payer"], exp["amount"], exp["split"]) else "ERROR")
            nets = {u: b for u, b in sw.balances().items() if b != 0}
            if not nets:
                print("SETTLED")
            for user in sorted(nets):
                print(f"{user} {nets[user]:+d}")


        main()
    test_cases:
      - stdin: "{\"expenses\": [{\"payer\": \"A\", \"amount\": 100, \"split\": {\"type\": \"EQUAL\", \"users\": [\"A\", \"B\", \"C\"]}}]}"
        expected: "OK\nA +66\nB -33\nC -33"
        hidden: false
        weight: 1
      - stdin: "{\"expenses\": [{\"payer\": \"A\", \"amount\": 1001, \"split\": {\"type\": \"PERCENT\", \"percents\": {\"A\": 33, \"B\": 33, \"C\": 34}}}, {\"payer\": \"B\", \"amount\": 500, \"split\": {\"type\": \"EXACT\", \"amounts\": {\"A\": 200, \"C\": 200}}}, {\"payer\": \"C\", \"amount\": 90, \"split\": {\"type\": \"PERCENT\", \"percents\": {\"A\": 50, \"B\": 40}}}]}"
        expected: "OK\nERROR\nERROR\nA +670\nB -330\nC -340"
        hidden: true
        weight: 1
      - stdin: "{\"expenses\": [{\"payer\": \"A\", \"amount\": 600, \"split\": {\"type\": \"EQUAL\", \"users\": [\"B\", \"C\"]}}, {\"payer\": \"B\", \"amount\": 300, \"split\": {\"type\": \"EQUAL\", \"users\": [\"A\", \"C\"]}}, {\"payer\": \"C\", \"amount\": 0, \"split\": {\"type\": \"EQUAL\", \"users\": [\"A\"]}}, {\"payer\": \"C\", \"amount\": 10, \"split\": {\"type\": \"EQUAL\", \"users\": []}}]}"
        expected: "OK\nOK\nERROR\nERROR\nA +450\nC -450"
        hidden: true
        weight: 1
      - stdin: "{\"expenses\": [{\"payer\": \"A\", \"amount\": 500, \"split\": {\"type\": \"EQUAL\", \"users\": [\"A\", \"B\"]}}, {\"payer\": \"B\", \"amount\": 500, \"split\": {\"type\": \"EQUAL\", \"users\": [\"A\", \"B\"]}}]}"
        expected: "OK\nOK\nSETTLED"
        hidden: true
        weight: 1
      - stdin: "{\"expenses\": [{\"payer\": \"X\", \"amount\": 7, \"split\": {\"type\": \"EQUAL\", \"users\": [\"A\", \"B\", \"C\", \"D\"]}}, {\"payer\": \"A\", \"amount\": 1000, \"split\": {\"type\": \"PERCENT\", \"percents\": {\"B\": 1, \"C\": 1, \"D\": 98}}}]}"
        expected: "OK\nOK\nA +998\nB -12\nC -12\nD -981\nX +7"
        hidden: true
        weight: 1
    explanation: "Compute shares first (base share, then hand out leftover paise in a fixed order), validate before mutating, and only then apply the deltas, so a rejected expense leaves balances untouched. Integers only: no float rounding."
  - id_key: d74-simplify-debts
    type: coding
    difficulty: advanced
    points: 5
    prompt: |-
      **Day 74 — Splitwise: simplify debts.** Implement `simplify(balances) -> list[tuple[str, str, int]]`. `balances` maps user to net paise (positive means owed money, negative means owes); the values sum to zero.

      Use exactly this greedy algorithm so the answer is unique:
      1. Repeat while someone still owes money.
      2. Pick the debtor with the largest debt; on a tie, the alphabetically first name.
      3. Pick the creditor with the largest credit; on a tie, the alphabetically first name.
      4. Emit `(debtor, creditor, min(debt, credit))` and reduce both balances by that amount.

      Input JSON: `{"balances": {"A": -300, "B": 100, "C": 200}}`. The harness prints one line `<debtor> pays <creditor> <amount>` per transfer, or `SETTLED` when the list is empty.
    languages: [python]
    starter_code:
      python: |
        # ===== YOUR CODE: implement the function below =====
        def simplify(balances):
            """Return the list of (debtor, creditor, amount) transfers."""

        # ===== HARNESS (provided: do not edit below this line) =====
        import json
        import sys


        def main():
            transfers = simplify(json.loads(sys.stdin.read())["balances"])
            if not transfers:
                print("SETTLED")
            for debtor, creditor, amount in transfers:
                print(f"{debtor} pays {creditor} {amount}")


        main()
    test_cases:
      - stdin: "{\"balances\": {\"A\": -300, \"B\": 100, \"C\": 200}}"
        expected: "A pays C 200\nA pays B 100"
        hidden: false
        weight: 1
      - stdin: "{\"balances\": {\"A\": 200, \"B\": -100, \"C\": -100}}"
        expected: "B pays A 100\nC pays A 100"
        hidden: true
        weight: 1
      - stdin: "{\"balances\": {\"A\": 0, \"B\": 0}}"
        expected: "SETTLED"
        hidden: true
        weight: 1
      - stdin: "{\"balances\": {\"D\": -250, \"A\": -250, \"B\": 300, \"C\": 200}}"
        expected: "A pays B 250\nD pays C 200\nD pays B 50"
        hidden: true
        weight: 1
      - stdin: "{\"balances\": {\"A\": 50, \"B\": 50, \"C\": -30, \"D\": -70}}"
        expected: "D pays A 50\nC pays B 30\nD pays B 20"
        hidden: true
        weight: 1
    explanation: "Recompute the largest debtor and creditor each round (sort key `(-amount, name)`), settle `min(debt, credit)`, and at least one person reaches zero every round, so the loop ends in fewer than n transfers."
  - id_key: d75-logger-sinks
    type: coding
    difficulty: advanced
    points: 6
    prompt: |-
      **Day 75 — Logger library.** Implement `Logger(level)` with `add_sink(name, level, fmt)`, `log(ts, level, msg)` and `lines(name) -> list[str]`.

      Rules:
      - Levels in order: `DEBUG` < `INFO` < `WARN` < `ERROR`.
      - `log` drops the event if its level is below the logger's level. Otherwise every sink whose own level is at or below the event level receives one formatted line.
      - Formats: `plain` -> `LEVEL msg`; `full` -> `[ts] LEVEL msg`; `json` -> `json.dumps({"ts": ts, "level": level, "msg": msg})` (default separators).
      - Sinks are in-memory lists, one per name, keeping arrival order. Guard each sink's append and the sink registry with a `threading.Lock` so the library is safe to call from many threads; the harness itself is single-threaded so output stays deterministic.

      Input JSON: `{"level": str, "sinks": [{"name", "level", "format"}], "events": [[ts, level, msg], ...]}`. The harness prints, for each sink in configuration order, a header `== <name> ==` followed by its lines.
    languages: [python]
    starter_code:
      python: |
        # ===== YOUR CODE: implement the classes below =====
        # Suggested design: a Formatter per format, a Sink (list + Lock + level), and Logger.
        class Logger:
            def __init__(self, level):
                """Store the global minimum level."""

            def add_sink(self, name, level, fmt):
                """Register an in-memory sink with its own level and format."""

            def log(self, ts, level, msg):
                """Format and deliver the event to every interested sink."""

            def lines(self, name):
                """Return a copy of the lines stored by the sink."""

        # ===== HARNESS (provided: do not edit below this line) =====
        import json
        import sys


        def main():
            cfg = json.loads(sys.stdin.read())
            logger = Logger(cfg["level"])
            for sink in cfg["sinks"]:
                logger.add_sink(sink["name"], sink["level"], sink["format"])
            for ts, level, msg in cfg["events"]:
                logger.log(ts, level, msg)
            for sink in cfg["sinks"]:
                print("== " + sink["name"] + " ==")
                for line in logger.lines(sink["name"]):
                    print(line)


        main()
    test_cases:
      - stdin: "{\"level\": \"INFO\", \"sinks\": [{\"name\": \"console\", \"level\": \"DEBUG\", \"format\": \"plain\"}, {\"name\": \"file\", \"level\": \"WARN\", \"format\": \"json\"}], \"events\": [[1, \"DEBUG\", \"boot\"], [2, \"INFO\", \"ready\"], [3, \"WARN\", \"disk 91%\"], [4, \"ERROR\", \"crash\"]]}"
        expected: "== console ==\nINFO ready\nWARN disk 91%\nERROR crash\n== file ==\n{\"ts\": 3, \"level\": \"WARN\", \"msg\": \"disk 91%\"}\n{\"ts\": 4, \"level\": \"ERROR\", \"msg\": \"crash\"}"
        hidden: false
        weight: 1
      - stdin: "{\"level\": \"DEBUG\", \"sinks\": [{\"name\": \"a\", \"level\": \"ERROR\", \"format\": \"full\"}, {\"name\": \"b\", \"level\": \"INFO\", \"format\": \"full\"}], \"events\": [[10, \"DEBUG\", \"x\"], [11, \"INFO\", \"y\"], [12, \"ERROR\", \"say \\\"hi\\\"\"]]}"
        expected: "== a ==\n[12] ERROR say \"hi\"\n== b ==\n[11] INFO y\n[12] ERROR say \"hi\""
        hidden: true
        weight: 1
      - stdin: "{\"level\": \"ERROR\", \"sinks\": [{\"name\": \"only\", \"level\": \"DEBUG\", \"format\": \"plain\"}], \"events\": [[1, \"WARN\", \"dropped\"], [2, \"ERROR\", \"kept\"]]}"
        expected: "== only ==\nERROR kept"
        hidden: true
        weight: 1
      - stdin: "{\"level\": \"DEBUG\", \"sinks\": [{\"name\": \"quiet\", \"level\": \"ERROR\", \"format\": \"json\"}], \"events\": [[1, \"INFO\", \"none\"]]}"
        expected: "== quiet =="
        hidden: true
        weight: 1
    explanation: "Filter by the logger level first, then by each sink level. Formatting happens outside the lock; only the shared list append is guarded. Copy the sink list before iterating so adding a sink never races with delivery."
  - id_key: d75-lock-scope
    type: mcq
    difficulty: advanced
    points: 3
    prompt: |-
      **Day 75 — What to lock.** Two threads call `logger.log(...)` concurrently on a logger with three in-memory sinks. Which design is correct and keeps contention low?
    multiple: false
    options:
      - text: "One lock per sink around its own list append, and format the message before taking the lock"
        correct: true
      - text: "No lock at all, because the GIL makes every sequence of operations atomic"
        correct: false
      - text: "One global lock held while formatting and writing to every sink"
        correct: false
      - text: "A lock only around `counter += 1`; list appends never need protection of any kind"
        correct: false
    explanation: "The GIL makes single bytecodes safe but not multi-step read-modify-write sequences or multi-sink delivery. Locking per sink protects the shared structure, and doing formatting outside the lock keeps the critical section tiny. A single global lock works but serialises slow sinks."
  - id_key: d75-counter-race
    type: mcq
    difficulty: intermediate
    points: 2
    prompt: |-
      **Day 75 — Spot the race.** A sink keeps `self.count = 0` and every call does `self.count += 1` from many threads without a lock. After 8 threads each log 10,000 messages, what can you rely on?
    multiple: false
    options:
      - text: "The count is always exactly 80,000 because of the GIL"
        correct: false
      - text: "The final count may be less than 80,000, because `+=` is a read, add and write that threads can interleave"
        correct: true
      - text: "The program raises RuntimeError on the first collision"
        correct: false
      - text: "The count may be larger than 80,000 because of duplicated increments"
        correct: false
    explanation: "`self.count += 1` compiles to several bytecodes; a thread switch between the load and the store loses updates. Use a lock (or `itertools.count` / a queue consumer) for counters."
  - id_key: d76-snake-ladder
    type: coding
    difficulty: advanced
    points: 6
    prompt: |-
      **Day 76 — Snake and Ladder with swappable rules.** Implement `Game(size, snakes, ladders, players, finish, extra_turn_on_six)` with `play(dice) -> list[str]`. `snakes` and `ladders` map a start square to an end square (no chains). Everyone starts at square 0; players move in list order and the dice values are consumed from `dice` in order.

      For each roll `d` by the current player at `pos`:
      1. `target = pos + d`.
      2. If `target > size`: finish rule `exact` leaves the player where they are; rule `bounce` reflects the excess back, `target = size - (target - size)`.
      3. If `target` is a snake or ladder start, jump to its end (once).
      4. Emit `<player> rolled <d>: <pos> -> <final>` and append ` (snake)` or ` (ladder)` when a jump happened.
      5. If the final square equals `size`, emit `WINNER <player>` and stop.
      6. The turn passes to the next player, unless `extra_turn_on_six` is true and `d == 6`, in which case the same player rolls again.

      If the dice run out first, emit `NO WINNER` as the last line. Input JSON: `{"size", "snakes": {"17": 4}, "ladders": {"3": 22}, "players": [...], "rules": {"finish": "exact"|"bounce", "extra_turn_on_six": bool}, "dice": [...]}`. The harness prints each returned line.
    languages: [python]
    starter_code:
      python: |
        # ===== YOUR CODE: implement the class below =====
        # Keep the finish rule swappable: one small class or function per rule, chosen by name.
        class Game:
            def __init__(self, size, snakes, ladders, players, finish, extra_turn_on_six):
                """Store the board, players and the chosen rules."""

            def play(self, dice):
                """Consume dice in order and return the output lines."""

        # ===== HARNESS (provided: do not edit below this line) =====
        import json
        import sys


        def main():
            cfg = json.loads(sys.stdin.read())
            game = Game(
                cfg["size"],
                {int(k): v for k, v in cfg["snakes"].items()},
                {int(k): v for k, v in cfg["ladders"].items()},
                cfg["players"],
                cfg["rules"]["finish"],
                cfg["rules"]["extra_turn_on_six"],
            )
            for line in game.play(cfg["dice"]):
                print(line)


        main()
    test_cases:
      - stdin: "{\"size\": 30, \"snakes\": {\"17\": 4, \"27\": 1}, \"ladders\": {\"3\": 22, \"5\": 8}, \"players\": [\"A\", \"B\"], \"rules\": {\"finish\": \"exact\", \"extra_turn_on_six\": false}, \"dice\": [3, 5, 4, 2, 6, 6, 1, 4, 3, 2]}"
        expected: "A rolled 3: 0 -> 22 (ladder)\nB rolled 5: 0 -> 8 (ladder)\nA rolled 4: 22 -> 26\nB rolled 2: 8 -> 10\nA rolled 6: 26 -> 26\nB rolled 6: 10 -> 16\nA rolled 1: 26 -> 1 (snake)\nB rolled 4: 16 -> 20\nA rolled 3: 1 -> 4\nB rolled 2: 20 -> 22\nNO WINNER"
        hidden: false
        weight: 1
      - stdin: "{\"size\": 10, \"snakes\": {}, \"ladders\": {}, \"players\": [\"A\", \"B\"], \"rules\": {\"finish\": \"exact\", \"extra_turn_on_six\": false}, \"dice\": [6, 1, 6, 5, 4, 1, 3, 1]}"
        expected: "A rolled 6: 0 -> 6\nB rolled 1: 0 -> 1\nA rolled 6: 6 -> 6\nB rolled 5: 1 -> 6\nA rolled 4: 6 -> 10\nWINNER A"
        hidden: true
        weight: 1
      - stdin: "{\"size\": 10, \"snakes\": {\"8\": 2}, \"ladders\": {}, \"players\": [\"A\", \"B\"], \"rules\": {\"finish\": \"bounce\", \"extra_turn_on_six\": false}, \"dice\": [6, 3, 6, 1, 6, 2, 4, 5]}"
        expected: "A rolled 6: 0 -> 6\nB rolled 3: 0 -> 3\nA rolled 6: 6 -> 2 (snake)\nB rolled 1: 3 -> 4\nA rolled 6: 2 -> 2 (snake)\nB rolled 2: 4 -> 6\nA rolled 4: 2 -> 6\nB rolled 5: 6 -> 9\nNO WINNER"
        hidden: true
        weight: 1
      - stdin: "{\"size\": 12, \"snakes\": {}, \"ladders\": {\"4\": 12}, \"players\": [\"X\", \"Y\", \"Z\"], \"rules\": {\"finish\": \"exact\", \"extra_turn_on_six\": true}, \"dice\": [6, 6, 3, 2, 2]}"
        expected: "X rolled 6: 0 -> 6\nX rolled 6: 6 -> 12\nWINNER X"
        hidden: true
        weight: 1
      - stdin: "{\"size\": 20, \"snakes\": {\"15\": 5}, \"ladders\": {}, \"players\": [\"P\"], \"rules\": {\"finish\": \"bounce\", \"extra_turn_on_six\": true}, \"dice\": [6, 6, 3]}"
        expected: "P rolled 6: 0 -> 6\nP rolled 6: 6 -> 12\nP rolled 3: 12 -> 5 (snake)\nNO WINNER"
        hidden: true
        weight: 1
    explanation: "Rules are data: a dictionary of finish functions keyed by name keeps `Game` closed to change. The jump is applied after the overshoot rule and a win is checked on the final square only."
  - id_key: d76-tic-tac-toe
    type: coding
    difficulty: intermediate
    points: 5
    prompt: |-
      **Day 76 — Tic-Tac-Toe with a configurable win length.** Implement `TicTacToe(n, k)` on an `n` by `n` board where `k` marks in a row (horizontal, vertical or either diagonal) win. `X` always moves first and players alternate.

      `move(r, c) -> str` returns exactly one of:
      - `GAME OVER` if the game already ended (the board is not changed).
      - `INVALID` if the cell is outside the board or already taken (the same player moves again).
      - `X WINS` or `O WINS` if this move completes `k` in a row.
      - `DRAW` if the board is now full and nobody won.
      - `OK` otherwise.

      Input JSON: `{"n": int, "k": int, "moves": [[row, col], ...]}`. The harness prints one result per move. Check only lines through the last move, not the whole board.
    languages: [python]
    starter_code:
      python: |
        # ===== YOUR CODE: implement the class below =====
        class TicTacToe:
            def __init__(self, n, k):
                """Create an empty n x n board that needs k in a row."""

            def move(self, r, c):
                """Apply the move for the current player and return the status string."""

        # ===== HARNESS (provided: do not edit below this line) =====
        import json
        import sys


        def main():
            cfg = json.loads(sys.stdin.read())
            game = TicTacToe(cfg["n"], cfg["k"])
            for r, c in cfg["moves"]:
                print(game.move(r, c))


        main()
    test_cases:
      - stdin: "{\"n\": 3, \"k\": 3, \"moves\": [[0, 0], [0, 1], [1, 1], [0, 1], [3, 3], [0, 2], [2, 2], [2, 0]]}"
        expected: "OK\nOK\nOK\nINVALID\nINVALID\nOK\nX WINS\nGAME OVER"
        hidden: false
        weight: 1
      - stdin: "{\"n\": 3, \"k\": 3, \"moves\": [[0, 0], [0, 1], [0, 2], [1, 1], [1, 0], [1, 2], [2, 1], [2, 0], [2, 2]]}"
        expected: "OK\nOK\nOK\nOK\nOK\nOK\nOK\nOK\nDRAW"
        hidden: true
        weight: 1
      - stdin: "{\"n\": 4, \"k\": 3, \"moves\": [[0, 3], [0, 0], [1, 2], [3, 3], [2, 1], [1, 1]]}"
        expected: "OK\nOK\nOK\nOK\nX WINS\nGAME OVER"
        hidden: true
        weight: 1
      - stdin: "{\"n\": 3, \"k\": 3, \"moves\": [[0, 0], [0, 1], [0, 2], [1, 1], [2, 0], [1, 0], [1, 2], [2, 1], [2, 2]]}"
        expected: "OK\nOK\nOK\nOK\nOK\nOK\nOK\nO WINS\nGAME OVER"
        hidden: true
        weight: 1
    explanation: "Count the run through the last move in four directions (both ways along each). That is O(k) per move instead of scanning the whole board, and `k` is just a number so a different win length needs no new code."
  - id_key: d76-swappable-rules
    type: mcq
    difficulty: intermediate
    points: 2
    prompt: |-
      **Day 76 — Designing for swappable rules.** Snake and Ladder must support a new finishing rule next month without editing `Game.play`. Which design achieves that?
    multiple: false
    options:
      - text: "Pass a rule object (strategy) into `Game`, so a new rule is a new class registered by name"
        correct: true
      - text: "Add another `if finish == ...` branch inside `play` for every new rule"
        correct: false
      - text: "Subclass `Game` once per rule and copy the whole `play` method"
        correct: false
      - text: "Store the rule name in a global variable that `play` reads"
        correct: false
    explanation: "This is the Strategy pattern: the stable algorithm (`play`) depends on an interface, and variants plug in from outside. Branching or copying forces a change to tested code for every new rule."
  - id_key: d77-bookmyshow
    type: coding
    difficulty: expert
    points: 8
    prompt: |-
      **Day 77 — Timed LLD (90 minutes): BookMyShow seat booking.** Implement `Show(seats, hold_ttl)` for one show. Every method receives `now` (an integer) from the command and returns the exact output string.

      - `hold(now, user, seats) -> str`: all-or-nothing hold of the listed seats. A hold made at time `t` is active while `now < t + hold_ttl` and expires at `t + hold_ttl`. Checks, in this order:
        1. Empty list or repeated seat -> `INVALID`.
        2. The user already has an active hold -> `ALREADY_HOLDING`.
        3. First seat in the given order that is not in the show -> `UNKNOWN_SEAT <seat>`.
        4. First seat in the given order that is booked or actively held by someone else -> `UNAVAILABLE <seat>`.
        5. Otherwise record the hold and return `HELD <seats joined by comma in the given order>`.
        A user whose previous hold has expired may hold again (the old record is replaced).
      - `confirm(now, user) -> str`: active hold -> the seats become booked, the hold is removed, return `CONFIRMED <seats>` (given order). Hold exists but expired -> remove it and return `EXPIRED`. No record -> `NO_HOLD`.
      - `release(now, user) -> str`: active hold -> remove it, return `RELEASED <number of seats>`. Expired or missing -> remove any record and return `NOTHING`.
      - `status(now) -> str`: `AVAILABLE <a> HELD <h> BOOKED <b>` where HELD counts only active holds and AVAILABLE is the rest.

      A seat can never end up booked twice or held by two users. Input JSON: `{"seats": [...], "hold_ttl": int, "commands": [["HOLD", ts, user, [seats]], ["CONFIRM", ts, user], ["RELEASE", ts, user], ["STATUS", ts]]}`; the harness prints each returned string.
    languages: [python]
    starter_code:
      python: |
        # ===== YOUR CODE: implement the class below =====
        class Show:
            def __init__(self, seats, hold_ttl):
                """Remember the seats, booked seats and the per-user holds."""

            def hold(self, now, user, seats):
                """All-or-nothing hold; return the exact result string."""

            def confirm(self, now, user):
                """Turn an active hold into bookings."""

            def release(self, now, user):
                """Give up the user's hold."""

            def status(self, now):
                """Return the AVAILABLE / HELD / BOOKED summary."""

        # ===== HARNESS (provided: do not edit below this line) =====
        import json
        import sys


        def main():
            cfg = json.loads(sys.stdin.read())
            show = Show(cfg["seats"], cfg["hold_ttl"])
            for cmd in cfg["commands"]:
                op = cmd[0]
                if op == "HOLD":
                    print(show.hold(cmd[1], cmd[2], cmd[3]))
                elif op == "CONFIRM":
                    print(show.confirm(cmd[1], cmd[2]))
                elif op == "RELEASE":
                    print(show.release(cmd[1], cmd[2]))
                else:
                    print(show.status(cmd[1]))


        main()
    test_cases:
      - stdin: "{\"seats\": [\"A1\", \"A2\", \"A3\", \"B1\", \"B2\"], \"hold_ttl\": 30, \"commands\": [[\"HOLD\", 0, \"u1\", [\"A1\", \"A2\"]], [\"HOLD\", 5, \"u2\", [\"A2\", \"B1\"]], [\"HOLD\", 5, \"u2\", [\"B1\"]], [\"STATUS\", 6], [\"CONFIRM\", 10, \"u1\"], [\"HOLD\", 11, \"u3\", [\"A1\"]], [\"STATUS\", 12], [\"CONFIRM\", 12, \"u1\"]]}"
        expected: "HELD A1,A2\nUNAVAILABLE A2\nHELD B1\nAVAILABLE 2 HELD 3 BOOKED 0\nCONFIRMED A1,A2\nUNAVAILABLE A1\nAVAILABLE 2 HELD 1 BOOKED 2\nNO_HOLD"
        hidden: false
        weight: 1
      - stdin: "{\"seats\": [\"A1\", \"A2\", \"A3\"], \"hold_ttl\": 10, \"commands\": [[\"HOLD\", 0, \"u1\", [\"A1\", \"A2\"]], [\"HOLD\", 9, \"u2\", [\"A2\"]], [\"HOLD\", 10, \"u2\", [\"A2\"]], [\"STATUS\", 10], [\"CONFIRM\", 10, \"u1\"], [\"CONFIRM\", 15, \"u2\"], [\"STATUS\", 25]]}"
        expected: "HELD A1,A2\nUNAVAILABLE A2\nHELD A2\nAVAILABLE 2 HELD 1 BOOKED 0\nEXPIRED\nCONFIRMED A2\nAVAILABLE 2 HELD 0 BOOKED 1"
        hidden: false
        weight: 1
      - stdin: "{\"seats\": [\"A1\", \"A2\"], \"hold_ttl\": 10, \"commands\": [[\"HOLD\", 0, \"u1\", [\"A1\"]], [\"HOLD\", 1, \"u1\", [\"A2\"]], [\"HOLD\", 1, \"u2\", [\"Z9\"]], [\"HOLD\", 1, \"u2\", []], [\"HOLD\", 1, \"u2\", [\"A2\", \"A2\"]], [\"RELEASE\", 2, \"u1\"], [\"RELEASE\", 2, \"u1\"], [\"HOLD\", 3, \"u2\", [\"A1\", \"A2\"]], [\"RELEASE\", 20, \"u2\"], [\"STATUS\", 20]]}"
        expected: "HELD A1\nALREADY_HOLDING\nUNKNOWN_SEAT Z9\nINVALID\nINVALID\nRELEASED 1\nNOTHING\nHELD A1,A2\nNOTHING\nAVAILABLE 2 HELD 0 BOOKED 0"
        hidden: true
        weight: 1
      - stdin: "{\"seats\": [\"A1\", \"A2\", \"A3\", \"A4\"], \"hold_ttl\": 5, \"commands\": [[\"HOLD\", 0, \"a\", [\"A1\"]], [\"HOLD\", 0, \"b\", [\"A2\"]], [\"CONFIRM\", 4, \"a\"], [\"HOLD\", 5, \"c\", [\"A2\", \"A1\"]], [\"HOLD\", 5, \"c\", [\"A2\", \"A3\"]], [\"CONFIRM\", 6, \"c\"], [\"HOLD\", 7, \"b\", [\"A3\"]], [\"CONFIRM\", 8, \"b\"], [\"STATUS\", 9]]}"
        expected: "HELD A1\nHELD A2\nCONFIRMED A1\nUNAVAILABLE A1\nHELD A2,A3\nCONFIRMED A2,A3\nUNAVAILABLE A3\nEXPIRED\nAVAILABLE 1 HELD 0 BOOKED 3"
        hidden: true
        weight: 1
    explanation: "Treat expiry as data, not a cleanup job: a hold blocks seats only while `now < expires`, so seats free up exactly on time without a sweeper. Because booked seats and active holds are checked before any mutation, double-booking is impossible. With a real database you would enforce the same invariant with a unique constraint on (show, seat)."
  - id_key: d77-double-booking
    type: mcq
    difficulty: advanced
    points: 3
    prompt: |-
      **Day 77 — Preventing double booking in production.** Two users confirm the same seat at the same instant on two app servers. Which approach is actually safe?
    multiple: false
    options:
      - text: "A database unique constraint on (show_id, seat_id) or a conditional update, so exactly one transaction wins"
        correct: true
      - text: "An in-process `if seat in booked` check before the insert"
        correct: false
      - text: "A longer hold TTL so conflicts never happen"
        correct: false
      - text: "Retrying the request on the client until it succeeds"
        correct: false
    explanation: "In-memory checks cannot see another server. The database is the single arbiter: let one insert or `UPDATE ... WHERE status = 'HELD' AND holder = ?` succeed and treat the rest as conflicts."
---

# Days 71–77: LLD and machine coding

Every coding question here gives you a small harness that reads a JSON command list from standard input and prints results. You write the class (or classes) in the clearly marked area at the top of the starter file; the harness below the marker is provided and must not change. All time is injected as integer timestamps in the commands, so every run is deterministic and judged by exact stdout match. **Run** checks the visible cases; **Submit** adds the hidden ones.

## Day 71: Rate limiter

- Token bucket (auto-checked): per-user buckets, integer refill, capacity clamp.
- Sliding window (auto-checked): per-user log, boundary at exactly `now - window`, denied requests do not count.
- Concept check (auto-checked): why a fixed-window counter allows a 2x burst.
- Not auto-checked, definition of done: put both classes behind one `RateLimiter` base class with a single `allow(user, now)` method; write a table of at least 6 parametrized cases for each class; explain out loud when you would choose each (memory per user, burst behaviour, smoothness).

## Day 72: Parking lot

- Auto-checked: enum-based vehicle sizes, best-fit slot allocation, park/leave/free-count simulation.
- Not auto-checked, definition of done: move allocation behind an `AllocationStrategy` class with a `NearestSlot` alternative and show that swapping it changes only one line of wiring; add a fee calculator that takes entry and exit timestamps.

## Day 73: In-memory KV store

- Auto-checked: `SET` with optional TTL, `GET`, `DEL`, `COUNT`, nested `BEGIN`/`COMMIT`/`ROLLBACK`, all using the timestamps in the commands.
- Not auto-checked, definition of done: write down the complexity of `get` inside three nested transactions and one way to make it constant-time with copy-on-write snapshots, and the memory trade-off you pay.

## Day 74: Splitwise

- Splits (auto-checked): equal, exact and percent splits in integer paise with a spelled-out remainder rule, plus net balances.
- Simplify debts (auto-checked): greedy settlement with deterministic tie-breaking.
- Not auto-checked, definition of done: explain why greedy settlement does not always minimise the number of transfers (it is NP-hard in general) and why that is acceptable for a group of ten people.

## Day 75: Logger library

- Auto-checked: levels, formatters (`plain`, `full`, `json`), several in-memory sinks with their own thresholds.
- Concept checks (auto-checked): what exactly must be locked, and for how long.
- Not auto-checked, definition of done: add a `FileSink` that writes with `open(path, "a")`, and a stress run with 8 threads and 10,000 messages that proves no line is lost or interleaved.

## Day 76: Game design

- Snake and Ladder (auto-checked): injected dice sequence, swappable finish rule (`exact` or `bounce`), optional extra turn on a six.
- Tic-Tac-Toe (auto-checked): n by n board with a configurable win length `k`, invalid-move and game-over handling.
- Not auto-checked, definition of done: the win condition and the dice must each sit behind their own class so a new rule is one new class and no edit to `Game`.

## Day 77: Revision and timed LLD

- Timed LLD, 90 minutes (auto-checked): BookMyShow seat booking with hold, confirm, release and expiry, and no double-booking.
- Not auto-checked, definition of done: redo 10 SQL window-function queries without notes, reusing the practice set from Day 61 in the SQL doc. Each must run and return the expected rows on your own sample table; time yourself at 6 minutes per query.
- Revision: redo one earlier LLD from a blank file in 25 minutes.
