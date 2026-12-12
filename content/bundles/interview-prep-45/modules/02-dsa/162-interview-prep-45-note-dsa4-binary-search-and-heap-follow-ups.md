---
kind: lesson
stable_key: interview-prep-45/note-dsa4-binary-search-and-heap-follow-ups
course: interview-prep-45
section: dsa
section_title: Data Structures & Algorithms
section_position: 2
title: 'Notes: Binary Search and Heap Follow-Up Questions'
position: 162
estimated_minutes: 25
source:
  - learning/interview-prep-60days/day18-binary-search.md
  - learning/interview-prep-60days/day19-heaps-priority-queues.md
---

Binary Search already teaches the exact-match and boundary templates, rotated arrays with unique values, the 2D matrix, and searching the answer with Capacity to Ship Packages. Heaps and Priority Queues covers the array layout, O(n) heapify, the negation trick, Kth Largest, Top K Frequent, Merge K Sorted Lists, and the running median. This note collects the follow-ups that come after those problems: where the insert position comes from, first and last occurrence, rotated arrays **with duplicates**, peak finding and ternary search, Koko Eating Bananas, the `heapq` calls that trip people up, and K Closest Points.

## Search Insert Position: why `lo` is the answer

Search Insert Position (LeetCode 35) is the exact-match loop with one change: when the target is missing, return `lo` instead of `-1`.

```python
def search_insert(nums: list[int], target: int) -> int:
    lo, hi = 0, len(nums) - 1
    while lo <= hi:
        mid = lo + (hi - lo) // 2
        if nums[mid] == target:
            return mid
        if nums[mid] < target:
            lo = mid + 1
        else:
            hi = mid - 1
    return lo    # everything before lo is < target, everything from lo on is > target


print(search_insert([1, 3, 5, 6], 2))   # 1
print(search_insert([1, 3, 5, 6], 7))   # 4
print(search_insert([1, 3, 5, 6], 0))   # 0
```

The loop keeps one invariant: every index left of `lo` holds a value smaller than the target, and every index right of `hi` holds a larger one. When the loop ends with `lo = hi + 1`, `lo` is the first slot whose value is not smaller, which is exactly the insertion point. In Python, `bisect.bisect_left(nums, target)` returns the same index.

## First and last position (LeetCode 34)

With duplicates, the range of a target is `[lower_bound(t), upper_bound(t) - 1]`. Lower bound is the first index with value `>= t`; upper bound is the first index with value `> t`. Both are the boundary template from the Binary Search lesson, and both come built in:

```python
from bisect import bisect_left, bisect_right

def search_range(nums: list[int], target: int) -> list[int]:
    left = bisect_left(nums, target)
    if left == len(nums) or nums[left] != target:
        return [-1, -1]
    return [left, bisect_right(nums, target) - 1]


print(search_range([5, 7, 7, 8, 8, 10], 8))   # [3, 4]
print(search_range([5, 7, 7, 8, 8, 10], 6))   # [-1, -1]
print(search_range([], 0))                    # [-1, -1]
```

Two O(log n) searches, never "find one match and walk outward", which is O(n) when the whole array is the target. If the interviewer bans `bisect`, write the two boundary loops yourself; the only difference is `<` against `<=` in the comparison. `bisect_right(nums, t) - bisect_left(nums, t)` is also the one-line way to count occurrences of `t` in a sorted list.

## Rotated sorted array with duplicates (LeetCode 81)

The unique-values version decides which half is sorted by comparing `nums[lo]` with `nums[mid]`. With duplicates, `nums[lo] == nums[mid]` tells you nothing. In `[1, 0, 1, 1, 1]` and `[1, 1, 1, 0, 1]`, `lo` and `mid` both hold `1`, but the pivot is on different sides.

The fix: when they are equal, drop `lo`. That is safe because `nums[mid]` is not the target and `nums[lo]` equals it, so `nums[lo]` is not the target either.

