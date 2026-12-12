---
kind: lesson
stable_key: interview-prep-45/note-dsa1-linked-list-patterns
course: interview-prep-45
section: dsa
section_title: Data Structures & Algorithms
section_position: 2
title: 'Notes: Linked List Patterns (Fast/Slow, Gap, Reversal, Merge)'
position: 100
estimated_minutes: 25
source:
  - knowledge/dsa/linked-lists.md
---

The Two Pointers lesson gives you a reusable `ListNode` and the dummy-head trick, and Heaps and Priority Queues covers Merge K Sorted Lists. Neither one teaches the core single-list techniques, and interviewers ask about these all the time. This note covers the four that solve most linked-list questions: fast/slow pointers (find the middle), a fixed gap between two pointers (find the nth node from the end), in-place reversal (iterative and recursive), and splicing two lists together behind a dummy head. It ends with Palindrome Linked List, which uses three of the four in one function.

```python
class ListNode:
    def __init__(self, val=0, next=None):
        self.val = val
        self.next = next
```

## Fast and slow pointers: finding the middle

Move `slow` one step and `fast` two steps per iteration. When `fast` runs off the end, `slow` has covered half the distance.

```python
def middle_node(head: ListNode | None) -> ListNode | None:
    slow = fast = head
    while fast and fast.next:
        slow = slow.next
        fast = fast.next.next
    return slow
```

- Odd length `1->2->3->4->5`: `slow` stops on `3`, the true middle.
- Even length `1->2->3->4`: `slow` stops on `3`, the **second** middle. That is what LeetCode 876 wants.
- If you need the **first** middle on even lengths (for example, to cut the list in half for merge sort), loop on `while fast.next and fast.next.next` instead.

**Complexity:** O(n) time, O(1) space. Without this trick you would need two passes: one to count the nodes and one to walk to `n // 2`.

