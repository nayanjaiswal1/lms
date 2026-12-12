---
kind: lesson
stable_key: interview-prep-45/note-dsa1-dp-grids-and-choice-state
course: interview-prep-45
section: dsa
section_title: Data Structures & Algorithms
section_position: 2
title: 'Notes: DP Practice: Jumps, Last-Choice State and Grid Paths'
position: 102
estimated_minutes: 30
source:
  - knowledge/dsa/dynamic-programming.md
---

Dynamic Programming Basics teaches recursion, then memoization, then tabulation, using Climbing Stairs and House Robber. Dynamic Programming: Two Dimensions covers string DP and state machines. Hard String Matching solves Minimum Path Sum in place. This note adds problems that make you practise the step from recursion to tabulation to O(1) space: Frog Jump (minimum cost instead of counting ways), Ninja's Training (the state must remember the *previous choice*), Minimum Path Sum in one row without touching the input, Triangle (why going bottom-up is simpler), and a short look at the O(log n) matrix-power solution to Fibonacci-style recurrences.

## Frog Jump: the min-cost version of Climbing Stairs

A frog starts on stone 0 and wants to reach stone `n-1`. Each jump moves it forward 1 or 2 stones and costs `abs(heights[i] - heights[j])`. Find the minimum total cost.

Climbing Stairs *counts* ways: `dp[i] = dp[i-1] + dp[i-2]`. Here you *minimize* cost, so the `+` becomes `min` and each term carries the cost of its jump:

```text
dp[i] = min( dp[i-1] + |h[i] - h[i-1]|,
             dp[i-2] + |h[i] - h[i-2]| )      dp[0] = 0
```

```python
def frog_jump(heights: list[int]) -> int:
    prev2 = prev1 = 0                     # dp[i-2], dp[i-1]; dp[0] = 0
    for i in range(1, len(heights)):
        one = prev1 + abs(heights[i] - heights[i - 1])
        two = prev2 + abs(heights[i] - heights[i - 2]) if i >= 2 else float("inf")
        prev2, prev1 = prev1, min(one, two)
    return prev1
```

**Complexity:** O(n) time, O(1) space.

**A common follow-up:** the frog may jump up to `k` stones. Now each state looks back `k` steps, so you keep a full `dp` array (or a window of the last `k` values), and the time becomes O(n · k):

```python
def frog_jump_k(heights: list[int], k: int) -> int:
    n = len(heights)
    dp = [0] + [float("inf")] * (n - 1)
    for i in range(1, n):
        for j in range(1, min(k, i) + 1):
            dp[i] = min(dp[i], dp[i - j] + abs(heights[i] - heights[i - j]))
    return dp[-1]
```

## Ninja's Training: when the state must remember the last choice

There are `n` days and a `points[day][activity]` table with 3 activities. Pick one activity per day, and **never do the same activity on two consecutive days**. Maximize the total points.

Greedy fails here. Taking today's best activity can rule out a much bigger score tomorrow. The day index alone isn't enough state either, because whether an activity is allowed depends on what you did yesterday. So the state is `(day, last)`, where `last` is the activity you can't repeat. Use `last = 3` to mean "no restriction", for the first call.

```text
f(day, last) = max over task != last of  points[day][task] + f(day - 1, task)
f(0, last)   = max over task != last of  points[0][task]
answer       = f(n - 1, 3)
```

Plain recursion branches up to 3 ways per day, so it is exponential. But there are only `n × 4` distinct states, so memoization brings it down to O(n · 4 · 3) = O(n).

Tabulated and space-optimized, keeping only the previous day's row of 4 values:

```python
def ninja_training(points: list[list[int]]) -> int:
    # prev[last] = best total for days 0..day when activity `last` is forbidden on `day`
    prev = [max(points[0][t] for t in range(3) if t != last) for last in range(4)]
    for day in range(1, len(points)):
        curr = [0] * 4
        for last in range(4):
            curr[last] = max(points[day][t] + prev[t] for t in range(3) if t != last)
        prev = curr
    return prev[3]
```

**Complexity:** O(n) time (with a constant factor of 4 × 3), O(1) space.

