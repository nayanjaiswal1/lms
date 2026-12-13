---
kind: lesson
stable_key: 100-days/day-14/lesson
course: 100-days-of-devops
section: day-14-conflicts
section_title: 'Day 14: Conflict resolution'
section_position: 16
section_group: 'Block 2: Git (days 11 to 20)'
title: 'Day 14: Resolve conflicts without fear'
estimated_minutes: 55
source:
  - original
---

Conflicts have a bad reputation they do not deserve. A conflict is git telling you "two people changed the same lines and I will not guess which is right". Resolving one is editing a file and saying you are done. The skill is staying calm and knowing which commands show where you are.

## What a conflict looks like

When `git merge` cannot combine changes automatically it stops and marks the files:

```text
<<<<<<< HEAD
timeout=60
||||||| parent of the other branch   (shown with diff3/zdiff3)
timeout=30
=======
timeout=45
>>>>>>> feature/timeout
```

Above `=======` is your current branch (`HEAD`), below is the branch being merged, and with the `diff3` or `zdiff3` style the middle section shows the common ancestor. Seeing the original text makes it clear what each side meant to change. `git status` lists "both modified" paths, and `git diff` shows the conflicts still open.

```bash
git config merge.conflictStyle zdiff3    # this repository only; add --global for all
```

[[lab-task:1]]

## Resolve a merge

The workflow is always the same: edit, stage, finish.

```bash
git merge feature/timeout        # CONFLICT (content): Merge conflict in app.conf
$EDITOR app.conf                 # choose the final text, delete all markers
git add app.conf                 # marks it resolved
git commit                       # concludes the merge (message prefilled)
git merge --abort                # or: give up and return to before the merge
```

Run the tests or at least `grep -rn '<<<<<<<' .` before committing. A conflict resolved wrongly looks like a clean commit, so read the final file instead of trusting that the markers are gone.

[[lab-task:2]]

## Resolve during a rebase

A rebase replays your commits one at a time, so a branch of five commits may conflict up to five times. Each time, resolve, stage and continue:

```bash
git rebase main                  # stops at the first conflicting commit
$EDITOR ports.conf
git add ports.conf
git rebase --continue            # replay the next commit
git rebase --abort               # forget it all
git rebase --skip                # drop this commit (rarely right)
```

Do not run `git commit` in the middle of a rebase; `--continue` does it. The side labels flip in a rebase: `HEAD`/ours is the branch you rebase onto, and theirs is the commit being replayed.

[[lab-task:3]]

## Taking a whole side, and tools that help

Some files should never be merged line by line.

```bash
git checkout --theirs deps.lock   # incoming version (merge) / your commit (rebase)
git checkout --ours deps.lock     # current branch's version
git add deps.lock
git merge -X theirs feature/lock  # prefer the incoming side for every conflicting hunk
git config rerere.enabled true    # remember resolutions and replay them next time
git log --merge -p                # only the commits involved in the conflict
```

If a conflict feels too big, abort and merge a smaller piece first or ask the other author to rebase. Prevention beats cure: short-lived branches, small commits and frequent syncs with `main` keep conflicts small.

[[lab-task:4]]

## Check yourself

```knowledge-check
{ "questions": [
  { "id": "d14-q1", "type": "mcq",
    "prompt": "You are halfway through `git rebase main` with a conflict and decide you cannot finish today. What returns your branch to exactly how it was?",
    "options": [
      {"id": "a", "text": "git rebase --abort"},
      {"id": "b", "text": "git commit -a and move on"},
      {"id": "c", "text": "git rebase --continue without resolving"},
      {"id": "d", "text": "Delete the file with conflict markers"}
    ],
    "correct": "a",
    "explanation": "--abort cancels the rebase and restores the branch as it was before you started. Committing or continuing with markers in files would record broken content." },
  { "id": "d14-q2", "type": "mcq",
    "prompt": "During `git rebase main`, what does `git checkout --theirs file` give you?",
    "options": [
      {"id": "a", "text": "Your own commit's version, the one being replayed"},
      {"id": "b", "text": "The version from main"},
      {"id": "c", "text": "The common ancestor"},
      {"id": "d", "text": "An empty file"}
    ],
    "correct": "a",
    "explanation": "In a rebase the roles reverse: ours is the branch you replay onto (main) and theirs is your commit being replayed. In a merge it is the other way around." }
] }
```
