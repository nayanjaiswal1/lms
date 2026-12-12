---
kind: lesson
stable_key: interview-prep-45/note-dsa2-trapping-rain-water
course: interview-prep-45
section: dsa
section_title: Data Structures & Algorithms
section_position: 2
title: 'Notes: Trapping Rain Water and Converging-Pointer Proofs'
position: 121
estimated_minutes: 25
source:
  - learning/interview-prep-60days/day02-arrays-two-pointers.md
  - learning/interview-prep-60days/day05-strings-greedy-two-pointers.md
---

The Two Pointers lesson covers 3Sum and Container With Most Water. This note adds the problem that usually follows them in an interview, Trapping Rain Water (LeetCode 42), solved three ways (prefix maxima, converging pointers, monotonic stack), plus the warm-up Two Sum II, the exchange argument that proves "move the shorter side" is safe, and why 3Sum's O(n²) is not something to apologise for.

## Warm-up: Two Sum II (sorted input)

[Two Sum II (LeetCode 167)](https://leetcode.com/problems/two-sum-ii-input-array-is-sorted/) is the purest converging-pointer problem: the array is sorted, exactly one answer exists, and the result is **1-indexed**.

```python
def two_sum_sorted(numbers: list[int], target: int) -> list[int]:
    left, right = 0, len(numbers) - 1
    while left < right:
        s = numbers[left] + numbers[right]
        if s == target:
            return [left + 1, right + 1]   # the problem is 1-indexed
        if s < target:
            left += 1                      # need a bigger value
        else:
            right -= 1                     # need a smaller value
    return []
```

O(n) time, O(1) space. Compared with the hash-map Two Sum, it trades the need for sorted input against zero extra memory. The most common bug here is returning 0-based indices.

## Why "move the shorter side" never skips the answer

In Container With Most Water, when `height[left] < height[right]`, moving `left` throws away every pair `(left, j)` with `left < j < right`. Each of those pairs has:

- a smaller width (`j - left < right - left`), and
- a height still capped by `height[left]`, because `min(height[left], height[j]) <= height[left]`.

So every discarded pair is no better than the area you just recorded. The optimum is never among them. This exchange argument is the answer to "prove it" follow-ups; saying "it's greedy" is not.

Two loose ends:

- **Equal heights:** moving either pointer is safe (the same argument applies to both sides). But the loop must move *something*. An `if <` / `elif >` chain with no `else` loops forever when the heights match.
- **Width is `right - left`,** not `right - left + 1`. The water sits between the lines, not on them.

## 3Sum's lower bound

"Can you beat O(n²) for 3Sum?" No known algorithm does by more than sub-polynomial factors, and the 3SUM conjecture in complexity theory states it cannot be done in O(n^(2-ε)). A whole class of geometry problems is called "3SUM-hard" because a faster algorithm for them would refute the conjecture. In an interview, sort + two pointers is the expected optimum.

## Trapping Rain Water

[Trapping Rain Water (LeetCode 42)](https://leetcode.com/problems/trapping-rain-water/): given non-negative bar heights of width 1, how much water is trapped after rain?

Do not confuse it with Container With Most Water. Container picks **two** lines and ignores everything between them. Trapping Rain Water fills water above **every** bar, and the bars in between matter.

The one formula everything rests on:

```
water[i] = min(tallest bar at or left of i, tallest bar at or right of i) - height[i]
```

Including bar `i` itself in both maxima keeps the value from ever going negative.

```
height: [0, 1, 0, 2, 1, 0, 1, 3, 2, 1, 2, 1]

3 |               #
2 |       # ~ ~ ~ # # ~ #
1 |   # ~ # # ~ # # # # # #
  +-------------------------
    0 1 2 3 4 5 6 7 8 9 0 1    (index mod 10; # = bar, ~ = water)

water at 2: 1   at 4: 1   at 5: 2   at 6: 1   at 9: 1   total = 6
```

### Approach 1: prefix maxima, O(n) time, O(n) space

Precompute `left_max` with a left-to-right pass and `right_max` with a right-to-left pass, then apply the formula. This is the same two-pass shape as Product of Array Except Self, with `max` in place of `*`.

```python
def trap_prefix(height: list[int]) -> int:
    n = len(height)
    if n == 0:
        return 0
    left_max = [0] * n
    right_max = [0] * n
    left_max[0] = height[0]
    for i in range(1, n):
        left_max[i] = max(left_max[i - 1], height[i])
    right_max[n - 1] = height[n - 1]
    for i in range(n - 2, -1, -1):
        right_max[i] = max(right_max[i + 1], height[i])
    return sum(min(left_max[i], right_max[i]) - height[i] for i in range(n))
```

Lead with this in an interview: it is easy to justify, and it sets up the optimization.

### Approach 2: converging pointers, O(n) time, O(1) space

You do not need both maxima exactly, only to know which one is smaller. Always process the side whose current bar is lower: its water is decided by its own running maximum alone. Move that pointer inward; otherwise do the mirror image on the right.

```python
def trap(height: list[int]) -> int:
    left, right = 0, len(height) - 1
    left_max = right_max = 0
    water = 0
    while left < right:
        if height[left] < height[right]:
            left_max = max(left_max, height[left])
            water += left_max - height[left]    # 0 when this bar is the new max
            left += 1
        else:
            right_max = max(right_max, height[right])
            water += right_max - height[right]
            right -= 1
    return water

print(trap([0, 1, 0, 2, 1, 0, 1, 3, 2, 1, 2, 1]))   # 6
print(trap([4, 2, 0, 3, 2, 5]))                     # 9
```

Why processing the lower side is safe: the left pointer only ever steps past a bar when some bar at or beyond the current `right` was taller than it. So the tallest bar to the right of position `left` is at least as tall as every bar the left pointer has passed, and at least `height[right] > height[left]`. That makes the true right bound at least `left_max`, so `min(left bound, right bound)` is exactly `left_max` and `left_max - height[left]` is the exact water at that column.

### Approach 3: monotonic stack, O(n) time, O(n) space

This one computes water in horizontal layers instead of per column. Keep a stack of indices with decreasing heights. When a taller bar arrives, the popped bar is the floor of a basin whose walls are the new top of the stack and the current bar.

```python
def trap_stack(height: list[int]) -> int:
    stack = []          # indices, heights decreasing
    water = 0
    for i, h in enumerate(height):
        while stack and height[stack[-1]] < h:
            bottom = stack.pop()
            if not stack:
                break                       # no left wall, nothing trapped
            left = stack[-1]
            width = i - left - 1
            depth = min(height[left], h) - height[bottom]
            water += width * depth
        stack.append(i)
    return water
```

Worth knowing because the "layers" view generalizes to histogram-style problems (see the monotonic stack section of the Stacks lesson), but the two-pointer version is the one to write when O(1) space is asked for.

### Edge cases and follow-ups

- Fewer than 3 bars, or strictly monotonic heights: answer is 0, and all three versions return 0 without special cases.
- Negative heights are not part of the problem; if an interviewer raises them, clarify what "water below ground" means before coding.
- **2D version** (Trapping Rain Water II, LeetCode 407): put every border cell in a min-heap, always expand from the lowest boundary cell, and for each unvisited neighbour add `max(0, boundary - neighbour)` water and push it with height `max(boundary, neighbour)`. O(mn log(mn)). It is the same "the lower wall decides" idea as the two-pointer version, generalized with a heap.

```knowledge-check
{ "questions": [
    { "id": "ip45-notes-dsa2-trap-q1", "type": "mcq", "prompt": "In the two-pointer Trapping Rain Water solution, when height[left] < height[right], why is it safe to compute the water at `left` using only left_max?",
      "options": [
        {"id":"a","text":"Because left_max is always larger than right_max"},
        {"id":"b","text":"Because a wall at least as tall as height[left] exists on the right, so the left side's maximum is the binding limit"},
        {"id":"c","text":"Because water can only be trapped on the left half"},
        {"id":"d","text":"Because the array is sorted"}],
      "correct": "b",
      "explanation": "The water level at a position is the smaller of its two bounding maxima. With a taller bar already known on the right, the left maximum is the smaller bound, so it alone decides the water." },
    { "id": "ip45-notes-dsa2-trap-q2", "type": "mcq", "prompt": "Container With Most Water: when height[left] < height[right], why can every pair (left, j) with left < j < right be discarded?",
      "options": [
        {"id":"a","text":"Those pairs have a smaller width and are still capped by height[left], so none can beat the current area"},
        {"id":"b","text":"Those pairs were already checked earlier"},
        {"id":"c","text":"The inner lines are always shorter"},
        {"id":"d","text":"Greedy algorithms never need justification"}],
      "correct": "a",
      "explanation": "This exchange argument is the proof that moving the shorter pointer never skips the optimum." },
    { "id": "ip45-notes-dsa2-trap-q3", "type": "mcq", "prompt": "What is the key difference between Trapping Rain Water and Container With Most Water?",
      "options": [
        {"id":"a","text":"Trapping Rain Water needs a sorted array"},
        {"id":"b","text":"Container picks two lines and ignores the bars between them; Trapping Rain Water sums water above every bar"},
        {"id":"c","text":"They are the same problem with different names"},
        {"id":"d","text":"Container needs a stack"}],
      "correct": "b",
      "explanation": "Container is one rectangle between two chosen lines. Trapping Rain Water fills every column up to min(left max, right max)." }
] }
```

## Recap

- Two Sum II: converging pointers, return 1-based indices.
- Container proof: discarded pairs are narrower and capped by the shorter line. Always have an `else` branch.
- 3Sum at O(n²) is the accepted optimum (3SUM conjecture).
- Trapping Rain Water: `min(left_max, right_max) - height[i]`. Prefix maxima (O(n) space) to explain, two pointers (O(1) space) to optimize, monotonic stack as the layered alternative, min-heap for the 2D version.
