---
kind: lesson
stable_key: interview-prep-45/note-dsa1-array-classics
course: interview-prep-45
section: dsa
section_title: Data Structures & Algorithms
section_position: 2
title: 'Notes: Array Classics (Kadane, Prefix/Suffix, Dutch Flag, Boyer-Moore)'
position: 101
estimated_minutes: 30
source:
  - knowledge/dsa/arrays-strings.md
---

Arrays and Hashing, Two Pointers, Sliding Window and Binary Search already cover Two Sum, 3Sum, in-place removal, the variable window and the binary search templates. This note adds the classic one-pass array tricks those lessons don't teach: Kadane's maximum subarray, prefix and suffix products (Product of Array Except Self), the Dutch National Flag three-way partition, Boyer-Moore majority vote, the "take from both ends" window trick, and a rule for pairing `mid` rounding with boundary updates in binary search.

## Kadane's algorithm: Maximum Subarray

[LeetCode 53](https://leetcode.com/problems/maximum-subarray/)

**Key idea:** a running sum that has gone negative can only make any later subarray smaller. So at each element, choose between extending the current run and starting a new run at this element.

```python
def max_sub_array(nums: list[int]) -> int:
    current = best = nums[0]          # start from nums[0], not 0
    for num in nums[1:]:
        current = max(num, current + num)   # extend, or restart here
        best = max(best, current)
    return best
```

**Complexity:** O(n) time, O(1) space.

**Common mistake:** setting `current = best = 0` at the start. For an array that is all negative, such as `[-3, -1, -2]`, that returns `0`, an empty subarray, when the answer is `-1`. Start from `nums[0]`.

This is really a DP: `current` is `dp[i]`, the best sum of a subarray that **ends at** `i`. The space is O(1) because `dp[i]` only depends on `dp[i-1]`.

**Follow-up you may get:** return the start and end indices too. Record a candidate start whenever you restart (when `num > current + num`). Copy that start into the answer whenever `best` improves.

## Prefix and suffix products: Product of Array Except Self

[LeetCode 238](https://leetcode.com/problems/product-of-array-except-self/)

`answer[i]` is the product of everything to the **left** of `i` times the product of everything to the **right** of `i`. Make one pass to write the left products into the output array. Then make a second pass from the right, multiplying in a running suffix product.

```python
def product_except_self(nums: list[int]) -> list[int]:
    n = len(nums)
    answer = [1] * n

    left = 1
    for i in range(n):               # answer[i] = product of nums[0..i-1]
        answer[i] = left
        left *= nums[i]

    right = 1
    for i in range(n - 1, -1, -1):   # multiply in product of nums[i+1..n-1]
        answer[i] *= right
        right *= nums[i]

    return answer
```

**Complexity:** O(n) time. The extra space is O(1), because by convention the output array doesn't count.

**Why not divide the total product by `nums[i]`?** The problem forbids division. Even if it didn't, any zero breaks that approach. With one zero, every position except the zero's own gets 0. With two or more zeros, every position gets 0. Prefix and suffix products handle zeros without any special cases.

The same left-pass/right-pass shape solves Trapping Rain Water (track the maximum height on each side instead of a product) and Candy (track the constraint from each side).

## Dutch National Flag: Sort Colors in one pass

[LeetCode 75](https://leetcode.com/problems/sort-colors/)

Sort an array of 0s, 1s and 2s in place, in one pass, without a sorting algorithm. Three pointers split the array into four regions:

```text
[0 .. low-1]   all 0s
[low .. mid-1] all 1s
[mid .. high]  not yet examined
[high+1 .. ]   all 2s
```

```python
def sort_colors(nums: list[int]) -> None:
    low, mid, high = 0, 0, len(nums) - 1
    while mid <= high:
        if nums[mid] == 0:
            nums[low], nums[mid] = nums[mid], nums[low]
            low += 1
            mid += 1          # the value swapped in came from [low..mid-1], so it is a 1
        elif nums[mid] == 2:
            nums[mid], nums[high] = nums[high], nums[mid]
            high -= 1         # do NOT advance mid: the value swapped in is unexamined
        else:
            mid += 1
```

**Complexity:** O(n) time, O(1) space.

**The one rule to remember:** advance `mid` only when you know the value now at `mid` is in its final region. After a swap with `low`, the value you get back has already been examined: it is a 1 (or it is the same element, when `low == mid`). After a swap with `high`, the value you get back comes from the unexamined region and must be checked on the next iteration.

The same three-way partition is what makes quicksort fast on inputs with many duplicate values: every element equal to the pivot lands in the middle region and is never recursed on.

```knowledge-check
{ "questions": [
    { "id": "dsa-notes-arrays-dutch-q1", "type": "mcq",
      "prompt": "In the Dutch National Flag algorithm, why is mid NOT incremented after swapping nums[mid] with nums[high]?",
      "options": [
        {"id": "a", "text": "The value swapped in from high is unexamined and could be 0, 1 or 2"},
        {"id": "b", "text": "Because high was decremented, mid must stay to keep the loop condition valid"},
        {"id": "c", "text": "It is an optimization; incrementing would also be correct"},
        {"id": "d", "text": "The value swapped in is always 2"}
      ],
      "correct": "a",
      "explanation": "Everything at index high and below, down to mid, is still unexamined. The new nums[mid] has to be classified on the next iteration. Skipping it can leave a 0 or a 2 stranded among the 1s." }
] }
```

## Boyer-Moore majority vote

[LeetCode 169](https://leetcode.com/problems/majority-element/)

Find the element that appears **more than n/2 times**. A hash map of counts works in O(n) space. Boyer-Moore does it in O(1) space by having the elements cancel each other out:

```python
def majority_element(nums: list[int]) -> int:
    candidate, count = None, 0
    for num in nums:
        if count == 0:
            candidate = num          # current candidate fully cancelled: adopt a new one
        count += 1 if num == candidate else -1
    return candidate
```

**Why it works:** each time the count drops, one copy of the candidate cancels against one different element. The majority element has more copies than all the other elements combined, so it can't be cancelled out completely. It is the candidate left standing at the end.

**Complexity:** O(n) time, O(1) space.

**Gotcha:** the algorithm always returns *some* candidate. It's only guaranteed to be correct when a majority element exists. If the problem doesn't promise one (for example, "return -1 if there is no majority"), make a second pass that counts the candidate and checks that `count > len(nums) // 2`.

**Extension:** Majority Element II ([LeetCode 229](https://leetcode.com/problems/majority-element-ii/)) asks for every element that appears more than n/3 times. There can be at most two such elements, so keep two candidates and two counts, and always verify both with a second pass.

```knowledge-check
{ "questions": [
    { "id": "dsa-notes-arrays-boyer-q1", "type": "mcq",
      "prompt": "Boyer-Moore returns 3 for [1, 2, 3]. What is wrong?",
      "options": [
        {"id": "a", "text": "Nothing is wrong with the algorithm: no majority exists, so a verification pass is required to reject the candidate"},
        {"id": "b", "text": "The count should start at 1"},
        {"id": "c", "text": "The array must be sorted first"},
        {"id": "d", "text": "The algorithm only works on even-length arrays"}
      ],
      "correct": "a",
      "explanation": "Boyer-Moore only guarantees the right answer when an element appears more than n/2 times. Without that promise, count the candidate in a second O(n) pass." }
] }
```

## Taking k items from both ends: Maximum Points from Cards

[LeetCode 1423](https://leetcode.com/problems/maximum-points-you-can-obtain-from-cards/)

You must take exactly `k` cards in total, each one from either the left end or the right end. Every valid choice is "`i` cards from the right and `k - i` from the left" for some `i` from 0 to k. So start with all `k` cards from the left, then trade one left card for one right card at a time:

```python
def max_score(card_points: list[int], k: int) -> int:
    n = len(card_points)
    window = sum(card_points[:k])    # i = 0: all k from the left
    best = window
    for i in range(1, k + 1):
        window += card_points[n - i] - card_points[k - i]   # swap one left card for one right card
        best = max(best, window)
    return best
```

**Complexity:** O(k) time, O(1) space.

**Equivalent view:** the cards you *don't* take always form one contiguous block of length `n - k` in the middle. So the answer is `total - (minimum sum of any window of length n - k)`, which is a plain fixed-size sliding window. Rewriting "take from both ends" as "leave a middle window" is a reusable trick. For example, Minimum Operations to Reduce X to Zero (LeetCode 1658) becomes "find the longest middle subarray that sums to `total - x`."

## Binary search: pairing `mid` rounding with the update

The Binary Search lesson covers the exact-match and lower-bound templates. Here is one more rule that prevents infinite loops in any `while lo < hi` search that keeps `mid` in range:

| Update that keeps `mid` | Required `mid` |
|---|---|
| `hi = mid` | floor: `mid = (lo + hi) // 2` |
| `lo = mid` | ceil: `mid = (lo + hi + 1) // 2` |
| `lo = mid + 1` / `hi = mid - 1` | either works |

**Why:** when `hi == lo + 1`, the floor of the midpoint is `lo`. If the branch you take sets `lo = mid`, nothing changes and the loop never ends. Rounding up makes `mid == hi`, so `lo = mid` always makes progress. The same reasoning applies in reverse to `hi = mid`.

Find Minimum in Rotated Sorted Array uses `hi = mid` with floor `mid`. "Last position where a condition holds" searches use `lo = mid` with ceil `mid`.

> **Remember:** Kadane: restart when the running sum hurts. Prefix/suffix: left pass, then right pass. Dutch flag: don't advance `mid` after swapping with `high`. Boyer-Moore: verify the candidate unless a majority is guaranteed. Binary search: `lo = mid` needs a ceil `mid`.
