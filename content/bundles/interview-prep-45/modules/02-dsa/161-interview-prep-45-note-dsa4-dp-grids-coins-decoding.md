---
kind: lesson
stable_key: interview-prep-45/note-dsa4-dp-grids-coins-decoding
course: interview-prep-45
section: dsa
section_title: Data Structures & Algorithms
section_position: 2
title: 'Notes: DP Problems Beyond the Basics (Obstacle Grids, Coin Change, Decode Ways, Knapsack Loop Order)'
position: 161
estimated_minutes: 30
source:
  - learning/interview-prep-60days/day16-dp-1d.md
  - learning/interview-prep-60days/day17-dp-2d.md
  - learning/interview-prep-60days/day20-dsa-mock-day.md
---

Dynamic Programming Basics covers memoization against tabulation and the Climbing Stairs and House Robber family. Dynamic Programming: Two Dimensions covers LCS, Edit Distance, LIS, and Word Break. The DP Practice note already covers Unique Paths (one-row table and closed form) and the matrix-power trick. This note fills the remaining gaps: how to tell that a problem is DP in the first place, Unique Paths with obstacles, Coin Change, which earlier lessons mention but never solve, Decode Ways, the substring/subsequence recurrence switch, and the loop-order rules that decide whether a coin or item can be reused.

## Is it DP? Two properties and a counterexample

A problem fits DP when it has both:

1. **Overlapping subproblems**: the brute-force recursion calls the same arguments again and again.
2. **Optimal substructure**: the best answer for the whole problem is built from the best answers to its subproblems.

The second property is easy to assume and sometimes false. The **shortest** path from A to C through B is the shortest A→B path plus the shortest B→C path. The **longest simple path** has no such property: the longest A→B path and the longest B→C path may share nodes, and joining them would repeat a node. That is why longest simple path in a general graph is NP-hard, while longest path in a DAG is easy DP.

Signals in the wording: "number of ways", "minimum/maximum cost", "is it possible", "longest/shortest", together with a choice at each step (take or skip, which coin, which direction).

Count the indices that change between subproblems to choose the table shape. One index (a prefix, an amount) gives 1D DP. Two (row and column, two string prefixes, item and remaining capacity) gives 2D. A 2D state can often still be **stored** in one row (see the knapsack section below).

## Unique Paths with obstacles (LeetCode 63)

The one-row Unique Paths DP from the DP Practice note, with cells marked `1` blocked. Two changes: a blocked cell has `0` ways, and the first row and column are no longer all `1`, because an obstacle blocks every cell after it in that row or column. Handling the first row and column inside the same loop avoids that trap:

```python
def unique_paths_with_obstacles(grid: list[list[int]]) -> int:
    n = len(grid[0])
    row = [0] * n
    row[0] = 1 if grid[0][0] == 0 else 0
    for r in grid:
        for j in range(n):
            if r[j] == 1:
                row[j] = 0                # nobody can stand here
            elif j > 0:
                row[j] += row[j - 1]
    return row[-1]


print(unique_paths_with_obstacles([[0, 0, 0], [0, 1, 0], [0, 0, 0]]))  # 2
print(unique_paths_with_obstacles([[0, 1], [0, 0]]))                   # 1
```

## Coin Change: fewest coins (LeetCode 322)

Given coin values (unlimited of each) and an `amount`, return the fewest coins that add up to it, or `-1` if it cannot be done. The greedy lesson shows why "take the largest coin" fails (coins `[1, 3, 4]`, amount `6`), so this needs DP.

State: `dp[a]` = fewest coins that make amount `a`. Base case: `dp[0] = 0`. Transition: `dp[a] = min(dp[a - coin] + 1)` over every coin `<= a`.

```python
def coin_change(coins: list[int], amount: int) -> int:
    INF = amount + 1                      # more coins than could ever be needed
    dp = [0] + [INF] * amount
    for a in range(1, amount + 1):
        for coin in coins:
            if coin <= a:
                dp[a] = min(dp[a], dp[a - coin] + 1)
    return dp[amount] if dp[amount] <= amount else -1


print(coin_change([1, 2, 5], 11))   # 3  (5 + 5 + 1)
print(coin_change([2], 3))          # -1
print(coin_change([1], 0))          # 0
```

Time O(amount × number of coins), space O(amount). Using `amount + 1` as infinity is safe because even all `1`-coins would use only `amount` coins, and it avoids mixing floats into an integer table.

The brute-force recursion branches once per coin at every level, so it is exponential, roughly O(k^(amount/smallest coin)) for k coins. Memoizing on the remaining amount turns it into the same O(amount × k).

## Counting ways: loop order decides combinations or permutations

Coin Change II (LeetCode 518) asks for the **number of combinations** that make the amount. The trap is the loop order:

```python
def count_combinations(amount: int, coins: list[int]) -> int:
    dp = [1] + [0] * amount               # one way to make 0: use nothing
    for coin in coins:                    # coins OUTER
        for a in range(coin, amount + 1):
            dp[a] += dp[a - coin]
    return dp[amount]


print(count_combinations(5, [1, 2, 5]))   # 4: 5, 2+2+1, 2+1+1+1, 1+1+1+1+1
```

