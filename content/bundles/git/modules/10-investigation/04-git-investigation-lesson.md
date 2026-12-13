---
kind: lesson
stable_key: git/investigation/lesson
course: git
section: investigation
section_title: Investigating History
section_position: 10
title: 'Lab: Detective Work in a Real History'
position: 4
estimated_minutes: 50
source:
  - Pro Git book, ch. 7.5 "Debugging with Git"
  - git-blame(1), git-log(1), git-bisect(1), git-show(1) manual pages
---

## Why this matters

`~/work/inventory` has two weeks of history from seven people: a reformat, a
moved function, a deleted flag, a changed value, a renamed file and a bug that
broke `check.sh`. Answer each question with the right tool and write the
answers into `~/work/answers.txt`, one `key=value` per line.

```bash
cd ~/work/inventory
git log --oneline
```

## Task 1: who set the tax rate?

Use `git blame -L` on line 1 of `tax.sh`. Write `rate_author=<name>`.

[[lab-task:1]]

A blame line shows the commit hash, then the author's name, the date and the
line number, then the line itself. Write the name exactly as blame prints it:

```bash
echo "rate_author=<name>" >> ~/work/answers.txt
```

## Task 2: see through the reformat

Plain blame on line 2 of `discount.sh` names the person who re-indented it. Use
`-w` and write `discount_author=<name>`.

[[lab-task:2]]

## Task 3: follow the moved code

Line 4 of `util.sh` was moved from `shipping.sh`. Use `git blame -C` on the
whole file and write `shipping_author=<name>`.

[[lab-task:3]]

## Task 4: when did the flag disappear?

Use `git log -S LEGACY_FLAG` and write `legacy_removed_in=<subject>` for the
commit that removed it.

[[lab-task:4]]

You should see two commits, newest first: the one that removed the flag and
the one that added it.

## Task 5: when did the value change?

Use `git log -G 'timeout='` and write `timeout_changed_in=<subject>` for the
commit that changed the value (not the one that created the file).

[[lab-task:5]]

## Task 6: before the rename

`pricing.sh` used to be `price.sh`. Use `git log --follow` and write
`pricing_origin=<subject of the creating commit>`.

[[lab-task:6]]

## Task 7: find the breaking commit

`check.sh` passes at tag `v1.0` but fails on `main`. Run an automatic bisect,
save the culprit's full hash in `~/work/culprit.txt`, then reset.

```bash
git bisect start HEAD v1.0
git bisect run sh check.sh
git rev-parse refs/bisect/bad > ~/work/culprit.txt
git bisect reset
```

[[lab-task:7]]

Expected: a line ending in `is the first bad commit`, followed by that commit's
details.

## Task 8: inspect the culprit

Use `git show` to read the culprit and write `culprit_email=<author email>`.

[[lab-task:8]]

## Remember

| Question | Tool |
|---|---|
| Who last changed this line? | `git blame -L` (+ `-w`, `-C`) |
| When was this text added/removed? | `git log -S` |
| When did this line change? | `git log -G` |
| History before a rename? | `git log --follow` |
| Which commit broke it? | `git bisect run` |
