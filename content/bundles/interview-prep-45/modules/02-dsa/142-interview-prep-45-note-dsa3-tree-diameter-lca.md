---
kind: lesson
stable_key: interview-prep-45/note-dsa3-tree-diameter-lca
course: interview-prep-45
section: dsa
section_title: Data Structures & Algorithms
section_position: 2
title: 'Notes: Tree Diameter, Lowest Common Ancestor and Recursion Direction'
position: 142
estimated_minutes: 30
source:
  - learning/interview-prep-60days/day10-trees-bfs-dfs.md
  - learning/interview-prep-60days/day11-trees-lca-diameter.md
  - learning/interview-prep-60days/day14-rest-day-review.md
---

"Trees: Traversals and Core Patterns" teaches the four traversals, height and balance, Invert Tree, Max Depth, Same Tree and Level Order. "Binary Search Trees and Rebuilding a Tree" solves LCA for a **BST** only, where the ordering does the work. This lesson adds the general-tree problems that build on those: Diameter of Binary Tree, Lowest Common Ancestor of a plain binary tree (three ways, plus the "what if a node is missing" follow-up), and a clear split between bottom-up and top-down recursion, practised on Count Good Nodes and Zigzag Level Order. Right Side View is in "Notes: BFS Extras".

## Depth, height, and counting conventions

- **Depth** of a node: edges from the root down to it. The root has depth 0.
- **Height** of a node: edges on the longest path from it down to a leaf. A leaf has height 0.

LeetCode 104 ("max depth") counts **nodes**, so a single node returns 1 and an empty tree returns 0. LeetCode 543 (diameter) counts **edges**. Off-by-one bugs in tree problems almost always come from mixing these up, so state your convention out loud before you code.

## Bottom-up vs top-down recursion

Almost every tree recursion goes in one of two directions:

| Direction | Information flows | Implemented with | Typical problems |
|---|---|---|---|
| Bottom-up (postorder) | From children up to the parent | Return values | Height, diameter, balance, LCA, subtree sums |
| Top-down (preorder) | From the parent down to the children | Function parameters | Path sum, "max so far on this path", validating a BST with bounds |

For bottom-up, ask: *what does each subtree need to report so that I can answer at this node?* For top-down, ask: *what does a node need to know about its ancestors?*

## Diameter of a binary tree (LeetCode 543)

The diameter is the number of edges on the longest path between **any** two nodes. The longest path that bends at a given node is `left_height + right_height`, where each height counts the edges hanging below that side. The diameter is the largest such value over **all** nodes. It does not have to pass through the root.

```python
def diameter_of_binary_tree(root):
    best = 0

    def height(node):
        """Number of nodes on the longest downward path from node (0 for None)."""
        nonlocal best
        if node is None:
            return 0
        left = height(node.left)
        right = height(node.right)
        best = max(best, left + right)   # edges on the path that bends at node
        return 1 + max(left, right)

    height(root)
    return best
```

Here `height` counts nodes, so `left + right` is exactly the number of edges on the path through the current node: `left` edges down one side, `right` edges down the other.

```
            1
           /
          2
         / \
        4   5
       /     \
      8       6
               \
                7
```

At node 2: left height 2 (4, 8), right height 3 (5, 6, 7), so the path through 2 has 5 edges: 8-4-2-5-6-7. At the root: left height 4, right height 0, so only 4 edges. The diameter is 5, and it never touches the root.

**Complexity.** O(n) time, O(h) space. The naive version calls a separate height function at every node. That costs O(n log n) on a balanced tree and O(n²) on a skewed one, because subtree heights are recomputed again and again. Computing height and diameter in the same pass is the whole point.

The same "return one thing, update a global with another" shape solves Balanced Binary Tree (LeetCode 110): return the height, or -1 as soon as any subtree is unbalanced. It also solves Binary Tree Maximum Path Sum (LeetCode 124): return the best downward sum, and update the global with the best sum that bends at the node.

## Lowest Common Ancestor of a binary tree (LeetCode 236)

The LCA of `p` and `q` is the deepest node that has both as descendants. A node counts as its own descendant. Without BST ordering you can't choose a direction, so you have to search.

### Single-pass recursion

```python
def lowest_common_ancestor(root, p, q):
    if root is None or root is p or root is q:
        return root
    left = lowest_common_ancestor(root.left, p, q)
    right = lowest_common_ancestor(root.right, p, q)
    if left and right:        # p on one side, q on the other: root is the split point
        return root
    return left or right      # both on one side (or only one found so far): pass it up
```

