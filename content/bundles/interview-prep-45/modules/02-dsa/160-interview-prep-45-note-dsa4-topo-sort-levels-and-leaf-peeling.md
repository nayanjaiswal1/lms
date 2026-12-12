---
kind: lesson
stable_key: interview-prep-45/note-dsa4-topo-sort-levels-and-leaf-peeling
course: interview-prep-45
section: dsa
section_title: Data Structures & Algorithms
section_position: 2
title: 'Notes: Topological Sort Variants (Levels, Uniqueness, Leaf Peeling)'
position: 160
estimated_minutes: 25
source:
  - learning/interview-prep-60days/day15-graphs-topological-sort.md
---

The lesson Topological Sort and Cycle Detection already teaches Kahn's algorithm, the DFS finish-order approach, three-state cycle detection, Course Schedule I and II, and Alien Dictionary. This note covers the follow-up questions interviewers ask once you have a working Course Schedule: counting the minimum number of rounds (semesters), checking whether the order is unique, getting the smallest possible order, choosing between Kahn's and DFS on purpose, and the leaf-peeling trick behind Minimum Height Trees.

## Kahn's algorithm by levels: minimum semesters

Plain Kahn's pops one node at a time. If you process the queue one **level** at a time, where a level is everything that is ready at the same moment, the number of levels is the minimum number of rounds needed when any number of independent tasks can run in parallel. This is Parallel Courses (LeetCode 1136): courses are labeled `1..n`, `relations[i] = [prev, next]`, and you return the minimum number of semesters, or `-1` if there is a cycle.

```python
from collections import deque

def minimum_semesters(n: int, relations: list[list[int]]) -> int:
    adj = [[] for _ in range(n + 1)]
    indeg = [0] * (n + 1)
    for prev, nxt in relations:
        adj[prev].append(nxt)
        indeg[nxt] += 1

    queue = deque(c for c in range(1, n + 1) if indeg[c] == 0)
    semesters = taken = 0
    while queue:
        semesters += 1
        for _ in range(len(queue)):      # only the nodes ready at the start of this level
            course = queue.popleft()
            taken += 1
            for nxt in adj[course]:
                indeg[nxt] -= 1
                if indeg[nxt] == 0:
                    queue.append(nxt)    # becomes ready next semester
    return semesters if taken == n else -1


print(minimum_semesters(3, [[1, 3], [2, 3]]))           # 2
print(minimum_semesters(3, [[1, 2], [2, 3], [3, 1]]))   # -1
```

The level count equals the number of nodes on the **longest path** in the DAG. So "minimum time to finish all jobs with unlimited workers" is really "longest path in a DAG", and level-by-level Kahn's computes it in O(V + E). If each task has a duration (Parallel Courses III, LeetCode 2050), replace the level counter with `finish[next] = max(finish[next], finish[course] + time[next])` as you relax edges, starting from `finish[c] = time[c]` for every course; the answer is `max(finish)`.

## Is the topological order unique?

A DAG has exactly one topological order only when there is never a choice about what comes next. In Kahn's terms, the queue must never hold more than one node. Equivalently, consecutive nodes in the order must all be joined by edges, so the order forms a single path through every node (a Hamiltonian path).

```python
from collections import deque

def has_unique_order(n: int, edges: list[list[int]]) -> bool:
    adj = [[] for _ in range(n)]
    indeg = [0] * n
    for u, v in edges:
        adj[u].append(v)
        indeg[v] += 1

    queue = deque(i for i in range(n) if indeg[i] == 0)
    processed = 0
    while queue:
        if len(queue) > 1:
            return False        # two nodes ready at once: either could go first
        node = queue.popleft()
        processed += 1
        for nxt in adj[node]:
            indeg[nxt] -= 1
            if indeg[nxt] == 0:
                queue.append(nxt)
    return processed == n       # a cycle means there is no order at all
```

This is the core of Sequence Reconstruction (LeetCode 444): build the graph from the given subsequences and check that the order is both unique and equal to the target.

## The lexicographically smallest order

"Return any valid order" lets you use a plain FIFO queue. If the interviewer asks for the **smallest** order (for example, the alphabetically first build order), swap the queue for a min-heap so you always take the smallest ready node. The cost becomes O(V log V + E).

