---
kind: lesson
stable_key: git/merge-conflicts/lesson
course: git
section: merge-conflicts
section_title: Merge Conflicts
section_position: 6
title: 'Lab: Resolve, Abort and Remember Conflicts'
position: 3
estimated_minutes: 40
source:
  - Pro Git book, ch. 3.2 "Basic Merging" and ch. 7.8 "Rerere"
  - git-merge(1), git-rerere(1) manual pages
---

## Why this matters

In `~/work/config-app`, `main` and two feature branches all edited the same
config lines. You will trigger a conflict, resolve it by combining both sides,
finish the merge, abort a second one, and finally let rerere record a
resolution.

```bash
cd ~/work/config-app
git log --oneline --graph --all
```

## Task 1: trigger the conflict

Merge `feature/timeout` into `main` and stop at the conflict. Do not resolve
yet.

[[lab-task:1]]

Expected output and file:

```
Auto-merging app.conf
CONFLICT (content): Merge conflict in app.conf
Automatic merge failed; fix conflicts and then commit the result.

name=app
<<<<<<< HEAD
timeout=60
=======
timeout=45
>>>>>>> feature/timeout
log=info
retries=3
```

## Task 2: resolve by combining

Make `app.conf` keep `timeout=60` from `main` **and** `retries=3` from the
feature branch. Remove every marker and stage the file. Do not commit yet.

[[lab-task:2]]

Check: `git status` says `All conflicts fixed but you are still merging.`

## Task 3: complete the merge

Commit with the default message.

[[lab-task:3]]

Expected graph:

```
*   6be1f20 (HEAD -> main) Merge branch 'feature/timeout'
|\
| * c2a9d41 (feature/timeout) Raise timeout to 45 and add retries
* | 14e8b07 Raise timeout to 60
|/
* a70d3e5 Initial config
```

## Task 4: a second conflict

Merge `feature/log-level`. `logging.conf` conflicts (debug vs warn). Stop there.

[[lab-task:4]]

## Task 5: abort

Decide it is not the right time. Abort so the repository is exactly as before.

[[lab-task:5]]

Expected `git status`:

```
On branch main
nothing to commit, working tree clean
```

## Task 6: record a resolution with rerere

Enable rerere for this repository, merge `feature/log-level` again, resolve
`logging.conf` as `level=warn`, and commit.

[[lab-task:6]]

Expected messages along the way:

```
Recorded preimage for 'logging.conf'
...
Recorded resolution for 'logging.conf'.
```

and `ls .git/rr-cache/*/` shows `postimage  preimage`.

## Remember

- Read `git status` at every step of a conflict.
- Combine both sides when both are right.
- `--abort` is your undo button while the merge is in progress.