What a call returns means one of three things: `None` (neither target is in this subtree), one of the targets (found it, keep passing it up), or the LCA itself (already resolved lower down, keep passing it up).

```
        3
       / \
      5   1
     / \ / \
    6  2 0  8
      / \
     7   4
```

- LCA(5, 1) = 3. The left call returns 5 and the right call returns 1, so both are non-null at 3.
- LCA(5, 4) = 5. The call on 5 returns 5 straight away without searching below it. The right side returns `None`, so 5 bubbles up. That is correct, because 5 is an ancestor of 4.

O(n) time, O(h) space. Returning immediately when `root is p or root is q` is essential. It is also the reason the algorithm gets "one target is an ancestor of the other" right.

### Brute force: compare root-to-node paths

Record the path from the root to `p` and the path to `q` (DFS with backtracking), then walk both paths together. The last node they share is the LCA. This is O(n) time but needs two traversals and O(n) extra space. It is worth saying out loud as your starting point before you give the single-pass version.

```python
def find_path(node, target, path):
    if node is None:
        return False
    path.append(node)
    if node is target or find_path(node.left, target, path) or find_path(node.right, target, path):
        return True
    path.pop()                     # backtrack: target is not under this node
    return False
```

### Iterative: parent pointers

Build a `child -> parent` map with BFS or DFS. Collect every ancestor of `p` (including `p`) into a set, then walk upward from `q` until you reach a node in that set.

```python
def lca_with_parents(root, p, q):
    parent = {root: None}
    stack = [root]
    while p not in parent or q not in parent:
        node = stack.pop()
        for child in (node.left, node.right):
            if child:
                parent[child] = node
                stack.append(child)
    ancestors = set()
    while p:
        ancestors.add(p)
        p = parent[p]
    while q not in ancestors:
        q = parent[q]
    return q
```

There is no recursion, so it is safe on very deep trees. If you need to answer many LCA queries on the same tree, build the parent map once and reuse it.

### Follow-up: what if `p` or `q` might be missing?

LeetCode 236 guarantees both nodes exist. Without that guarantee the single-pass version is wrong: if only `p` is present, it returns `p`. The fix is to search the whole tree, with no early return, and count how many targets you actually found:

```python
def lca_maybe_missing(root, p, q):
    found = 0

    def dfs(node):
        nonlocal found
        if node is None:
            return None
        left = dfs(node.left)
        right = dfs(node.right)
        if node is p or node is q:
            found += 1
            return node
        if left and right:
            return node
        return left or right

    result = dfs(root)
    return result if found == 2 else None
```

The recursion into children now happens **before** the target check, so a target sitting below another target still gets counted.

## Top-down and level-order practice

### Count Good Nodes (LeetCode 1448)

A node is "good" if no node on the path from the root to it has a larger value. The information you need (the maximum so far on this path) comes from the ancestors, so pass it down:

```python
def good_nodes(root):
    def dfs(node, max_so_far):
        if node is None:
            return 0
        good = 1 if node.val >= max_so_far else 0
        new_max = max(max_so_far, node.val)
        return good + dfs(node.left, new_max) + dfs(node.right, new_max)
    return dfs(root, root.val)
```

### Zigzag Level Order (LeetCode 103)

Do a normal level-order traversal and reverse every other level before appending it. Don't try to change the order in which children are enqueued; that gets messy fast.

```python
from collections import deque

def zigzag_level_order(root):
    if root is None:
        return []
    result, q, left_to_right = [], deque([root]), True
    while q:
        level = []
        for _ in range(len(q)):
            node = q.popleft()
            level.append(node.val)
            if node.left:
                q.append(node.left)
            if node.right:
                q.append(node.right)
        result.append(level if left_to_right else level[::-1])
        left_to_right = not left_to_right
    return result
```

**Space for BFS vs DFS.** BFS holds up to one full level, O(w) where w is the maximum width. That is about n/2 for the last level of a complete tree. DFS holds one root-to-leaf path, O(h). On a wide, bushy tree DFS uses less memory. On a long, skewed tree BFS does, and it also avoids Python's recursion limit of 1000.

## Which clue points to which pattern

| Clue | Pattern |
|---|---|
| "longest path between any two nodes", "diameter", "max path sum" | Bottom-up height, update a global max at every node |
| "lowest common ancestor", "distance between two nodes" | LCA recursion. For a BST, use the ordering instead |
| "on the path from the root", "max so far" | Top-down, pass state as a parameter |
| "each level", "zigzag" | BFS with a level-size snapshot |
