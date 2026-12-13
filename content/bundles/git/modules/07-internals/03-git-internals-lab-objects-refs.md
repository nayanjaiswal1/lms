---
kind: lesson
stable_key: git/internals/lab-objects-refs
course: git
section: internals
section_title: 'Under the Hood: Objects, Refs and the Index'
section_position: 7
title: 'Lab: Explore Objects and Refs by Hand'
position: 3
estimated_minutes: 40
source:
  - Pro Git book, ch. 10 "Git Internals"
  - git-cat-file(1), git-hash-object(1), git-update-ref(1), gitrevisions(7) manual pages
---

## Why this matters

Reading about objects and refs is abstract. In this lab you create a blob by
hand, walk from a commit to its tree and to an old file version, make a branch
by writing a ref, and rescue a commit that no branch points at. After this,
"rebase made new commits" and "reset moved the branch" will feel concrete.

```bash
cd ~/work/vault
git log --oneline --graph --all
```

Expected (hashes differ):

```
* 6c1d2e0 (HEAD -> main) Add key list
* 3b7a9f4 Go to production
* 91e0c55 (tag: v1) Switch to staging
* 0f2d8aa Initial vault
```

The "Detached experiment" commit does not appear: nothing points at it.

## Task 1: store a blob

Ask Git to hash the line `hello objects` **and write it** into the database.

[[lab-task:1]]

Check: `echo "hello objects" | git hash-object --stdin` prints a hash, and
`git cat-file -p <that hash>` prints `hello objects`.

## Task 2: find the root tree

Every commit points to one root tree. Save HEAD's tree hash into
`~/work/tree.txt`.

[[lab-task:2]]

Look inside it with `git cat-file -p 'HEAD^{tree}'`:

```
100644 blob ...	README.md
100644 blob ...	config.txt
100644 blob ...	keys.txt
```

## Task 3: a file in an old release

Use the `<rev>:<path>` syntax to get the blob of `config.txt` at tag `v1`, and
save its hash into `~/work/blob.txt`.

[[lab-task:3]]

Check: `git cat-file -p v1:config.txt` prints `mode=staging`, while
`cat config.txt` prints `mode=prod`.

## Task 4: a branch is just a ref

Create the branch `manual` at `main~1` with `git update-ref`.

[[lab-task:4]]

Check: `git show-ref` now lists `refs/heads/manual`.

## Task 5: rescue the lost commit

Find "Detached experiment" in the reflog and give it a branch named `rescued`.

[[lab-task:5]]

Expected snippet of `git reflog`:

```
6c1d2e0 HEAD@{0}: checkout: moving from 7a0e413... to main
7a0e413 HEAD@{1}: commit: Detached experiment
3b7a9f4 HEAD@{2}: checkout: moving from main to HEAD~1
```

## Remember

- `hash-object -w`, `cat-file -t/-p` and `rev-parse` let you inspect anything.
- `<rev>:<path>` names a file version; `<rev>^{tree}` names a snapshot.
- Branches are refs; the reflog keeps commits findable after refs move away.