```python
import heapq

def smallest_topo_order(n: int, edges: list[list[int]]) -> list[int]:
    adj = [[] for _ in range(n)]
    indeg = [0] * n
    for u, v in edges:
        adj[u].append(v)
        indeg[v] += 1

    heap = [i for i in range(n) if indeg[i] == 0]
    heapq.heapify(heap)
    order = []
    while heap:
        node = heapq.heappop(heap)
        order.append(node)
        for nxt in adj[node]:
            indeg[nxt] -= 1
            if indeg[nxt] == 0:
                heapq.heappush(heap, nxt)
    return order if len(order) == n else []


print(smallest_topo_order(4, [[3, 1], [2, 1]]))   # [0, 2, 3, 1]
```

The DFS approach cannot easily give you this, which is one more reason to know Kahn's well.

## Choosing Kahn's or DFS on purpose

Both run in O(V + E). Pick based on what else the problem needs:

| Situation | Use |
|---|---|
| Need levels, rounds, or minimum semesters | Kahn's, processed level by level |
| Need the smallest or a priority-based order | Kahn's with a min-heap |
| Graph may be a long chain (10^4+ nodes) in Python | Kahn's; recursive DFS can exceed Python's default recursion limit of about 1000 |
| Already running DFS for something else (for example, strongly connected components with Kosaraju's algorithm, which needs the DFS finish order) | DFS |
| Need the order reversed anyway, such as "dependencies before dependents" from a dependents list | DFS post-order, no final reverse needed |

Disconnected graphs need no special handling in Kahn's, because every component's zero in-degree nodes are seeded at the start. In DFS, the outer `for node in range(n)` loop is what covers every component; starting only from node `0` is a classic bug.

> **Remember:** topological sort orders nodes by their edges, never by their labels. Node `5` can come before node `1`.

## Leaf peeling: Minimum Height Trees

Minimum Height Trees (LeetCode 310) gives an undirected tree with `n` nodes and asks which roots produce the smallest height. Trying every root with BFS is O(n²). The fast version is Kahn's idea on an undirected tree: repeatedly remove every current leaf (degree 1) at once, like peeling an onion. The last one or two nodes left are the answer.

Why one or two? The best roots are the middle of the tree's longest path (its diameter). A path with an odd number of nodes has one middle node; an even number has two.

```python
def find_min_height_trees(n: int, edges: list[list[int]]) -> list[int]:
    if n <= 2:
        return list(range(n))

    adj = [set() for _ in range(n)]
    for a, b in edges:
        adj[a].add(b)
        adj[b].add(a)

    leaves = [i for i in range(n) if len(adj[i]) == 1]
    remaining = n
    while remaining > 2:
        remaining -= len(leaves)
        next_leaves = []
        for leaf in leaves:
            neighbor = adj[leaf].pop()      # a leaf has exactly one neighbor
            adj[neighbor].remove(leaf)
            if len(adj[neighbor]) == 1:
                next_leaves.append(neighbor)
        leaves = next_leaves
    return leaves


print(find_min_height_trees(4, [[1, 0], [1, 2], [1, 3]]))                  # [1]
print(find_min_height_trees(6, [[3, 0], [3, 1], [3, 2], [3, 4], [5, 4]]))  # [3, 4]
```

Each node and edge is removed once, so this is O(n) time and space. The loop condition is `remaining > 2`, not "until the leaf list is empty": if you keep going, you peel away the answer.

## Quick check

<details>
<summary>Why does processing Kahn's queue level by level give the minimum number of semesters?</summary>

A course can be taken only after all its prerequisites, so a course at the end of a dependency chain of length k cannot be taken before semester k. Level-by-level Kahn's takes every course as soon as all its prerequisites are done, so it reaches exactly that bound. The number of levels equals the longest path in the DAG.
</details>

<details>
<summary>How do you tell from Kahn's algorithm that the topological order is unique?</summary>

The queue never holds more than one node at a time, and every node gets processed. If two nodes are ever ready together, either could go first, so there are at least two orders.
</details>

<details>
<summary>In Minimum Height Trees, why stop peeling when two or fewer nodes remain?</summary>

The roots with minimum height are the center of the tree's longest path, which is one node or two adjacent nodes. Peeling further would remove those centers.
</details>
