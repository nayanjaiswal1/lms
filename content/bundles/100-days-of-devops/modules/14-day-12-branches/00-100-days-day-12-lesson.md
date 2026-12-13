---
kind: lesson
stable_key: 100-days/day-12/lesson
course: 100-days-of-devops
section: day-12-branches
section_title: 'Day 12: Branches'
section_position: 14
section_group: 'Block 2: Git (days 11 to 20)'
title: 'Day 12: Branches are just movable labels'
estimated_minutes: 50
source:
  - original
---

A branch lets you work on something without disturbing the line everyone depends on. In git it costs nothing, because a branch is only a 41-byte file naming one commit. Understand that and the rest of git (merge, rebase, reset) stops being magic.

## Branches and HEAD

`HEAD` normally points to a branch; the branch points to a commit; each commit points to its parent. Committing creates a new commit and moves the *current* branch label to it.

```bash
git branch                      # list local branches (* marks the current one)
git switch -c feature/login     # create and switch (older: git checkout -b)
git switch main                 # go back
git log --oneline --graph --all # see all labels on the graph
```

Switching branches rewrites your working tree to match the target, so commit or stash your edits first. Names with slashes (`feature/login`, `hotfix/typo`) are a convention that groups branches; they are not folders.

[[lab-task:1]]

## Listing, renaming and deleting

```bash
git branch -m old new           # rename
git branch -d name              # delete, but only if fully merged
git branch -D name              # delete even if unmerged (loses the only reference)
git branch --merged main        # branches already contained in main
git branch --no-merged main     # branches with work main does not have
```

Make `--merged` and `--no-merged` part of your clean-up routine: the first list is safe to delete, the second needs a decision.

[[lab-task:2]]

## Start points and detached HEAD

Any commit-ish works as a start point: a hash, `HEAD~3`, a tag, another branch.

```bash
git branch release/1.0 4f2a9c1  # label an old commit, stay where you are
git switch --detach 4f2a9c1     # look around; HEAD points at a commit, not a branch
git switch -                    # back to the previous branch
```

A **detached HEAD** is fine for looking and testing. If you commit there, give the work a branch (`git switch -c rescue`) before leaving, or the commit becomes unreachable.

[[lab-task:3]]

## Remotes and upstream tracking

A remote is a named URL to another repository, a bare one on a server or, here, a folder.

```bash
git remote -v                          # list remotes
git push -u origin feature/login       # publish and set upstream
git status                             # "Your branch is up to date with 'origin/feature/login'"
git branch -vv                         # each branch with its upstream and ahead/behind
git fetch                              # update origin/* without touching your branches
```

`origin/feature/login` is a **remote-tracking branch**: your last known copy of the remote's branch. `fetch` updates it, `pull` is fetch plus merge.

[[lab-task:4]]

## Check yourself

```knowledge-check
{ "questions": [
  { "id": "d12-q1", "type": "mcq",
    "prompt": "You are on feature/login and run `git commit`. What moves?",
    "options": [
      {"id": "a", "text": "Only the feature/login label, to the new commit"},
      {"id": "b", "text": "Both feature/login and main"},
      {"id": "c", "text": "Only HEAD, and no branch"},
      {"id": "d", "text": "Nothing until you push"}
    ],
    "correct": "a",
    "explanation": "HEAD names the current branch, and committing advances that one branch label to the new commit. Other branches stay where they were." },
  { "id": "d12-q2", "type": "mcq",
    "prompt": "`git branch -d experiment` refuses with 'not fully merged'. What is the right reaction?",
    "options": [
      {"id": "a", "text": "Check what the branch holds (git log main..experiment) and merge it or knowingly use -D"},
      {"id": "b", "text": "Always use -D"},
      {"id": "c", "text": "Delete the .git directory"},
      {"id": "d", "text": "Rename it to experiment-old and forget it"}
    ],
    "correct": "a",
    "explanation": "The refusal means the branch has commits no other branch contains. Look first, then merge or delete on purpose." }
] }
```
