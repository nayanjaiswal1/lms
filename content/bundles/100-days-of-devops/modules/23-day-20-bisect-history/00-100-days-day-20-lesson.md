---
kind: lesson
stable_key: 100-days/day-20/lesson
course: 100-days-of-devops
section: day-20-bisect-history
section_title: 'Day 20: Bisect and history surgery'
section_position: 23
section_group: 'Block 2: Git (days 11 to 20)'
title: 'Day 20: Find the bad commit, then rewrite history safely'
estimated_minutes: 65
source:
  - original
---

Two skills separate calm engineers from panicked ones: finding which commit broke things without reading a hundred diffs, and fixing history without making it worse. Today you find a bug by binary search, undo it safely, tidy a private branch, and scrub a leaked secret.

## Find the culprit: git bisect

You know the code worked at an old commit and is broken now. `git bisect` checks out the commit halfway between, you say good or bad, and it halves the range again until one commit is left.

```bash
git bisect start
git bisect bad main                 # a commit where the bug exists
git bisect good v1.0.0              # a commit where it did not
# git checks out the middle; test it, then answer:
git bisect good      # or: git bisect bad  /  git bisect skip
git bisect log > bisect.log         # the record of your answers
git bisect reset                    # leave bisect, back on your branch
```

Automate it with a script. The exit code decides: `0` good, `1` to `127` bad (except `125`, which means "cannot test this commit, skip it").

```bash
git bisect run ./test.sh            # runs at every step until done
git bisect run sh -c 'make && ./check'
```

Keep the test script outside the repository (or committed in all commits) so every checkout can run it. Bisect works best with small, buildable commits, which is one more reason for the habits from days 11 and 12.

[[lab-task:1]]

## Undo without rewriting: git revert

On a shared branch you never remove the bad commit; you add a commit that cancels it.

```bash
git revert f85c5b2            # new commit "Revert ..." with "This reverts commit <hash>"
git revert --no-edit f85c5b2  # keep the default message
git revert -m 1 MERGE_HASH    # revert a merge commit: keep the first parent's side
git revert --abort            # if it conflicts and you change your mind
```

Revert is safe because it only adds history. Reset (day 15) and everything below is for commits that exist only on your machine.

[[lab-task:2]]

## Rewrite your own branch: rebase -i

Before opening a pull request, turn work-in-progress commits into a clean story. `git rebase -i BASE` shows a todo list, oldest first:

```
pick   1a2b3c4 Add power function
pick   5d6e7f8 wip
pick   9a8b7c6 fix typo in power
```

| Word | Effect |
|---|---|
| `pick` | keep as is |
| `reword` | keep, edit the message |
| `squash` | meld into the previous commit, combine messages |
| `fixup` | meld into the previous commit, drop this message |
| `edit` | stop here to amend or split |
| `drop` | delete the commit |

You can reorder lines to reorder commits. Two shortcuts: `git commit --fixup=HASH` creates a `fixup!` commit that `git rebase -i --autosquash BASE` places and fixes up automatically; and `GIT_SEQUENCE_EDITOR` replaces the editor, so scripts can do the rebase:

```bash
GIT_SEQUENCE_EDITOR="sed -i '2s/^pick/fixup/'" git rebase -i main
git rebase --abort      # give up, nothing changed
git reflog              # your way back if it went wrong (day 15)
```

The golden rule: never rewrite commits other people have.

[[lab-task:3]]

## Rewrite everything: filter-branch

Sometimes a file must vanish from all history: a password, a huge binary, a license-incompatible dependency. `git filter-branch` rewrites every commit through a filter.

```bash
git filter-branch --index-filter 'git rm -q --cached --ignore-unmatch secrets.env' \
    --tag-name-filter cat -- --all
git for-each-ref --format='delete %(refname)' refs/original | git update-ref --stdin
git reflog expire --expire=now --all && git gc --prune=now
```

Every commit gets a new hash, so afterwards the repository is incompatible with all existing clones. The standard tool today is `git filter-repo` (a separate install, faster and safer); the idea is the same. If a secret was ever pushed, assume it is public: revoke and rotate it first, because rewriting history cannot unpublish it.

[[lab-task:4]]

## Check yourself

```knowledge-check
{ "questions": [
  { "id": "d20-q1", "type": "mcq",
    "prompt": "You pushed a commit containing a live API key to a public repository. What do you do first?",
    "options": [
      {"id": "a", "text": "Revoke and rotate the key, then clean the history"},
      {"id": "b", "text": "Force-push a commit that deletes the file"},
      {"id": "c", "text": "Wait to see whether anyone notices"},
      {"id": "d", "text": "Delete the local branch"}
    ],
    "correct": "a",
    "explanation": "Once pushed, assume the secret was copied. Only revoking it makes it harmless; history rewriting is tidying afterwards." },
  { "id": "d20-q2", "type": "mcq",
    "prompt": "Inside `git bisect run ./check.sh`, the script cannot build one particular commit. Which exit code tells bisect to skip it?",
    "options": [
      {"id": "a", "text": "125"},
      {"id": "b", "text": "0"},
      {"id": "c", "text": "1"},
      {"id": "d", "text": "255"}
    ],
    "correct": "a",
    "explanation": "0 means good, 1 to 127 means bad, with 125 reserved for skip. Codes above 127 abort the bisect." }
] }
```