With coins in the outer loop, each coin's contribution is added once, in a fixed coin order, so `1+2` and `2+1` count as one combination. Swap the loops (amount outer, coins inner) and you count **ordered sequences** instead, which is Combination Sum IV (LeetCode 377). For `amount = 3, coins = [1, 2]`, coins-outer gives 2 (`1+1+1`, `1+2`) and amount-outer gives 3 (`1+1+1`, `1+2`, `2+1`). Say out loud which one the problem wants before you write the loops.

## 0/1 knapsack: iterate the capacity backwards

In the unbounded problems above, each coin can be reused, and iterating the amount **forward** allows that: `dp[a - coin]` may already include this coin. When each item can be used **once** (0/1 knapsack), iterate the capacity **backward**, so `dp[s - x]` still holds the value from before this item was considered.

Partition Equal Subset Sum (LeetCode 416) is the classic example: can the array be split into two halves with equal sums? That is the same as "is there a subset that adds up to `total / 2`?"

```python
def can_partition(nums: list[int]) -> bool:
    total = sum(nums)
    if total % 2:
        return False
    target = total // 2
    dp = [True] + [False] * target        # dp[s]: some subset sums to s
    for x in nums:
        for s in range(target, x - 1, -1):    # backward: use x at most once
            dp[s] = dp[s] or dp[s - x]
    return dp[target]


print(can_partition([1, 5, 11, 5]))   # True  (11 = 1 + 5 + 5)
print(can_partition([1, 2, 3, 5]))    # False
```

Run the inner loop forward and a subset-sum check on `[3]` with target `6` would wrongly return `True` by using `3` twice. Unique Paths goes the other way and **must** run left to right, because it needs the updated left neighbor. The rule: decide whether a cell should see this round's values or last round's, and choose the direction from that.

## Decode Ways (LeetCode 91)

Digits map to letters `1 → A ... 26 → Z`. Count how many ways a digit string can be decoded. `"226"` gives 3: `2 2 6`, `22 6`, `2 26`.

`dp[i]` = number of ways to decode the first `i` characters. The last step either used one digit (valid if it is not `'0'`) or two digits (valid if they form `10` to `26`):

```python
def num_decodings(s: str) -> int:
    if not s or s[0] == "0":
        return 0
    prev2, prev1 = 1, 1                   # dp[i-2], dp[i-1]; dp[0] = 1 (empty prefix)
    for i in range(1, len(s)):
        cur = 0
        if s[i] != "0":
            cur += prev1                  # decode s[i] on its own
        if 10 <= int(s[i - 1:i + 1]) <= 26:
            cur += prev2                  # decode s[i-1:i+1] as one letter
        prev2, prev1 = prev1, cur
    return prev1


print(num_decodings("226"))   # 3
print(num_decodings("06"))    # 0  (leading zero is not a letter)
print(num_decodings("10"))    # 1  ("10" only; "0" alone is invalid)
print(num_decodings("100"))   # 0  ("00" is not valid)
```

The zeros are the whole difficulty. `'0'` cannot stand alone, and `"05"` is not `5`. Checking `10 <= value` rather than `value <= 26` alone is what rejects `"05"`. Test `"0"`, `"10"`, `"100"`, and `"27"` before you call it done.

## Subsequence or substring: one line changes

Longest Common Subsequence and Longest Common **Substring** share a table but differ on a mismatch:

| | On match | On mismatch | Answer |
|---|---|---|---|
| Subsequence (gaps allowed) | `dp[i-1][j-1] + 1` | `max(dp[i-1][j], dp[i][j-1])` | `dp[m][n]` |
| Substring (contiguous) | `dp[i-1][j-1] + 1` | `0`, the run is broken | the maximum over all cells |

```python
def longest_common_substring(a: str, b: str) -> int:
    best = 0
    prev = [0] * (len(b) + 1)
    for i in range(1, len(a) + 1):
        cur = [0] * (len(b) + 1)
        for j in range(1, len(b) + 1):
            if a[i - 1] == b[j - 1]:
                cur[j] = prev[j - 1] + 1      # extend the run ending at i-1, j-1
                best = max(best, cur[j])
        prev = cur
    return best


print(longest_common_substring("abcde", "abfde"))   # 2 ("ab" or "de")
```

For substring, `dp[i][j]` means "the common run that **ends exactly** at `i-1` and `j-1`", which is why the answer is the maximum over the table rather than the last cell.

## Quick check

<details>
<summary>Why does Coin Change II put the coin loop outside the amount loop?</summary>

With coins outer, every combination is built in one fixed coin order, so each multiset of coins is counted once. With amount outer, every ordering is counted separately, which answers Combination Sum IV instead.
</details>

<details>
<summary>In 0/1 knapsack stored in one row, why must the capacity loop run backward?</summary>

Going backward means `dp[s - x]` has not been updated for the current item yet, so it reflects only earlier items. Going forward would let the same item be added again in the same pass, which turns it into the unbounded problem.
</details>

<details>
<summary>Why does Decode Ways return 0 for "100"?</summary>

The final `"0"` cannot stand alone, and the pair `"00"` is not in `10..26`, so no decoding of the last character exists. Any `'0'` that is not preceded by `1` or `2` makes the whole string undecodable.
</details>
