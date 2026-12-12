---
kind: lesson
stable_key: interview-prep-45/note-dsa3-queues-and-stack-designs
course: interview-prep-45
section: dsa
section_title: Data Structures & Algorithms
section_position: 2
title: 'Notes: Queues, Deques and Stack-Based Designs'
position: 141
estimated_minutes: 25
source:
  - learning/interview-prep-60days/day09-stacks-queues.md
  - learning/interview-prep-60days/day14-rest-day-review.md
---

"Stacks" already covers LIFO, the monotonic stack (including the basic next-greater-element scan and why it is O(n)), Valid Parentheses, Daily Temperatures, Largest Rectangle and Min Stack. "Graphs: BFS and DFS" uses a `deque` as its BFS queue without explaining it. This lesson adds the queue side of the picture: why a Python `list` is the wrong queue, what a `deque` actually is, how to build a queue out of two stacks (a classic design question with an amortized-cost argument), and the monotonic **deque** behind Sliding Window Maximum. It finishes with three stack problems the course does not solve: Next Greater Element I (the hash-map lookup variant), the circular variant, and Evaluate Reverse Polish Notation.

## Queues: FIFO, and why `list.pop(0)` is a trap

A queue hands items out in the order they arrived: enqueue at the back, dequeue from the front. In Python use `collections.deque`:

```python
from collections import deque

q = deque()
q.append(10)        # enqueue -> deque([10])
q.append(20)        # enqueue -> deque([10, 20])
front = q[0]        # peek    -> 10
q.popleft()         # dequeue -> returns 10, deque([20])
```

A `list` works but `list.pop(0)` is **O(n)**, because every remaining element shifts one slot left. Inside a BFS that dequeues V nodes, that turns O(V + E) into O(V² + E). `deque.popleft()` is O(1).

**Why a deque is fast at both ends.** CPython's `deque` is a doubly linked list of fixed-size blocks, each holding 64 items. Adding or removing at either end touches only the end block, so it is O(1). The trade-off is that indexing into the middle (`q[i]`) is O(n), so a deque is not a drop-in replacement for a list you index into.

| Use a stack when you need... | Use a queue when you need... |
|---|---|
| The most recent unmatched item (brackets, tags, undo) | Arrival order (task scheduling, buffers) |
| The nearest greater or smaller element | Level-by-level processing (BFS, level order) |
| Depth-first exploration | Shortest path in an unweighted graph |

## Implement a queue using two stacks (LeetCode 232)

Push everything onto an `inbox` stack. To dequeue, pop from an `outbox` stack. Only when the outbox is empty do you pour the whole inbox into it, which reverses the order so the oldest item ends up on top.

```python
class MyQueue:
    def __init__(self):
        self.inbox = []
        self.outbox = []

    def push(self, x: int) -> None:
        self.inbox.append(x)

    def _shift(self) -> None:
        if not self.outbox:                 # refill ONLY when empty
            while self.inbox:
                self.outbox.append(self.inbox.pop())

    def pop(self) -> int:
        self._shift()
        return self.outbox.pop()

    def peek(self) -> int:
        self._shift()
        return self.outbox[-1]

    def empty(self) -> bool:
        return not self.inbox and not self.outbox
```

**Cost.** A single `pop` can be O(n) when it triggers a pour. But each element is pushed onto the inbox once, moved to the outbox once, and popped once, so n operations cost O(n) in total: **amortized O(1)** per operation.

The usual bug is pouring when the outbox is *not* empty. That buries older items under newer ones and breaks FIFO order.

The reverse question, a stack built from queues (LeetCode 225), uses one queue: after each push, rotate the queue `len - 1` times so the newest item sits at the front. That makes push O(n) and pop O(1).

## Sliding Window Maximum: the monotonic deque (LeetCode 239)

Return the maximum of every window of size `k`. A heap gives O(n log n). A deque of **indices** whose values decrease from front to back gives O(n):

```python
from collections import deque

def max_sliding_window(nums, k):
    dq = deque()      # indices, values strictly decreasing front -> back
    result = []
    for i, x in enumerate(nums):
        if dq and dq[0] <= i - k:          # front index has left the window
            dq.popleft()
        while dq and nums[dq[-1]] <= x:    # smaller values can never be a max again
            dq.pop()
        dq.append(i)
        if i >= k - 1:
            result.append(nums[dq[0]])     # front is the window's maximum
    return result
```

Two rules keep it correct. Evict from the **front** when an index falls out of the window, and from the **back** when a newer value is at least as big, because an older, smaller value can never be the maximum while that newer value is in the window. Each index is added once and removed at most once, so the total work is O(n).

## Next Greater Element I (LeetCode 496)

`nums1` is a subset of `nums2`. For each value in `nums1`, find the next greater value to its right **in `nums2`**. Run the monotonic stack once over `nums2`, store the answers in a hash map, then look them up:

```python
def next_greater_element(nums1, nums2):
    next_greater = {}
    stack = []                                # values, decreasing bottom -> top
    for x in nums2:
        while stack and x > stack[-1]:
            next_greater[stack.pop()] = x
        stack.append(x)
    return [next_greater.get(x, -1) for x in nums1]
```

O(len(nums1) + len(nums2)). Storing values instead of indices only works here because the values are guaranteed distinct. When you need distances, as in Daily Temperatures, store indices.

## Circular next greater element (LeetCode 503)

When the array wraps around, scan it twice with `i % n` so that elements near the end can find a greater element near the start:

```python
def next_greater_circular(nums):
    n = len(nums)
    result = [-1] * n
    stack = []                                # indices
    for i in range(2 * n):
        x = nums[i % n]
        while stack and x > nums[stack[-1]]:
            result[stack.pop()] = x
        if i < n:                             # push each index only on the first pass
            stack.append(i)
    return result
```

Still O(n), because each index is pushed once and popped at most once.

## Evaluate Reverse Polish Notation (LeetCode 150)

In postfix notation (`["2", "1", "+", "3", "*"]` means `(2 + 1) * 3`) each operator applies to the two most recent operands, which is exactly what a stack gives you.

```python
def eval_rpn(tokens):
    stack = []
    for t in tokens:
        if t in {"+", "-", "*", "/"}:
            b = stack.pop()          # right operand comes off FIRST
            a = stack.pop()
            if t == "+":
                stack.append(a + b)
            elif t == "-":
                stack.append(a - b)
            elif t == "*":
                stack.append(a * b)
            else:
                stack.append(int(a / b))   # truncate toward zero
        else:
            stack.append(int(t))
    return stack[0]
```

Two gotchas:

- **Operand order.** The first value popped is the *right* operand. Getting this backwards breaks `-` and `/`.
- **Division.** The problem wants truncation toward zero. Python's `//` floors, so `-7 // 2` is `-4`, but the answer should be `-3`. `int(a / b)` truncates correctly. (For very large integers, float division can lose precision. Interview inputs fit in 32 bits, so this is fine.)

## Interview questions

**Why can't you validate brackets by counting opens and closes?** Counts can match while the nesting is wrong: `([)]` has one of each bracket type but closes `[` with `)`. A stack checks each closer against the most recent unmatched opener, which is the actual rule.

**Which direction of monotonic stack do you need?** Keep values *decreasing* from bottom to top to find the next **greater** element, since you pop when a bigger value arrives. Keep them *increasing* to find the next **smaller** element. The stack's order is the opposite of the relationship you are looking for.
