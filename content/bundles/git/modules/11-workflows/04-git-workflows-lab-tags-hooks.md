---
kind: lesson
stable_key: git/workflows/lab-tags-hooks
course: git
section: workflows
section_title: Team Workflows, Releases, Hooks and Signing
section_position: 11
title: 'Lab: Tag a Release and Enforce Commit Messages with a Hook'
position: 4
estimated_minutes: 30
source:
  - git-tag(1), git-describe(1), githooks(5) manual pages
---

## Why this matters

Releases need permanent names, and teams need rules that run themselves. In
`~/work/shop-release` you will tag an older commit as a release, publish the
tag, read `git describe`, and add a shared hook that enforces the team's commit
message format.

```bash
cd ~/work/shop-release
git log --oneline
```

Expected:

```
1a2b3c4 (HEAD -> main, origin/main) SHOP-5: Add coupon rules
8d9e0f1 SHOP-4: Start coupons
5c6d7e8 SHOP-3: Finish checkout
...
```

## Task 1: tag an older commit

Release 2.0.0 was `SHOP-3: Finish checkout`. Create an **annotated** tag
`v2.0.0` with the message `Release 2.0.0` on that commit.

[[lab-task:1]]

Check: `git cat-file -t v2.0.0` prints `tag` (a lightweight tag would print
`commit`).

## Task 2: push it

[[lab-task:2]]

Expected `git ls-remote --tags origin`:

```
<tag-object-hash>	refs/tags/v2.0.0
<commit-hash>	refs/tags/v2.0.0^{}
```

## Task 3: where is HEAD relative to the release?

Save `git describe` output into `~/work/describe.txt`.

[[lab-task:3]]

Expected shape: `v2.0.0-2-g1a2b3c4` (two commits after the tag).

## Task 4: a shared commit-msg hook

Create `.githooks/commit-msg` that exits 1 unless the subject starts with a
ticket key such as `SHOP-42: `. Make it executable and set `core.hooksPath`.

```sh
#!/bin/sh
head -1 "$1" | grep -qE '^[A-Z]+-[0-9]+: .+' || {
  echo "commit-msg: subject must look like 'SHOP-42: Describe change'" >&2
  exit 1
}
```

[[lab-task:4]]

## Task 5: commit the hook, through the hook

First try `git commit -m "add hook"` and watch it be rejected. Then commit with
`SHOP-7: Add commit-msg hook`.

[[lab-task:5]]

Check: `git ls-tree HEAD .githooks/` shows mode `100755`.

## Remember

- Annotated tags for releases; push them explicitly.
- `git describe` turns any commit into a readable version.
- Share hooks with a versioned folder and `core.hooksPath`; enforce for real in CI.
