---
kind: lesson
stable_key: 100-days/day-15/lesson
course: 100-days-of-devops
section: day-15-stash-reset-reflog
section_title: 'Day 15: Stash, reset, reflog recovery'
section_position: 17
section_group: 'Block 2: Git (days 11 to 20)'
title: 'Day 15: Undo almost anything in git'
estimated_minutes: 55
source:
  - original
---

Git rarely destroys committed work, but it will happily hide it from you. Today is the toolkit for the moments you think you lost something: shelve work in progress, move branch labels with `reset`, and find "lost" commits in the reflog.

## Stash: shelve work in progress

You are halfway through a change and need a clean tree to fix something else. Commit-ing half-work is noisy; stash it.

```bash
git stash push -u -m "wip: experiment"   # -u also takes untracked files
git stash list                           # stash@{0}: On main: wip: experiment
git stash show -p stash@{0}              # see what is inside
git stash pop                            # re-apply the newest and drop it
git stash apply stash@{1}                # re-apply a specific one, keep it
git stash drop stash@{1}                 # delete one
```

Stashes are local and temporary. If you will not return within a day, make a branch instead (`git stash branch NAME`).

[[lab-task:1]]

## Reset: move the branch label

`git reset TARGET` moves the current branch to TARGET. The mode decides what happens to the index and the files:

| Mode | Branch | Index | Working files |
|---|---|---|---|
| `--soft` | moves | kept (staged) | kept |
| `--mixed` (default) | moves | reset | kept |
| `--hard` | moves | reset | **overwritten** |

```bash
git reset --soft HEAD~2     # undo two commits, keep everything staged
git reset HEAD~1            # undo a commit, keep changes as unstaged edits
git reset --hard origin/main  # make the branch identical to the remote (destroys local edits)
git restore --staged file   # unstage one file (reset for a single path)
```

Reset rewrites history, so never use it on commits you have already pushed to a shared branch; use `git revert` (a new commit that undoes an old one) there.

[[lab-task:2]]

## Interrupted work and hotfixes

The usual dance: stash, fix, return. Commit a single path to keep unrelated edits out of the fix, and use `pop` to resume.

```bash
git stash push -u -m "wip"
echo 1.0.1 > VERSION
git commit -m "Hotfix: bump version" VERSION
git stash pop                # if it conflicts, git keeps the stash; resolve as on day 14
```

[[lab-task:3]]

## The reflog: your safety net

Every time `HEAD` or a branch moves, git appends a line to the reflog. A commit that nothing points to is still in the object database and in the reflog.

```bash
git reflog                          # HEAD@{0}, HEAD@{1}, ... with the action that moved HEAD
git reflog show main                # the same for one branch
git reset --hard HEAD@{2}           # return the branch to where it was two moves ago
git branch rescued 4f2a9c1          # keep a found commit by naming it
git fsck --lost-found               # last resort: list unreachable commits
```

Rescue first, think later: create the branch the moment you spot the commit. Entries expire after about 90 days (30 for unreachable ones), and reflogs live only in your clone, so a fresh clone cannot recover your mistakes.

[[lab-task:4]]

## Check yourself

```knowledge-check
{ "questions": [
  { "id": "d15-q1", "type": "mcq",
    "prompt": "You pushed a bad commit to a shared main branch. What is the appropriate way to undo it?",
    "options": [
      {"id": "a", "text": "git revert the commit and push the new commit"},
      {"id": "b", "text": "git reset --hard HEAD~1 and force-push"},
      {"id": "c", "text": "Delete the repository and reclone"},
      {"id": "d", "text": "git stash the commit"}
    ],
    "correct": "a",
    "explanation": "Revert adds a new commit that undoes the change without rewriting history others already have. Reset plus force-push breaks everyone's clones." },
  { "id": "d15-q2", "type": "mcq",
    "prompt": "You ran `git stash` and your new, never-added file notes.txt is still in the folder. Why?",
    "options": [
      {"id": "a", "text": "Stash ignores untracked files unless you pass -u"},
      {"id": "b", "text": "Stash only saves committed files"},
      {"id": "c", "text": "The file is hidden by .gitignore"},
      {"id": "d", "text": "Stash failed silently"}
    ],
    "correct": "a",
    "explanation": "By default stash saves tracked changes only. -u (--include-untracked) adds untracked files." }
] }
```
