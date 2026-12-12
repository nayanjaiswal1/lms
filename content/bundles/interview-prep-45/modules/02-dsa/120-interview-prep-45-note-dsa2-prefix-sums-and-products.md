---
kind: lesson
stable_key: interview-prep-45/note-dsa2-prefix-sums-and-products
course: interview-prep-45
section: dsa
section_title: Data Structures & Algorithms
section_position: 2
title: 'Notes: Prefix Sums and Prefix-Map Variants'
position: 120
estimated_minutes: 25
source:
  - learning/interview-prep-60days/day03-arrays-prefix-sums.md
---

The Sliding Window lesson ends by showing a prefix sum plus hash map as the fallback for "subarray sum equals k" when negatives break the window. This note treats prefix sums as a pattern in their own right: the `n + 1` array convention for range queries, the two rules that make the prefix-map trick correct, and two variants that change what the map stores (Contiguous Array and Subarray Sums Divisible by K). Prefix and suffix products (Product of Array Except Self) are in the Array Classics note.

## The prefix array and range queries

A prefix sum array stores running totals, so any range sum becomes one subtraction. Use size `n + 1` with a leading zero: then `sum(i..j)` is `prefix[j + 1] - prefix[i]` for every range, including ranges that start at index 0, with no special case.

```python
def build_prefix(nums: list[int]) -> list[int]:
    prefix = [0] * (len(nums) + 1)
    for i, x in enumerate(nums):
        prefix[i + 1] = prefix[i] + x
    return prefix

def range_sum(prefix: list[int], i: int, j: int) -> int:
    """Sum of nums[i..j], both ends inclusive."""
    return prefix[j + 1] - prefix[i]

prefix = build_prefix([2, 4, 1, 3, 5])   # [0, 2, 6, 7, 10, 15]
print(range_sum(prefix, 1, 3))            # 4 + 1 + 3 = 8
```

Building costs O(n) once; every query after that is O(1). This is the shape of Range Sum Query - Immutable (LeetCode 303). The same idea is what a SQL `SUM(...) OVER (ORDER BY ...)` running total computes.

Signals that a problem is secretly a prefix-sum problem:

- "sum of subarray", "sum between indices", "range sum query"
- "count subarrays with property X" where X depends on a sum
- a brute force whose inner loop keeps a running total

## The prefix-map trick: two rules that make it correct

The idea: at index `j` with running sum `S`, a subarray ending at `j` sums to `k` exactly when some earlier prefix equalled `S - k`. So you keep a map from prefix value to how often it has appeared, and look up `S - k` at every step.

Two details decide whether the code is right:

1. **Seed the map with `{0: 1}`.** The empty prefix (before index 0) has sum 0. Without the seed you miss every subarray that starts at index 0. With `nums = [3], k = 3`, the lookup is `counts[3 - 3] = counts[0]`, which must be 1.
2. **Look up before you insert.** If you insert the current prefix first, then with `k = 0` the lookup `counts[S - 0]` finds the entry you just added, which stands for the empty subarray ending here. On `[1, 2, 3]` with `k = 0`, the wrong order returns 3 instead of 0.

The `subarray_sum` code in the Sliding Window lesson follows both rules: `seen = {0: 1}` before the loop, and `seen.get(running_sum - k, 0)` before `seen[running_sum]` is incremented. O(n) time, O(n) space, and negatives are fine because nothing depends on the sum moving in one direction.

## Variant: store the first index, not a count

Contiguous Array (LeetCode 525): find the longest subarray of a binary array with equal numbers of 0s and 1s. Map each 0 to -1; "equal counts" becomes "subarray sum is 0", which means two equal prefix values. Since you want the **longest** such subarray, the map stores the **first index** each prefix value appeared at, and is never overwritten. The seed becomes `{0: -1}`: the empty prefix "ends" just before index 0.

```python
def find_max_length(nums: list[int]) -> int:
    first_seen = {0: -1}
    running = 0
    best = 0
    for i, x in enumerate(nums):
        running += 1 if x == 1 else -1
        if running in first_seen:
            best = max(best, i - first_seen[running])
        else:
            first_seen[running] = i    # keep the earliest index only
    return best

print(find_max_length([0, 0, 1, 0, 0, 0, 1, 1]))   # 6
```

What the map stores follows from the question:

| Question | Map value | Seed |
|---|---|---|
| How many subarrays...? | count of each prefix | `{0: 1}` |
| Longest subarray...? | first index of each prefix | `{0: -1}` |
| Shortest subarray...? | latest index of each prefix (overwrite) | `{0: -1}` |

## Variant: prefix sums modulo k

Subarray Sums Divisible by K (LeetCode 974): `sum(i..j)` is divisible by `k` exactly when `prefix[j + 1]` and `prefix[i]` leave the same remainder. So count remainders instead of raw sums.

```python
from collections import defaultdict

def subarrays_div_by_k(nums: list[int], k: int) -> int:
    counts = defaultdict(int)
    counts[0] = 1
    running = 0
    total = 0
    for x in nums:
        running = (running + x) % k
        total += counts[running]
        counts[running] += 1
    return total

print(subarrays_div_by_k([4, 5, 0, -2, -3, 1], 5))   # 7
```

Gotcha with negatives: Python's `%` always returns a value in `[0, k)`, so `-2 % 5 == 3`. In Java, JavaScript, C and C++, `-2 % 5` is `-2`, and remainders 3 and -2 would land in different buckets even though they are the same class. Normalize with `((x % k) + k) % k` in those languages.

```knowledge-check
{ "questions": [
    { "id": "ip45-notes-dsa2-prefix-q1", "type": "mcq", "prompt": "In the prefix-map solution for counting subarrays with sum k, what breaks if you insert the current prefix into the map before looking up `running - k`?",
      "options": [
        {"id":"a","text":"Nothing, the order does not matter"},
        {"id":"b","text":"With k = 0, each index matches its own just-inserted prefix and counts an empty subarray"},
        {"id":"c","text":"Negative numbers stop working"},
        {"id":"d","text":"The algorithm becomes O(n^2)"}],
      "correct": "b",
      "explanation": "The just-inserted entry represents the empty subarray ending at the current index. With k = 0, the lookup finds it, overcounting by one per index." },
    { "id": "ip45-notes-dsa2-prefix-q2", "type": "mcq", "prompt": "For Contiguous Array (longest subarray with equal 0s and 1s), what should the map store for each prefix value?",
      "options": [
        {"id":"a","text":"How many times the prefix value appeared"},
        {"id":"b","text":"The latest index it appeared at"},
        {"id":"c","text":"The first index it appeared at, never overwritten"},
        {"id":"d","text":"The sum of all indices where it appeared"}],
      "correct": "c",
      "explanation": "The longest subarray between two equal prefixes uses the earliest occurrence, so keep the first index and seed with {0: -1}." }
] }
```

## Recap

- Prefix array of size `n + 1`: `sum(i..j) = prefix[j + 1] - prefix[i]`.
- Prefix map: seed the empty prefix, look up before inserting.
- Counting uses counts; longest uses first index; shortest uses latest index; modular problems bucket by remainder (normalize negatives outside Python).