**Pattern to remember:** whenever a constraint links consecutive choices (no two adjacent days with the same activity, no two adjacent houses with the same paint color), add "what I chose last" to the DP state. Paint House ([LeetCode 256](https://leetcode.com/problems/paint-house/)) has exactly the same shape, with costs to minimize instead of points to maximize.

```knowledge-check
{ "questions": [
    { "id": "dsa-notes-dp-ninja-q1", "type": "mcq",
      "prompt": "Why is dp[day] alone not a sufficient state for Ninja's Training?",
      "options": [
        {"id": "a", "text": "Which activities are allowed today depends on yesterday's activity, so the state must include the last choice"},
        {"id": "b", "text": "Because the points can be negative"},
        {"id": "c", "text": "Because the problem needs 3D DP over days, activities and points"},
        {"id": "d", "text": "It is sufficient; the last activity can be recovered from dp[day]"}
      ],
      "correct": "a",
      "explanation": "A state must contain everything the remaining decisions depend on. Today's options depend on yesterday's activity, so the state is (day, last)." }
] }
```

## Minimum Path Sum without changing the grid

The DP Problems Beyond the Basics note solves Unique Paths with a one-row table. Hard String Matching solves Minimum Path Sum by writing into the input grid. If you aren't allowed to change the input, combine the two: keep one row, and replace `+` with `min` plus the cell's cost.

```python
def min_path_sum(grid: list[list[int]]) -> int:
    n = len(grid[0])
    dp = [float("inf")] * n
    dp[0] = 0
    for row in grid:
        dp[0] += row[0]
        for j in range(1, n):
            dp[j] = row[j] + min(dp[j], dp[j - 1])   # min(above, left)
    return dp[-1]
```

**Complexity:** O(m·n) time, O(n) extra space, and the input is left unchanged. Seeding `dp` with infinity, apart from `dp[0] = 0`, makes the first row work without a special case: each cell's only real option is the cell to its left.

## Triangle: why bottom-up is simpler here

[LeetCode 120](https://leetcode.com/problems/triangle/)

From the top of a triangle, each step moves to index `j` or `j+1` on the next row. Find the minimum path sum to the bottom.

Going top-down, you have to handle the edge cells, which have only one parent, and at the end take the minimum across the whole last row. Going **bottom-up**, every cell has exactly two children, and the answer ends up in a single cell at the top:

```python
def minimum_total(triangle: list[list[int]]) -> int:
    dp = triangle[-1][:]                       # copy the last row
    for row in range(len(triangle) - 2, -1, -1):
        for col in range(row + 1):
            dp[col] = triangle[row][col] + min(dp[col], dp[col + 1])
    return dp[0]
```

**Complexity:** O(n²) time over all n(n+1)/2 cells, O(n) space. You can get O(1) extra space by writing the values back into `triangle`, but that changes the input, so say so if you do it.

**General lesson:** when one end of the problem has a single fixed cell (the top of the triangle) and the other end has many possible cells (the whole bottom row), start the DP from the many end. Then the answer lands in the single cell, with no final `min` scan and no edge cases.

## Fibonacci-style recurrences in O(log n): matrix power

Climbing Stairs is Fibonacci, and its O(1)-space loop is O(n) time. Any linear recurrence like `f(n) = f(n-1) + f(n-2)` can be written as a matrix product:

```text
| f(n+1) |   | 1 1 |^n   | f(1) |
| f(n)   | = | 1 0 |   · | f(0) |
```

Raise the matrix to the nth power by repeated squaring, the same trick as `Pow(x, n)` in Math and Geometry, and you get O(log n) time:

```python
def mat_mult(a, b):
    return [[a[0][0]*b[0][0] + a[0][1]*b[1][0], a[0][0]*b[0][1] + a[0][1]*b[1][1]],
            [a[1][0]*b[0][0] + a[1][1]*b[1][0], a[1][0]*b[0][1] + a[1][1]*b[1][1]]]

def fib(n: int) -> int:
    result, base = [[1, 0], [0, 1]], [[1, 1], [1, 0]]   # identity, Fibonacci matrix
    while n:
        if n & 1:
            result = mat_mult(result, base)
        base = mat_mult(base, base)
        n >>= 1
    return result[0][1]          # [[F(n+1), F(n)], [F(n), F(n-1)]]
```

Climbing Stairs with `n` steps equals `F(n+1)`, so `climb_stairs(n) = fib(n + 1)`. Mention this only when the interviewer pushes on "can you beat O(n)?", or when `n` is huge and the answer is taken modulo a prime. For ordinary interview constraints, the O(n) loop is what they expect.

> **Remember:** minimize instead of count by replacing `+` with `min` and adding the step cost. If a choice depends on the previous one, put "last choice" in the state. Grid DP fits in one row. With one fixed end and many free ends, start the DP from the many end.