The same two-speed idea detects a cycle (Floyd's algorithm). If the list loops, `fast` eventually laps `slow` and the two meet. If it doesn't, `fast` reaches `None`.

```knowledge-check
{ "questions": [
    { "id": "dsa-notes-ll-middle-q1", "type": "mcq",
      "prompt": "With `while fast and fast.next`, which node does `slow` return for the list 1->2->3->4?",
      "options": [
        {"id": "a", "text": "3, the second of the two middle nodes"},
        {"id": "b", "text": "2, the first of the two middle nodes"},
        {"id": "c", "text": "4, the tail"},
        {"id": "d", "text": "None"}
      ],
      "correct": "a",
      "explanation": "fast goes 1 -> 3 -> None (past 4) while slow goes 1 -> 2 -> 3. To get the first middle instead, loop on `fast.next and fast.next.next`." }
] }
```

## Fixed gap: removing the nth node from the end

To reach the nth node from the end in one pass, give `fast` an `n`-node head start. Then move both pointers together. When `fast` is on the last node, `slow` sits right **before** the node to delete, which is exactly where you need it to unlink.

Start both pointers on a dummy node placed before `head`. That way deleting the head itself (when `n == length`) is not a special case.

```python
def remove_nth_from_end(head: ListNode | None, n: int) -> ListNode | None:
    dummy = ListNode(0, head)
    fast = slow = dummy

    for _ in range(n):          # open a gap of n nodes
        fast = fast.next

    while fast.next:            # stop when fast is on the LAST node
        fast = fast.next
        slow = slow.next

    slow.next = slow.next.next  # slow is the predecessor of the target
    return dummy.next
```

**Complexity:** O(n) time, O(1) space, one pass.

Why it works: the target is at index `length - n`. `slow` stops after `length - n` steps from the dummy, which puts it at index `length - n - 1`, the target's predecessor.

**Common mistakes:**
- Looping `while fast` instead of `while fast.next`. That moves `slow` one node too far, onto the target itself, and then you can't unlink it.
- Returning `head` instead of `dummy.next`. When the head is the node you deleted, `head` still points at it.

```knowledge-check
{ "questions": [
    { "id": "dsa-notes-ll-nth-q1", "type": "mcq",
      "prompt": "Why do both pointers start at a dummy node, not at head, in Remove Nth Node From End?",
      "options": [
        {"id": "a", "text": "So that when the head itself must be removed, slow still has a predecessor node to unlink from"},
        {"id": "b", "text": "To make the algorithm O(log n)"},
        {"id": "c", "text": "Because head may be a cycle"},
        {"id": "d", "text": "It avoids having to move fast at all"}
      ],
      "correct": "a",
      "explanation": "Deleting a node means setting predecessor.next = target.next. The head has no predecessor unless you add a dummy, and with one, n == length needs no special case." }
] }
```

## In-place reversal: iterative and recursive

The iterative version uses three pointers. Save `next` **before** you overwrite it, or you lose the rest of the list.

```python
def reverse_iterative(head: ListNode | None) -> ListNode | None:
    prev, curr = None, head
    while curr:
        nxt = curr.next     # 1. save the rest of the list
        curr.next = prev    # 2. flip this pointer
        prev = curr         # 3. advance prev
        curr = nxt          # 4. advance curr
    return prev             # prev is the new head
```

The recursive version reverses everything after `head`, then attaches `head` to the end of that reversed part. The node that was `head.next` is now the tail of the reversed sublist, so `head.next.next = head` hooks `head` onto it.

```python
def reverse_recursive(head: ListNode | None) -> ListNode | None:
    if head is None or head.next is None:
        return head                       # empty or single node: already reversed
    new_head = reverse_recursive(head.next)
    head.next.next = head                 # old next node now points back at head
    head.next = None                      # head becomes the new tail
    return new_head
```

| Version | Time | Extra space |
|---|---|---|
| Iterative | O(n) | O(1) |
| Recursive | O(n) | O(n) call stack. Python's default recursion limit (about 1000) breaks on long lists. |

In an interview, write the iterative one unless you are asked for recursion. If you are asked, say out loud that the recursive version uses O(n) stack space.

**Common mistake (recursive):** leaving out `head.next = None`. The original head still points at its old neighbor, and that neighbor now points back at it, so the list ends in a two-node cycle.

## Merging two sorted lists behind a dummy head

Keep a `tail` pointer that starts at a dummy node. Splice the smaller of the two current nodes onto it. When one list runs out, attach the rest of the other list in a single step. Its nodes are already sorted and already linked together.

```python
def merge_two_lists(a: ListNode | None, b: ListNode | None) -> ListNode | None:
    dummy = ListNode()
    tail = dummy
    while a and b:
        if a.val <= b.val:          # <= keeps equal elements in their original order (stable)
            tail.next, a = a, a.next
        else:
            tail.next, b = b, b.next
        tail = tail.next
    tail.next = a or b              # attach the leftover list in one step
    return dummy.next
```

**Complexity:** O(n + m) time, O(1) extra space. This version relinks the existing nodes and creates no new ones.

This is the merge step of merge sort on a linked list. It's why merge sort is the usual choice for sorting linked lists: merging needs no extra array, and you don't need random access.

## Combining the patterns: Palindrome Linked List

[LeetCode 234](https://leetcode.com/problems/palindrome-linked-list/)

You can't walk a singly linked list backwards. So find the middle (fast/slow), reverse the second half in place (reversal), and walk the two halves toward each other.

```python
def is_palindrome(head: ListNode | None) -> bool:
    # 1. find the middle (second middle on even lengths)
    slow = fast = head
    while fast and fast.next:
        slow = slow.next
        fast = fast.next.next

    # 2. reverse the second half
    prev, curr = None, slow
    while curr:
        curr.next, prev, curr = prev, curr, curr.next

    # 3. compare the first half with the reversed second half
    left, right = head, prev
    while right:                 # the second half is never longer than the first
        if left.val != right.val:
            return False
        left, right = left.next, right.next
    return True
```

**Complexity:** O(n) time, O(1) space. The simpler alternative copies the values into a Python list and checks `vals == vals[::-1]`. That costs O(n) space, so give it as your first answer and then improve it.

Edge cases to trace by hand: `[1]` returns true, `[1, 2]` returns false, `[1, 2, 1]` returns true (the middle node gets compared with itself, which is harmless).

**Interview follow-up:** "You just modified the input. Is that OK?" Changing the caller's data is often not acceptable. Reverse the second half a second time before you return, so the list ends up the way you found it. Keep the result in a variable rather than returning early from inside the loop, so the restore step always runs.

> **Remember:** most linked-list questions are a combination of four moves: fast/slow to find the middle or a cycle, a fixed gap to find a position counted from the end, three-pointer reversal, and a dummy head when the head itself might change.

```knowledge-check
{ "questions": [
    { "id": "dsa-notes-ll-palindrome-q1", "type": "mcq",
      "prompt": "Why does the O(1)-space Palindrome Linked List solution reverse the second half?",
      "options": [
        {"id": "a", "text": "A singly linked list can't be walked backwards, so reversing half of it lets you compare from both ends moving forward"},
        {"id": "b", "text": "Reversing sorts the values"},
        {"id": "c", "text": "It turns the list into a cycle that is easier to detect"},
        {"id": "d", "text": "It reduces the time complexity from O(n^2) to O(n)"}
      ],
      "correct": "a",
      "explanation": "A palindrome check compares element i with element n-1-i. With only forward pointers, reversing the second half makes element n-1-i reachable by walking forward from the new head of that half." }
] }
```
