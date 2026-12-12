---
kind: lesson
stable_key: interview-prep-45/note-dsa1-bfs-views-and-path-reconstruction
course: interview-prep-45
section: dsa
section_title: Data Structures & Algorithms
section_position: 2
title: 'Notes: BFS Extras: Tree Side Views and Shortest-Path Reconstruction'
position: 103
estimated_minutes: 15
source:
  - knowledge/dsa/trees-graphs-backtracking.md
---

Trees: Traversals and Core Patterns covers all four traversals and Binary Tree Level Order Traversal. Graphs: BFS and DFS covers BFS on grids, marking nodes visited when they're enqueued, and how to choose between BFS and DFS. Topological Sort and Cycle Detection and Backtracking cover the rest of the usual graph templates. This note adds two short variations on that BFS template: reading a tree's side view from the level snapshot, and getting the actual shortest path back, not just its length, without storing a whole path in every queue entry.

## Binary Tree Right Side View

[LeetCode 199](https://leetcode.com/problems/binary-tree-right-side-view/)

Return the values you would see standing to the right of the tree: the last node of each level. It's level-order BFS with one change. Take a snapshot of the level size, and record the node at index `level_size - 1`.

```python
from collections import deque

def right_side_view(root) -> list[int]:
    if root is None:
        return []
    result, queue = [], deque([root])
    while queue:
        level_size = len(queue)              # snapshot: number of nodes in this level
        for i in range(level_size):
            node = queue.popleft()
            if i == level_size - 1:          # last node popped in this level
                result.append(node.val)
            if node.left:
                queue.append(node.left)
            if node.right:
                queue.append(node.right)
    return result
```

**Complexity:** O(n) time. O(w) space, where w is the maximum width of the tree.

**Common mistake:** assuming the right side view is the path you get by always following `node.right`. In the tree below, the left subtree is deeper, so its node `5` is visible from the right on the bottom level:

```text
      1
     / \
    2   3
     \
      5        right side view: [1, 3, 5]
```

**Variants from the same template:**
- **Left side view:** record the node at `i == 0`.
- **Largest value in each row** ([LeetCode 515](https://leetcode.com/problems/find-largest-value-in-each-tree-row/)): take the max over the level.
- **Average of levels** ([LeetCode 637](https://leetcode.com/problems/average-of-levels-in-binary-tree/)): sum over the level, then divide by `level_size`.

**DFS alternative:** visit the right child before the left, and pass the depth down. The first node you reach at each new depth is the one visible from the right. `if depth == len(result): result.append(node.val)`. This uses O(h) stack space instead of O(w) queue space, which helps on wide, shallow trees.

```knowledge-check
{ "questions": [
    { "id": "dsa-notes-bfs-right-view-q1", "type": "mcq",
      "prompt": "Why does the right-side-view BFS snapshot len(queue) before the inner loop?",
      "options": [
        {"id": "a", "text": "Children are appended during the loop, so the snapshot fixes exactly which nodes belong to the current level"},
        {"id": "b", "text": "len(queue) is O(n) in Python, so calling it once is faster"},
        {"id": "c", "text": "To avoid visiting a node twice"},
        {"id": "d", "text": "To make the traversal depth-first"}
      ],
      "correct": "a",
      "explanation": "Without the snapshot, the loop would keep popping the next level's nodes as they are added, and you could no longer tell which node is last in its level." }
] }
```

## Reconstructing the shortest path with parent pointers

BFS on an unweighted graph finds shortest distances. When the question asks for the path itself, the obvious approach is to put a full path list in every queue entry:

```python
queue = deque([[start]])
...
queue.append(path + [neighbor])     # copies the whole path for every enqueue
```

That works, but every enqueue copies a list as long as the current distance. On a long path or a large graph, that costs up to O(V · L) memory and time, where L is the length of the path. The standard fix is to store **one parent pointer per node** when you discover it, and then walk backwards from the target once at the end:

```python
from collections import deque

def shortest_path(graph: dict, start, end) -> list:
    parent = {start: None}            # doubles as the visited set
    queue = deque([start])
    while queue:
        node = queue.popleft()
        if node == end:
            break
        for nb in graph[node]:
            if nb not in parent:      # mark at enqueue time
                parent[nb] = node
                queue.append(nb)

    if end not in parent:
        return []                     # unreachable
    path = []
    node = end
    while node is not None:           # walk parent links back to start
        path.append(node)
        node = parent[node]
    return path[::-1]
```

**Complexity:** O(V + E) time and O(V) space, however long the path is.

Why the parent links give a *shortest* path: BFS discovers each node for the first time from a node one level closer to `start`. Walking the parent links back from `end` therefore goes down by exactly one level at each step.

The same parent-map idea also works on a grid (key the dict on `(row, col)`), for Word Ladder II-style "return the actual sequence" questions, and in Dijkstra's algorithm. In Dijkstra you update the parent whenever you relax an edge, because a node's best parent can change before it is finalized.

> **Remember:** a side view is BFS plus a level-size snapshot, recording the last (or first) node of each level. To return a path, store a parent for each node, not a full path per queue entry, and walk back from the target once.