```python
def search_rotated_with_dupes(nums: list[int], target: int) -> bool:
    lo, hi = 0, len(nums) - 1
    while lo <= hi:
        mid = lo + (hi - lo) // 2
        if nums[mid] == target:
            return True
        if nums[lo] == nums[mid]:
            lo += 1                         # cannot tell which half is sorted; shrink by one
            continue
        if nums[lo] < nums[mid]:            # left half is sorted
            if nums[lo] <= target < nums[mid]:
                hi = mid - 1
            else:
                lo = mid + 1
        else:                               # right half is sorted
            if nums[mid] < target <= nums[hi]:
                lo = mid + 1
            else:
                hi = mid - 1
    return False


print(search_rotated_with_dupes([2, 5, 6, 0, 0, 1, 2], 0))   # True
print(search_rotated_with_dupes([2, 5, 6, 0, 0, 1, 2], 3))   # False
print(search_rotated_with_dupes([1, 0, 1, 1, 1], 0))         # True
```

State the cost honestly: the average case stays O(log n), but the worst case is **O(n)**. An array like `[1, 1, 1, 1, 0, 1, 1]` forces one-step shrinking almost all the way, and no algorithm can do better, because any unread `1` might be the hidden `0`. Interviewers ask this follow-up to see whether you notice.

## Peaks, slopes, and ternary search

Binary search needs a **monotonic yes/no question**, not a sorted array. Find Peak Element (LeetCode 162) has an unsorted array where `nums[i] != nums[i+1]` and the ends count as negative infinity; return the index of any element larger than its neighbors.

Ask "is the slope going up at `mid`?" If `nums[mid] < nums[mid+1]`, a peak must exist to the right (the values climb and eventually have to come down, at the latest at the edge). Otherwise one exists at `mid` or to its left.

```python
def find_peak_element(nums: list[int]) -> int:
    lo, hi = 0, len(nums) - 1
    while lo < hi:
        mid = lo + (hi - lo) // 2
        if nums[mid] < nums[mid + 1]:
            lo = mid + 1        # climbing: a peak is to the right
        else:
            hi = mid            # descending: mid may be the peak
    return lo


print(find_peak_element([1, 2, 3, 1]))            # 2
print(find_peak_element([1, 2, 1, 3, 5, 6, 4]))   # 5 (index 1 is also valid)
```

**Ternary search** is the textbook tool for the maximum or minimum of a unimodal function (rises then falls). It splits the range at two points and drops one third per step. On sorted data it is strictly worse than binary search: log₃(n) steps with 2 comparisons each is `2·log₃(n) ≈ 1.26·log₂(n)` comparisons, against `log₂(n)` for binary search. On integer domains, the slope comparison above (`f(mid)` against `f(mid + 1)`) does the same job as ternary search with plain binary search, so it is the version to write in an interview. Ternary search still earns its place on continuous (floating-point) domains.

## Koko Eating Bananas (LeetCode 875)

Koko has `piles` of bananas and `h` hours. At speed `k` she eats `k` bananas per hour from one pile, and a pile smaller than `k` still uses up the whole hour. Find the minimum `k` that finishes within `h` hours.

It is the same "search the answer" shape as Capacity to Ship Packages: the feasibility check "can she finish at speed `k`?" flips from no to yes once and stays yes. The range is `1` to `max(piles)`, because a faster speed than the largest pile never helps.

```python
def min_eating_speed(piles: list[int], h: int) -> int:
    def hours_needed(k: int) -> int:
        return sum((p + k - 1) // k for p in piles)   # ceil(p / k) without floats

    lo, hi = 1, max(piles)
    while lo < hi:
        mid = lo + (hi - lo) // 2
        if hours_needed(mid) <= h:
            hi = mid            # fast enough; try slower
        else:
            lo = mid + 1        # too slow
    return lo


print(min_eating_speed([3, 6, 7, 11], 8))          # 4
print(min_eating_speed([30, 11, 23, 4, 20], 5))    # 30
```

