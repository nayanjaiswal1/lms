---
kind: lesson
id_key: 100-days/day-13/lesson
course: 100-days-of-devops
section: day-13-merge-rebase
section_title: "Day 13: Merge vs rebase"
section_position: 15
title: "Day 13: Bring branches back together"
position: 0
estimated_minutes: 55
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-linux:24.04
  max_duration: 55
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-13
    mkdir -p "$D"
    git config --global user.name "Dev Student"
    git config --global user.email "student@mindforge.dev"
    git config --global init.defaultBranch main
    if [ ! -e "$D/.seeded" ]; then
      rm -rf "$D/site"
      git init -q -b main "$D/site"
      cd "$D/site"
      n=0
      commit() { # message: fixed identity and dates so hashes are reproducible
        n=$((n+1))
        export GIT_AUTHOR_NAME="Seed Bot" GIT_AUTHOR_EMAIL="seed@example.com"
        export GIT_COMMITTER_NAME="Seed Bot" GIT_COMMITTER_EMAIL="seed@example.com"
        export GIT_AUTHOR_DATE="2024-03-03T09:0$n:00+0000" GIT_COMMITTER_DATE="2024-03-03T09:0$n:00+0000"
        git add -A
        git commit -q -m "$1"
      }
      echo "<h1>Home</h1>" > index.html;      commit "Add index"
      echo "body { margin: 0 }" > style.css;  commit "Add styles"
      git switch -q -c feature/ff
      echo "<h1>About</h1>" > about.html;     commit "Add about page"
      echo "<footer></footer>" > footer.html; commit "Add footer"
      git switch -q main
      git switch -q -c feature/a
      echo "<h1>Contact</h1>" > contact.html; commit "Add contact page"
      git switch -q main
      git switch -q -c feature/b
      echo "<h1>Blog</h1>" > blog.html;       commit "Add blog"
      echo "<rss></rss>" > rss.xml;           commit "Add RSS feed"
      git switch -q main
      git switch -q -c feature/c
      echo "query box" > search.txt;          commit "wip search 1"
      echo "results list" >> search.txt;      commit "wip search 2"
      echo "pagination" >> search.txt;        commit "wip search 3"
      git switch -q main
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: fast-forward
    title: Fast-forward merge
    points: 20
    is_stateful: true
    description: |
      In `/home/labuser/work/day-13/site`, merge `feature/ff` into `main` as a **fast-forward**: no merge commit may be created, and `main` must end up with the two `feature/ff` commits directly on its line of history.
    verification_script: |
      #!/bin/bash
      R=/home/labuser/work/day-13/site
      g() { git -C "$R" "$@"; }
      [ "$(g rev-parse refs/heads/feature/ff 2>/dev/null)" = 1f69cf280064cdfd0a5d68bafd607766eb0375be ] || exit 1
      g rev-list --first-parent refs/heads/main | grep -qx 1f69cf280064cdfd0a5d68bafd607766eb0375be || exit 1
      g rev-list --first-parent refs/heads/main | grep -qx 55d8f73d7e41a6fe418357cb8379ed802c6097b7 || exit 1
      [ "$(g rev-list --count 55d8f73d7e41a6fe418357cb8379ed802c6097b7..1f69cf280064cdfd0a5d68bafd607766eb0375be)" = 2 ] || exit 1
      [ -z "$(g rev-list --merges 55d8f73d7e41a6fe418357cb8379ed802c6097b7..1f69cf280064cdfd0a5d68bafd607766eb0375be)" ]
    hint_context: |
      Hint 1: be on the branch you want to update (`main`) and merge the other one in. A fast-forward is possible only when main has not moved since the branch started.
      Hint 2: `git switch main`, then `git merge feature/ff`. Add `--ff-only` to refuse anything but a fast-forward.
      Hint 3: `cd site; git switch main; git merge --ff-only feature/ff`.
    explanation_context: 'When the target branch is an ancestor of the branch being merged, git just moves the label forward: no new commit, history stays a straight line. `--ff-only` makes that an explicit requirement, and `--no-ff` forces a merge commit even then. The check requires the feature commits on main''s first-parent line, which a merge commit would not give.'
    solution_script: |
      cd /home/labuser/work/day-13/site
      git switch -q main
      git reset -q --hard 55d8f73d7e41a6fe418357cb8379ed802c6097b7
      git merge -q --ff-only feature/ff
  - id_key: merge-commit
    title: Merge with a merge commit
    points: 25
    is_stateful: true
    description: |
      `feature/a` branched from an older `main`, so `main` has moved on and a fast-forward is impossible. Merge `feature/a` into `main` creating a **merge commit** that has `feature/a` as its second parent.
    verification_script: |
      #!/bin/bash
      R=/home/labuser/work/day-13/site
      g() { git -C "$R" "$@"; }
      [ "$(g rev-parse refs/heads/feature/a 2>/dev/null)" = da353df167298ed16ac8626abf03d7f3c501b491 ] || exit 1
      for m in $(g rev-list --first-parent --merges refs/heads/main); do
        [ "$(g rev-parse "$m^2")" = da353df167298ed16ac8626abf03d7f3c501b491 ] || continue
        g merge-base --is-ancestor 1f69cf280064cdfd0a5d68bafd607766eb0375be "$m^1" || continue
        g cat-file -e "$m:contact.html" && g cat-file -e "$m:about.html" && exit 0
      done
      exit 1
    hint_context: |
      Hint 1: with both branches having new commits, git must create a commit that joins them. Be on `main` first.
      Hint 2: `git merge feature/a` creates the merge commit (and opens an editor for the message unless you pass `-m`).
      Hint 3: `git switch main; git merge --no-ff -m "Merge feature/a" feature/a`.
    explanation_context: 'A merge commit has two parents and ties both histories together, so the graph shows the branch existed. It keeps every original commit untouched, which makes it safe for shared branches. `--no-ff` forces one even when a fast-forward would work, so each feature leaves a visible bubble in `git log --graph`.'
    solution_script: |
      cd /home/labuser/work/day-13/site
      git switch -q main
      git reset -q --hard 1f69cf280064cdfd0a5d68bafd607766eb0375be
      git merge -q --no-ff -m "Merge feature/a" feature/a
  - id_key: rebase-branch
    title: Rebase onto the latest main
    points: 30
    is_stateful: true
    description: |
      `feature/b` still starts from the old `main`. **Rebase** it onto the current `main` so its two commits (`Add blog`, `Add RSS feed`) sit on top of everything `main` has now, with no merge commit in the branch. `main` itself must not change.
    verification_script: |
      #!/bin/bash
      R=/home/labuser/work/day-13/site
      g() { git -C "$R" "$@"; }
      b=$(g rev-parse refs/heads/feature/b 2>/dev/null) || exit 1
      [ "$b" != 0bcb772e7d0f2682d046188a7711fcaacfa85f68 ] || exit 1
      [ "$(g rev-list --count refs/heads/main..refs/heads/feature/b)" = 2 ] || exit 1
      [ -z "$(g rev-list --merges refs/heads/main..refs/heads/feature/b)" ] || exit 1
      [ "$(g merge-base refs/heads/main refs/heads/feature/b)" = "$(g rev-parse "$b~2")" ] || exit 1
      [ "$(g log -2 --format=%s "$b" | tr '\n' '|')" = "Add RSS feed|Add blog|" ] || exit 1
      g cat-file -e "$b:blog.html" && g cat-file -e "$b:rss.xml" || exit 1
      g cat-file -e "$b:contact.html" && g cat-file -e "$b:about.html"
    hint_context: |
      Hint 1: rebasing replays your branch's commits one by one on top of another base. You run it while the branch you want to move is checked out.
      Hint 2: `git switch feature/b` then `git rebase main`.
      Hint 3: `git switch feature/b; git rebase main`. Afterwards `git log --oneline --graph --all` shows a straight line.
    explanation_context: 'Rebase copies each commit onto a new base, so the copies get new hashes and the branch looks as if it had started from today''s main. History stays linear and easy to read, but the old commits are replaced. That is why the golden rule is: never rebase commits others already have (a pushed shared branch). The check confirms the hashes changed and no merge commit was involved.'
    solution_script: |
      cd /home/labuser/work/day-13/site
      git rebase --abort 2>/dev/null || true
      git switch -q feature/b
      git reset -q --hard 0bcb772e7d0f2682d046188a7711fcaacfa85f68
      git rebase -q main
  - id_key: squash-merge
    title: Squash a noisy branch
    points: 25
    is_stateful: true
    description: |
      `feature/c` has three `wip search` commits. Bring its work into `main` as a **single normal commit** with the message `Add search`: the commit must have one parent (not a merge), contain the final `search.txt`, and `feature/c` itself must stay as it is.
    verification_script: |
      #!/bin/bash
      R=/home/labuser/work/day-13/site
      g() { git -C "$R" "$@"; }
      [ "$(g rev-parse refs/heads/feature/c 2>/dev/null)" = 2c2ab0d9ce5e322526074d20d46eb06edea10004 ] || exit 1
      [ "$(g log -1 --format=%s refs/heads/main)" = "Add search" ] || exit 1
      [ "$(g rev-list --parents -1 refs/heads/main | wc -w)" = 2 ] || exit 1
      ! g merge-base --is-ancestor 2c2ab0d9ce5e322526074d20d46eb06edea10004 refs/heads/main || exit 1
      [ "$(g show refs/heads/main:search.txt)" = "$(g show 2c2ab0d9ce5e322526074d20d46eb06edea10004:search.txt)" ] || exit 1
      [ "$(g rev-list --parents -1 refs/heads/main~1 | wc -w)" = 3 ]
    hint_context: |
      Hint 1: there is a merge mode that applies all the branch's changes to your index without recording a merge; you then commit yourself.
      Hint 2: `git merge --squash BRANCH` followed by `git commit`.
      Hint 3: `git switch main; git merge --squash feature/c; git commit -m "Add search"`.
    explanation_context: 'A squash merge folds a branch into one commit on the target and records no link to the branch, so `feature/c` stays "unmerged" as far as git knows (`git branch -d` will complain; delete with `-D` after you are sure). Teams use it to keep `main` readable when feature branches hold WIP commits. The check proves the commit is single-parent and that the branch tip is not an ancestor of main.'
    solution_script: |
      cd /home/labuser/work/day-13/site
      git merge --abort 2>/dev/null || true
      git switch -q main
      git reset -q --hard "$(git log --first-parent --merges --format=%H --grep='feature/a' -1)"
      git merge -q --squash feature/c
      git commit -q -m "Add search"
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
