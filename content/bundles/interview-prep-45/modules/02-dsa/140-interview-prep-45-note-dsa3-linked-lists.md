---
kind: lesson
stable_key: interview-prep-45/note-dsa3-linked-lists
course: interview-prep-45
section: dsa
section_title: Data Structures & Algorithms
section_position: 2
title: 'Notes: Linked Lists, Reversal, Fast/Slow Pointers and Merging'
position: 140
estimated_minutes: 30
source:
  - learning/interview-prep-60days/day08-linked-lists.md
  - learning/interview-prep-60days/day14-rest-day-review.md
---

Notes: Linked List Patterns covers the core single-list moves: finding the middle, removing the nth node from the end, iterative and recursive reversal, merging two sorted lists behind a dummy head, and Palindrome Linked List. This lesson adds what that note leaves out: when a linked list beats an array, Floyd's cycle detection with the proof for finding where the cycle starts, Intersection of Two Lists, and reversing only a sub-list (Reverse Linked List II). It ends with the common mistakes and a clue-to-move table for the whole topic.

## Arrays vs linked lists

| Operation | Array (Python `list`) | Singly linked list |
|---|---|---|
| Access by index | O(1) | O(n), you must walk from the head |
| Insert / delete at the front | O(n), everything shifts | O(1), repoint `head` |
| Insert / delete after a node you already hold | O(n) | O(1), rewire one or two pointers |
| Memory layout | One contiguous block | Nodes scattered anywhere in memory |
| Extra memory | None per element | One pointer per node (two if doubly linked) |
| Cache behaviour | Excellent, neighbours sit next to each other | Poor, every hop may be a cache miss |

Growing an array can mean allocating a bigger block and copying everything over. A linked list allocates one small node per insert and never copies. The cost is that you lose random access.

A **doubly linked list** adds a `prev` pointer so you can walk both ways and delete a node in O(1) given only that node. That is why LRU caches pair a hash map with a doubly linked list. Most interview problems use singly linked lists.

The one loop under every linked list algorithm:

```python
curr = head
while curr:
    # do something with curr
    curr = curr.next
```

## Floyd's cycle detection

Two pointers start at the head. `slow` moves one step, `fast` moves two. The guard is always `while fast and fast.next`, because `fast.next.next` crashes when `fast.next` is `None`. Leaving out half of that check is the most common runtime error in these problems.

### Detect a cycle (LeetCode 141)

```python
def has_cycle(head):
    slow = fast = head
    while fast and fast.next:
        slow = slow.next
        fast = fast.next.next
        if slow is fast:
            return True
    return False
```

**Why they must meet:** once both pointers are inside the cycle, every step closes the gap between them by exactly one node (fast gains two, slow gains one). The gap can't jump over zero, so they meet within one lap. O(n) time, O(1) space, against O(n) space for the "store every node in a set" approach.

### Find where the cycle starts (LeetCode 142)

This is the usual follow-up. After the pointers meet, reset one to `head` and move both one step at a time. Where they meet again is the first node of the cycle.

```python
def detect_cycle_start(head):
    slow = fast = head
    while fast and fast.next:
        slow = slow.next
        fast = fast.next.next
        if slow is fast:
            slow = head
            while slow is not fast:
                slow = slow.next
                fast = fast.next
            return slow
    return None
```

**Why it works.** Let `a` be the distance from the head to the cycle start, `b` the distance from the cycle start to the meeting point, and `c` the cycle length. At the meeting point slow has walked `a + b` and fast has walked `2(a + b)`. Fast's extra distance is a whole number of laps, so `a + b = k*c`, which gives `a = k*c - b`. Walking `a` steps from the meeting point is the same as walking `k*c - b` steps, which lands exactly on the cycle start. A pointer walking `a` steps from the head lands there too.

## Two more list problems

### Intersection of two linked lists (LeetCode 160)

Two lists may merge into one shared tail. Walk pointer `a` along list A then list B, and pointer `b` along list B then list A. Both cover `len(A) + len(B)` steps, so they line up and meet at the first shared node, or both reach `None` together if there is none.

```python
def get_intersection_node(head_a, head_b):
    a, b = head_a, head_b
    while a is not b:
        a = a.next if a else head_b
        b = b.next if b else head_a
    return a
```

The comparison is by node identity (`is`), not by value. Two separate nodes can both hold the value 8 without being shared.

### Reverse a sub-list (LeetCode 92)

Reverse only positions `left..right` (1-indexed) in one pass. Walk a pointer to the node just before `left`, then keep moving the next node to the front of the sub-list:

```python
def reverse_between(head, left, right):
    dummy = ListNode(0, head)
    before = dummy
    for _ in range(left - 1):
        before = before.next
    curr = before.next                  # becomes the tail of the reversed part
    for _ in range(right - left):
        moved = curr.next
        curr.next = moved.next          # unlink moved
        moved.next = before.next        # insert moved at the front of the sub-list
        before.next = moved
    return dummy.next
```

```
1 -> 2 -> 3 -> 4 -> 5, left=2, right=4
move 3 to the front:  1 -> 3 -> 2 -> 4 -> 5
move 4 to the front:  1 -> 4 -> 3 -> 2 -> 5
```

O(n) time, O(1) space. The dummy covers `left = 1`.

## Mistakes that cost the problem

- Guarding the fast pointer with only `while fast`.
- Comparing nodes by value when the question is about identity (cycles, intersections).
- Never testing the empty list, a single node, two nodes, and a list where every value is the same.

## Which clue points to which move

| Clue in the problem | Move |
|---|---|
| "reverse", "in place", "reorder" | `prev`/`curr`/`next` reversal |
| "cycle", "loop", "middle", "k-th from the end" | fast and slow pointers, or two pointers with a gap |
| "merge", "partition", "remove", or the head might change | dummy head |
| "palindrome", "reorder list", "sort list" | find the middle, then reverse and/or merge |
