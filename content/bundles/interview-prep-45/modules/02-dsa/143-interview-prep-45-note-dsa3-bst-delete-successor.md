---
kind: lesson
stable_key: interview-prep-45/note-dsa3-bst-delete-successor
course: interview-prep-45
section: dsa
section_title: Data Structures & Algorithms
section_position: 2
title: 'Notes: BST Deletion, Successor/Predecessor and Choosing a Structure'
position: 143
estimated_minutes: 20
source:
  - learning/interview-prep-60days/day12-binary-search-trees.md
  - learning/interview-prep-60days/day13-graphs-bfs-dfs.md
  - learning/interview-prep-60days/day14-rest-day-review.md
---

"Binary Search Trees and Rebuilding a Tree" covers the BST rule, sorted inorder walks, insert and search, Validate BST, LCA of a BST, and Kth Smallest. It stops short of the operation interviewers use to find out whether you really understand the structure: **deletion**. This lesson adds Delete Node in a BST with all three cases, how to find an inorder successor or predecessor, how to handle duplicate keys, and a short guide to choosing between a BST, a heap, a hash map and a graph when you read a problem. It closes with the weighted-shortest-path follow-up that comes after every BFS question.

## Delete a node from a BST (LeetCode 450)

First find the node, using the same left/right walk as search. Then handle one of three cases:

1. **Leaf.** Remove it: return `None` to the parent.
2. **One child.** Splice it out: return that child to the parent.
3. **Two children.** Find the **inorder successor**, the smallest value in the right subtree (step right once, then go left as far as possible). Copy its value into the node, then delete the successor from the right subtree. The successor has no left child, so deleting it is always case 1 or case 2.

```python
def delete_node(root, key):
    if root is None:
        return None                       # key not in the tree
    if key < root.val:
        root.left = delete_node(root.left, key)
    elif key > root.val:
        root.right = delete_node(root.right, key)
    else:
        if root.left is None:             # cases 1 and 2 collapse into these two lines
            return root.right
        if root.right is None:
            return root.left
        succ = root.right                 # case 3: leftmost node of the right subtree
        while succ.left:
            succ = succ.left
        root.val = succ.val
        root.right = delete_node(root.right, succ.val)
    return root
```

```
delete 3:        8                     8
                / \                   / \
               3   10       ->       4   10
              / \    \              / \    \
             1   6    14           1   6    14
                / \                     \
               4   7                     7
```

Node 3 has two children. Its successor is 4 (right to 6, then left to 4). Copy 4 into the node, then delete the original 4, which is a leaf.

O(h) time and O(h) recursion space. Using the **inorder predecessor** instead (the largest value in the left subtree) is equally valid. Some implementations alternate between the two so the tree doesn't drift lopsided over many deletes.

Every recursive call **returns the new subtree root**, and the parent reassigns `root.left` or `root.right` to it. That one convention is what makes the leaf and one-child cases a single line each. Forgetting to reassign is the usual bug: the deletion happens in a local variable and the tree never changes.

## Inorder successor and predecessor

The successor is the next value in sorted order.

- **The node has a right subtree:** the successor is the leftmost node of that subtree.
- **No right subtree:** the successor is the nearest ancestor for which this node sits in the *left* subtree. Without parent pointers, find it with one walk down from the root, remembering the last node where you turned left:

```python
def inorder_successor(root, p):
    succ = None
    node = root
    while node:
        if p.val < node.val:
            succ = node          # candidate: node is bigger than p
            node = node.left     # look for a smaller candidate
        else:
            node = node.right
    return succ
```

This one loop handles both cases in O(h). The predecessor mirrors it: remember the last node where you turned **right**, moving right whenever `p.val > node.val`.

## Duplicate keys

The textbook BST has no duplicates: left is strictly smaller, right is strictly larger. That is why the range check in Validate BST rejects equality (`node.val <= low or node.val >= high`). If duplicates must be stored, choose one convention and apply it everywhere, for example "equal keys go right". Another option is to keep a `count` field on each node. In an interview, ask before you code.

## Choosing a structure from the problem statement

| Structure | Strength | Weakness | Reach for it when |
|---|---|---|---|
| Hash map | O(1) average lookup by key | No order | Membership, counting, "have I seen this" |
| BST (balanced) | O(log n) search, insert and delete, plus sorted order | More code; a plain BST degrades to O(n) when skewed | "kth smallest", "closest value", "range of values", ordered iteration |
| Heap | O(1) peek and O(log n) push/pop of the min or max | No search, no sorted traversal | Only the min or max is ever needed: top-k, scheduling, merge-k, Dijkstra |
| Tree (general) | Single root, n - 1 edges, exactly one path between any two nodes | | Hierarchies: org charts, file systems, the DOM |
| Graph | Arbitrary relationships, cycles allowed, possibly disconnected | Needs a visited set | Networks, dependencies, grids, "reachable", "connected" |

The skew warning answers the standard follow-up "your BST solution is O(n) worst case, how do you fix it?": name a self-balancing tree (AVL or red-black). In Python, which has no built-in balanced BST, the third-party `sortedcontainers.SortedList` gives you roughly O(log n) sorted inserts, deletes and lookups without writing one.

## Follow-up: shortest path when edges have weights

BFS finds shortest paths only when every edge costs the same. The first time BFS reaches a node is via the fewest edges, which is not always the cheapest route. When an interviewer adds weights:

| Edge weights | Algorithm | Time |
|---|---|---|
| All equal | BFS | O(V + E) |
| Only 0 or 1 | 0-1 BFS: a deque, with 0-cost edges pushed to the front | O(V + E) |
| Non-negative | Dijkstra (min-heap keyed on distance so far) | O((V + E) log V) |
| Negative allowed, no negative cycle | Bellman-Ford (relax every edge V - 1 times, then one more pass detects a negative cycle) | O(V * E) |

Dijkstra breaks with negative edges. It finalizes a node the moment it pops it from the heap, assuming no later path can be cheaper, and a negative edge can prove that assumption wrong.
