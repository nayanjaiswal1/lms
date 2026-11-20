---
kind: lesson
stable_key: git/capstone/lesson
course: git
section: capstone
section_title: 'Capstone: Team Workflow'
section_position: 14
title: 'Capstone Lab: Feature Branch to Release'
estimated_minutes: 60
source:
  - Pro Git book, ch. 5 "Distributed Git" and ch. 2.6 "Tagging"
  - git-tag(1), git-revert(1), git-rebase(1) manual pages
---

## Why this matters

Your first real release at Brightside. No hints about which command to use:
just the situation, like on the job. Build a feature on a branch, publish it,
catch up with a teammate's change, clean up, merge, tag, and fix a bad commit
that reaches `main`. The server is `/home/labuser/srv/git/storefront.git`; the
helper `~/bin/teammate` plays Maya.

## The workflow you are about to run

```
 origin/main  A---B---C---T--------M---(tag v1.1.0)---X---X'(revert of X)
                          \       /
 feature branch            D'----+     (D' = squashed + rebased copy of D1 D2 D3)

 T = teammate's commit that landed while you worked
 X = bad commit pushed to main,  X' = revert of X
```

```knowledge-check
{ "questions": [
  { "id": "git-cap-flow-q1", "type": "mcq",
    "prompt": "Why rebase the feature branch onto the latest main before merging?",
    "options": [
      {"id":"a","text":"So you resolve conflicts on your branch, and the final merge into main is clean and linear to review"},
      {"id":"b","text":"Because merge does not work after a fetch"},
      {"id":"c","text":"To rename commits"},
      {"id":"d","text":"To delete main"}],
    "correct": "a",
    "explanation": "Conflicts are resolved by the author, not at merge time on the shared branch. Merge works fine after fetch, rebase is not for renaming, and main is never deleted." }
] }
```

## Stage 1: build and publish

Clone the repo into `~/work/storefront` and create `feature/discount-banner`
with three commits: add `banner.txt`, a "WIP" tweak to it, and change the
`GREETING` line in `app.sh` to `GREETING="Welcome to the store"`.

[[lab-task:1]]

Publish the branch with upstream tracking (on a real host this is where you open
the pull request).

[[lab-task:2]]

Expected `git log --oneline --graph --all`:

```
* 8d1f6c2 (HEAD -> feature/discount-banner, origin/feature/discount-banner) Update greeting
* 02ab7e4 WIP banner styling
* c9e5130 Add banner text
* 4f7a1d9 (origin/main, origin/HEAD, main) Add check script
```

```knowledge-check
{ "questions": [
  { "id": "git-cap-publish-q1", "type": "mcq",
    "prompt": "What is a pull request, in Git terms?",
    "options": [
      {"id":"a","text":"A branch on the server plus a request to merge it, with review around it"},
      {"id":"b","text":"A special kind of commit"},
      {"id":"c","text":"A git command that downloads code"},
      {"id":"d","text":"A tag"}],
    "correct": "a",
    "explanation": "Git only knows branches; the PR UI is a feature of the hosting service. It is not a commit type, not git pull, and not a tag." }
] }
```

## Stage 2: main moves

Run `~/bin/teammate land-greeting` and fetch.

[[lab-task:3]]

Rebase your branch onto `origin/main`. The greeting commit conflicts: resolve
`app.sh` to `GREETING="Hello, welcome to the store"`, keep the `round` line,
and continue.

```
 after teammate:  origin/main  A---B---C---T
                  feature                \
                                          (still based on C)  D1---D2---D3

 git rebase origin/main:   A---B---C---T---D1'---D2'---D3'   (conflict on D3: GREETING line)
```

[[lab-task:4]]

```knowledge-check
{ "questions": [
  { "id": "git-cap-rebase-q1", "type": "mcq",
    "prompt": "In which commit of the replay did the conflict appear, and why?",
    "options": [
      {"id":"a","text":"The greeting commit: both main and the branch changed the GREETING line"},
      {"id":"b","text":"The banner.txt commit: new files always conflict"},
      {"id":"c","text":"The first commit, always"},
      {"id":"d","text":"None - rebase never conflicts"}],
    "correct": "a",
    "explanation": "Only the commit touching the line main also changed conflicts; the others replay cleanly. New files do not conflict, the first commit is not special, and rebases can conflict." }
] }
```

## Stage 3: tidy up and update the PR

Squash the three commits into one named `Add discount banner`, then update the
remote branch safely.

[[lab-task:5]]

[[lab-task:6]]

Expected:

```
* 5be0a93 (HEAD -> feature/discount-banner, origin/feature/discount-banner) Add discount banner
* 3a1c7f0 (origin/main, main) Change greeting wording
```

```knowledge-check
{ "questions": [
  { "id": "git-cap-squash-q1", "type": "mcq",
    "prompt": "After squashing a branch you already pushed, which push command is appropriate?",
    "options": [
      {"id":"a","text":"git push --force-with-lease"},
      {"id":"b","text":"git push (plain)"},
      {"id":"c","text":"git push --delete"},
      {"id":"d","text":"git pull"}],
    "correct": "a",
    "explanation": "History was rewritten, so a plain push is rejected. The lease keeps it safe. --delete removes the branch and pull downloads instead of uploading." }
] }
```

## Stage 4: merge and release

Update local `main`, merge the branch with `--no-ff` and the message
`Merge feature/discount-banner`, push, then create and push the annotated tag
`v1.1.0` (`Release 1.1.0`).

[[lab-task:7]]

[[lab-task:8]]

Expected `git ls-remote --tags origin`:

```
a14c7be...	refs/tags/v1.1.0
5be0a93...	refs/tags/v1.1.0^{}
```

## Stage 5: a bad commit reaches main

Run `~/bin/teammate land-bad`. Pull, confirm `sh check.sh` fails, undo the bad
commit **without rewriting history**, push, and confirm `sh check.sh` prints
`OK`.

```
 BEFORE revert                     AFTER git revert X; git push
 ...---M---X  <- main (broken)     ...---M---X---X'  <- main (fixed, history intact)
```

[[lab-task:9]]

```knowledge-check
{ "questions": [
  { "id": "git-cap-revert-q1", "type": "mcq",
    "prompt": "Why revert instead of reset --hard and force-push on a shared main?",
    "options": [
      {"id":"a","text":"Force-pushing would rewrite history that teammates and CI already have; revert adds a fixing commit"},
      {"id":"b","text":"Revert is always faster"},
      {"id":"c","text":"Reset does not work on main"},
      {"id":"d","text":"There is no difference"}],
    "correct": "a",
    "explanation": "Shared history is append-only; a revert is an ordinary, reviewable commit. Speed is not the reason, reset works on any branch, and the difference is exactly who gets broken." }
] }
```

## You made it

You ran the full loop: branch, publish, rebase, resolve, squash, lease-push,
merge, tag, revert. Next: the course review and the final exam.