Time O(n log(max pile)). Use integer ceiling `(p + k - 1) // k`; `math.ceil(p / k)` goes through floats and can round wrongly for very large values. Split Array Largest Sum (LeetCode 410) is the same pattern again, with the range `max(nums)` to `sum(nums)`.

## `heapq` details that cost points

`heapq.heapify` works **in place** and returns `None`:

```python
import heapq

nums = [5, 3, 8, 1]
heap = heapq.heapify(nums)   # bug: heap is None
heapq.heapify(nums)          # correct: nums itself is now a heap
```

`heapify` on a full list is O(n); pushing n items one by one is O(n log n). If you have all the data up front, heapify it.

Two combined operations save a sift and read cleanly in top-K code:

| Call | Order | Returns |
|---|---|---|
| `heapq.heappushpop(h, x)` | push x, then pop the smallest | `min(x, h[0])`; if x is smaller than the root, x comes straight back and the heap is untouched |
| `heapq.heapreplace(h, x)` | pop the smallest, then push x | The old root, which may be larger than x; the heap must not be empty |

`heapreplace` tidies the size-k Kth Largest loop from the Heaps lesson: compare with the root first, and only when the new value beats it, swap it in with one sift instead of a push followed by a pop:

```python
import heapq

def kth_largest(nums: list[int], k: int) -> int:
    heap = []
    for x in nums:
        if len(heap) < k:
            heapq.heappush(heap, x)
        elif x > heap[0]:
            heapq.heapreplace(heap, x)   # evict the smallest of the current top k
    return heap[0]
```

## K Closest Points to Origin (LeetCode 973)

Return the `k` points nearest to `(0, 0)`. For the k **smallest** distances you keep a **max**-heap of size k, so the farthest of the current candidates sits at the root and is the one evicted. In Python that means negating the distance.

```python
import heapq

def k_closest(points: list[list[int]], k: int) -> list[list[int]]:
    heap = []                                  # (-squared distance, x, y)
    for x, y in points:
        d = x * x + y * y                      # no sqrt needed to compare distances
        if len(heap) < k:
            heapq.heappush(heap, (-d, x, y))
        elif -d > heap[0][0]:                  # closer than the farthest kept point
            heapq.heapreplace(heap, (-d, x, y))
    return [[x, y] for _, x, y in heap]


print(k_closest([[1, 3], [-2, 2]], 1))           # [[-2, 2]]
print(k_closest([[3, 3], [5, -1], [-2, 4]], 2))  # [[3, 3], [-2, 4]] in some order
```

Time O(n log k), space O(k). Comparing squared distances keeps everything in exact integers. The tuple's tie-breaker fields are plain ints, so ties never reach an unorderable object.

The general rule for picking the heap type: ask what you need to **throw away** quickly. For the k largest you discard the smallest candidate, so use a min-heap; for the k smallest (or closest) you discard the largest, so use a max-heap.

## Quick check

<details>
<summary>Why is searching a rotated sorted array with duplicates O(n) in the worst case?</summary>

When `nums[lo] == nums[mid]`, you cannot tell which half holds the pivot, so you can only discard one element. In an array that is all the same value except one, that happens on almost every step, and any unread element could be the odd one out.
</details>

<details>
<summary>What does `heapq.heappushpop(h, x)` return when `x` is smaller than `h[0]`?</summary>

It returns `x` itself and leaves the heap unchanged, because pushing `x` and then popping the smallest would remove `x` straight away.
</details>

<details>
<summary>In Koko Eating Bananas, why is the upper bound `max(piles)` rather than `sum(piles)`?</summary>

Each pile takes at least one full hour whatever the speed, so any speed above the largest pile still takes one hour per pile. Speeds above `max(piles)` can never beat `max(piles)`.
</details>
