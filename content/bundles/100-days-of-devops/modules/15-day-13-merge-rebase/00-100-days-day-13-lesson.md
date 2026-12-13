---
kind: lesson
stable_key: 100-days/day-13/lesson
course: 100-days-of-devops
section: day-13-merge-rebase
section_title: 'Day 13: Merge vs rebase'
section_position: 15
section_group: 'Block 2: Git (days 11 to 20)'
title: 'Day 13: Bring branches back together'
estimated_minutes: 55
source:
  - original
---

Two branches that have both moved forward must eventually become one. Git offers two ways to do it, and the choice shapes how your history reads for years: **merge** records that two lines of work joined, **rebase** rewrites your commits so they look like they were always built on the latest code.

## Fast-forward and merge commits

Suppose `main` has not moved since you branched. Then merging is trivial: git slides the `main` label forward (a **fast-forward**). If both sides have new commits, git creates a **merge commit** with two parents.

```bash
git switch main
git merge feature/ff                 # fast-forward when possible
git merge --ff-only feature/ff       # refuse unless it can fast-forward
git merge --no-ff -m "Merge feature/a" feature/a   # always record a merge commit
git log --oneline --graph --all
```

The branch you are on receives the changes; the branch you name is left alone.

[[lab-task:1]]

A merge commit never rewrites anything, so it is the safe choice for branches other people have seen. The cost is a busier graph. `git log --first-parent` follows only the main line and skips what happened inside merged branches.

[[lab-task:2]]

## Rebase

Rebase takes the commits unique to your branch and replays them on another base.

```bash
git switch feature/b
git rebase main                      # replay feature/b's commits on top of main
git log --oneline --graph --all      # a straight line now
```

Every replayed commit is a **new** commit with a new hash. Use rebase to tidy *your own, unpublished* work and to stay current with `main`. Never rebase commits that teammates have pulled, or their history will diverge from yours. If you do rewrite a branch you already pushed, the push needs `--force-with-lease`, which refuses when someone else pushed in between.

[[lab-task:3]]

## Squash merges

When a branch is full of "wip" and "fix typo" commits, a squash merge turns it into one commit on the target.

```bash
git switch main
git merge --squash feature/c         # stages the combined changes, no commit yet
git commit -m "Add search"
```

Compare the strategies: merge keeps true history, rebase gives linear history, squash gives one commit per feature. Pick one convention per repository and write it down in your contributing guide. Interactive rebase (`git rebase -i`) can also squash and reorder commits locally before you share them.

[[lab-task:4]]

## Check yourself

```knowledge-check
{ "questions": [
  { "id": "d13-q1", "type": "mcq",
    "prompt": "Your feature branch is already on GitHub and two teammates have pulled it. You want to tidy it up. Which is the safest option?",
    "options": [
      {"id": "a", "text": "Merge main into it instead of rewriting its history, or agree with the team before rebasing and force-pushing"},
      {"id": "b", "text": "Rebase and git push --force without telling anyone"},
      {"id": "c", "text": "Delete the remote branch"},
      {"id": "d", "text": "Reset --hard to main"}
    ],
    "correct": "a",
    "explanation": "Rebase replaces commits. Teammates who already have the old ones would have to untangle diverged history. Merging adds commits without rewriting." },
  { "id": "d13-q2", "type": "mcq",
    "prompt": "After a squash merge of feature/x, `git branch -d feature/x` refuses. Why?",
    "options": [
      {"id": "a", "text": "Git recorded no merge, so the branch's commits are not reachable from main"},
      {"id": "b", "text": "The squash failed"},
      {"id": "c", "text": "Branches with a slash cannot be deleted"},
      {"id": "d", "text": "-d only works on remote branches"}
    ],
    "correct": "a",
    "explanation": "A squash commit has the same changes but not the same commits. Git cannot tell the work is in main, so use -D once you are sure." }
] }
```
