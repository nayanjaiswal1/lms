---
kind: lesson
id_key: 100-days/day-18/lesson
course: 100-days-of-devops
section: day-18-branching-strategies
section_title: "Day 18: Branching strategies on a remote"
section_position: 21
title: "Day 18: Feature, release and main branches"
position: 0
estimated_minutes: 60
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-linux:24.04
  max_duration: 60
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-18
    mkdir -p "$D"
    git config --global user.name "Dev Student"
    git config --global user.email "student@mindforge.dev"
    git config --global init.defaultBranch main
    if [ ! -e "$D/.seeded" ]; then
      rm -rf "$D/origin.git" "$D/seed" "$D/shop"
      git init -q --bare -b main "$D/origin.git"
      git init -q -b main "$D/seed"
      cd "$D/seed"
      n=0
      commit() { # message: fixed identity and dates so hashes are reproducible
        n=$((n+1))
        export GIT_AUTHOR_NAME="Seed Bot" GIT_AUTHOR_EMAIL="seed@example.com"
        export GIT_COMMITTER_NAME="Seed Bot" GIT_COMMITTER_EMAIL="seed@example.com"
        export GIT_AUTHOR_DATE="2024-03-08T09:0$n:00+0000" GIT_COMMITTER_DATE="2024-03-08T09:0$n:00+0000"
        git add -A
        git commit -q -m "$1"
      }
      printf '1.1.0\n' > VERSION
      printf 'shop: open\n' > shop.txt
      commit "Initial shop"
      printf 'catalog: 3 items\n' > catalog.txt;  commit "Add catalog"
      git remote add origin "$D/origin.git"
      git push -q origin main
      git switch -q -c develop
      printf 'search: enabled\n' > search.txt;    commit "Add search"
      git push -q origin develop
      cd "$D"
      rm -rf "$D/seed"
      git clone -q "$D/origin.git" "$D/shop"
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: feature-branch
    title: Publish a feature branch
    points: 25
    is_stateful: true
    description: |
      `/home/labuser/work/day-18/shop` is a clone of the bare remote `origin.git` (next to it). The team integrates work on `develop`. Create a branch `feature/cart` **starting from `develop`**, add a file `cart.txt` in one commit, and push the branch to `origin` so your local branch **tracks** `origin/feature/cart`.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-18
      o() { git -C "$D/origin.git" "$@"; }
      s=$(o log develop --format=%H --grep='^Add search$' -1)
      [ -n "$s" ] || exit 1
      o rev-parse -q --verify refs/heads/feature/cart >/dev/null || exit 1
      o merge-base --is-ancestor "$s" refs/heads/feature/cart || exit 1
      o diff --name-only "$s" refs/heads/feature/cart | grep -qx cart.txt || exit 1
      c="git -C $D/shop config --local --get"
      [ "$($c branch.feature/cart.remote)" = origin ] || exit 1
      [ "$($c branch.feature/cart.merge)" = refs/heads/feature/cart ] || exit 1
      [ "$(git -C $D/shop rev-parse refs/heads/feature/cart)" = "$(o rev-parse refs/heads/feature/cart)" ]
    hint_context: |
      Hint 1: `git branch -r` lists remote branches. A new branch can be created from any start point, such as a remote-tracking branch.
      Hint 2: `git switch -c feature/cart origin/develop`, commit, then push with the flag that records the upstream.
      Hint 3: `cd shop; git switch -c feature/cart origin/develop; echo "cart: empty" > cart.txt; git add cart.txt; git commit -m "Add cart"; git push -u origin feature/cart`.
    explanation_context: 'Branching from `develop` means your work starts from what the team already integrated. `git push -u` stores `branch.<name>.remote` and `branch.<name>.merge` in `.git/config`, which is what lets plain `git push`, `git pull` and `git status` ("ahead by 1") work. The check reads the bare remote directly, so only what actually arrived there counts.'
    solution_script: |
      cd /home/labuser/work/day-18/shop
      git fetch -q origin
      if ! git rev-parse -q --verify refs/heads/feature/cart >/dev/null; then
        git switch -q -c feature/cart origin/develop
        echo "cart: empty" > cart.txt
        git add cart.txt
        git commit -q -m "Add cart"
      fi
      git switch -q feature/cart
      git push -q -f -u origin feature/cart
  - id_key: merge-and-clean
    title: Merge the feature and clean up
    points: 25
    is_stateful: true
    description: |
      The cart is reviewed. Merge `feature/cart` into `develop` with a real **merge commit** (two parents, first parent the previous `develop` tip) and push `develop`. Then delete the feature branch both on `origin` and locally, so neither `feature/cart` nor `origin/feature/cart` is left.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-18
      o() { git -C "$D/origin.git" "$@"; }
      l() { git -C "$D/shop" "$@"; }
      [ "$(o rev-list --parents -1 refs/heads/develop | wc -w)" = 3 ] || exit 1
      [ "$(o log -1 --format=%s refs/heads/develop^1)" = "Add search" ] || exit 1
      o cat-file -e refs/heads/develop:cart.txt || exit 1
      ! o rev-parse -q --verify refs/heads/feature/cart >/dev/null || exit 1
      ! l rev-parse -q --verify refs/heads/feature/cart >/dev/null || exit 1
      ! l rev-parse -q --verify refs/remotes/origin/feature/cart >/dev/null
    hint_context: |
      Hint 1: `--no-ff` forces a merge commit even when a fast-forward is possible. Deleting a branch on the server is a push, not a branch command.
      Hint 2: `git switch develop; git merge --no-ff feature/cart -m "..."; git push origin develop`, then `git push origin --delete feature/cart` and `git branch -d feature/cart`.
      Hint 3: `git switch develop; git merge --no-ff -m "Merge feature/cart" feature/cart; git push origin develop; git push origin --delete feature/cart; git branch -d feature/cart`.
    explanation_context: 'A merge commit records that a feature was integrated as a unit, so `git log --first-parent develop` reads like a list of finished features. Merged branches are noise, so delete them locally (`git branch -d`) and on the server (`git push origin --delete`); `git fetch --prune` removes stale remote-tracking refs on other clones. The check inspects the bare remote and your clone separately.'
    solution_script: |
      cd /home/labuser/work/day-18/shop
      git fetch -q --prune origin
      git switch -q develop 2>/dev/null || git switch -q -c develop origin/develop
      git reset -q --hard origin/develop
      if ! git show origin/develop:cart.txt >/dev/null 2>&1; then
        git merge -q --no-ff -m "Merge feature/cart into develop" feature/cart
        git push -q origin develop
      fi
      git push -q origin --delete feature/cart 2>/dev/null || true
      git branch -D feature/cart 2>/dev/null || true
      git fetch -q --prune origin
  - id_key: release-branch
    title: Cut a release branch
    points: 25
    is_stateful: true
    description: |
      Version 1.2.0 is ready to stabilise. Create `release/1.2` from the current `develop`, change the `VERSION` file to `1.2.0` in a commit on that branch, and push the branch to `origin`. `main` must stay untouched for now.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-18
      o() { git -C "$D/origin.git" "$@"; }
      r=refs/heads/release/1.2
      o rev-parse -q --verify $r >/dev/null || exit 1
      o merge-base --is-ancestor refs/heads/develop $r || exit 1
      [ "$(o rev-parse $r)" != "$(o rev-parse refs/heads/develop)" ] || exit 1
      [ "$(o show $r:VERSION)" = 1.2.0 ] || exit 1
      o cat-file -e $r:cart.txt || exit 1
      ! o merge-base --is-ancestor $r refs/heads/main
    hint_context: |
      Hint 1: base the new branch on `develop`, not on `main`. Use `git fetch` first so your `develop` is current.
      Hint 2: `git switch -c release/1.2 develop`, edit `VERSION`, commit, `git push -u origin release/1.2`.
      Hint 3: `git switch develop; git switch -c release/1.2; echo 1.2.0 > VERSION; git commit -am "Bump version to 1.2.0"; git push -u origin release/1.2`.
    explanation_context: 'A release branch freezes a version while `develop` keeps moving: only fixes and the version bump go onto it. Because it starts at `develop`, it contains every merged feature, including the cart. The check requires develop as an ancestor of the release tip, the version bump on the tip, and `main` not yet containing it.'
    solution_script: |
      cd /home/labuser/work/day-18/shop
      git fetch -q --prune origin
      git switch -q develop 2>/dev/null || git switch -q -c develop origin/develop
      git reset -q --hard origin/develop
      if git rev-parse -q --verify refs/heads/release/1.2 >/dev/null; then
        git switch -q release/1.2
      else
        git switch -q -c release/1.2 develop
      fi
      if [ "$(cat VERSION)" != 1.2.0 ]; then
        echo 1.2.0 > VERSION
        git commit -q -am "Bump version to 1.2.0"
      fi
      git push -q -f -u origin release/1.2
  - id_key: ship-release
    title: Ship it to main and back-merge
    points: 35
    is_stateful: true
    description: |
      Release day. On `origin`, `main` must get a **merge commit** (first parent: the old `main`, second parent: the tip of `release/1.2`) and carry an **annotated tag** `v1.2.0` on that merge commit. Then merge the release branch back into `develop` so no release change is lost. Push `main`, the tag and `develop`. Keep `release/1.2` as it is.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-18
      o() { git -C "$D/origin.git" "$@"; }
      m=$(o rev-parse refs/heads/main)
      rel=$(o rev-parse refs/heads/release/1.2) || exit 1
      [ "$(o rev-list --parents -1 "$m" | wc -w)" = 3 ] || exit 1
      [ "$(o rev-parse "$m^2")" = "$rel" ] || exit 1
      [ "$(o log -1 --format=%s "$m^1")" = "Add catalog" ] || exit 1
      [ "$(o cat-file -t refs/tags/v1.2.0 2>/dev/null)" = tag ] || exit 1
      [ "$(o rev-parse 'refs/tags/v1.2.0^{commit}')" = "$m" ] || exit 1
      o merge-base --is-ancestor "$rel" refs/heads/develop
    hint_context: |
      Hint 1: three pushes are needed: `main`, the tag, and `develop`. Start from an up-to-date local `main` (`git fetch`).
      Hint 2: `git switch main; git merge --no-ff release/1.2; git tag -a v1.2.0 -m ...; git push origin main v1.2.0`, then do the same merge on `develop`.
      Hint 3: `git switch main; git merge --no-ff -m "Release 1.2.0" release/1.2; git tag -a v1.2.0 -m "Release 1.2.0"; git push origin main v1.2.0; git switch develop; git merge --no-ff -m "Back-merge release 1.2" release/1.2; git push origin develop`.
    explanation_context: 'In a release-branch workflow `main` only ever receives finished releases, each as a merge commit with a version tag, so `git describe` on `main` always names the shipped version. The back-merge matters: fixes made on the release branch (including the version bump) would otherwise vanish from the next release. The check reads the bare remote, so unpushed local work does not count.'
    solution_script: |
      cd /home/labuser/work/day-18/shop
      git fetch -q --prune origin
      git switch -q main
      git reset -q --hard origin/main
      git merge -q --no-ff -m "Release 1.2.0" origin/release/1.2
      git tag -f -a v1.2.0 -m "Release 1.2.0" main
      git push -q origin main
      git push -q -f origin refs/tags/v1.2.0
      git switch -q develop 2>/dev/null || git switch -q -c develop origin/develop
      git reset -q --hard origin/develop
      git merge -q --no-ff -m "Back-merge release 1.2" origin/release/1.2
      git push -q origin develop
---

Branching strategy is a team agreement about which branches exist, what each one means, and how work moves between them. Today you play every role against a bare remote (`origin.git`, a server-side repository with no working tree) on your own machine: the same commands you would use against a hosted server.

## Three common strategies

| Strategy | Branches | Fits |
|---|---|---|
| Trunk-based | everyone commits small changes to `main` (short branches under a day), unfinished work behind feature flags | CI/CD, deploys many times a day |
| GitHub flow | `main` is always deployable; every change is a short-lived branch merged by review | web apps, SaaS |
| Git flow | `main` (releases), `develop` (integration), `feature/*`, `release/*`, `hotfix/*` | versioned products, scheduled releases |

Pick the lightest one that fits how you ship. Whichever you choose, agree on naming (`feature/cart`, `fix/login-timeout`, `release/1.2`) and protect `main` so nothing lands without review.

## Working with a remote

A bare repository is just the object database. You never edit in it; you clone from it and push to it.

```bash
git clone ../origin.git shop        # origin is recorded automatically
git branch -r                       # remote-tracking branches: origin/main, origin/develop
git switch -c feature/cart origin/develop
git push -u origin feature/cart     # publish and set upstream
git branch -vv                      # each branch, its upstream, ahead/behind counts
git remote show origin              # what the server has and how it relates to you
```

`origin/NAME` is your last known copy of the server's branch; it only moves on `fetch`, `pull` or `push`.

[[lab-task:1]]

## Integrate and clean up

Merge with `--no-ff` when the feature should stay visible as a unit; fast-forward or squash when you prefer a flat history. After merging, delete the branch:

```bash
git switch develop
git merge --no-ff feature/cart -m "Merge feature/cart"
git push origin develop
git push origin --delete feature/cart    # remove it on the server
git branch -d feature/cart               # remove it locally (-d refuses unmerged work)
git fetch --prune                        # drop remote-tracking refs for branches deleted elsewhere
git log --first-parent --oneline develop # one line per integrated feature
```

[[lab-task:2]]

## Release branches

When `develop` has the features for a version, branch `release/X.Y` off it. From then on only stabilising fixes and the version bump go there, while new features keep landing on `develop` for the next release.

```bash
git switch -c release/1.2 develop
echo 1.2.0 > VERSION && git commit -am "Bump version to 1.2.0"
git push -u origin release/1.2
```

[[lab-task:3]]

## Shipping and hotfixes

Shipping merges the release into `main`, tags it (day 16), and **back-merges** into `develop` so release-time fixes are not lost. An urgent production bug follows the same shape with a `hotfix/1.2.1` branch cut from the `v1.2.0` tag (`git switch -c hotfix/1.2.1 v1.2.0`), merged into both `main` and `develop`.

```bash
git switch main
git merge --no-ff release/1.2
git tag -a v1.2.0 -m "Release 1.2.0"
git push origin main v1.2.0
git switch develop && git merge --no-ff release/1.2 && git push origin develop
```

[[lab-task:4]]

## Check yourself

```knowledge-check
{ "questions": [
  { "id": "d18-q1", "type": "mcq",
    "prompt": "A small team deploys a web app to production several times a day and never maintains old versions. Which strategy fits best?",
    "options": [
      {"id": "a", "text": "GitHub flow or trunk-based: short-lived branches into an always-deployable main"},
      {"id": "b", "text": "Git flow with long-lived release branches"},
      {"id": "c", "text": "One branch per developer, merged monthly"},
      {"id": "d", "text": "No branches; everyone edits the server directly"}
    ],
    "correct": "a",
    "explanation": "Release branches pay off when you support several versions or ship on a schedule. Continuous deployment is simpler and safer with small, short-lived changes into main." },
  { "id": "d18-q2", "type": "mcq",
    "prompt": "`git branch -vv` shows `feature/x abc123 [origin/feature/x: gone] Add x`. What does it mean?",
    "options": [
      {"id": "a", "text": "The remote branch was deleted; your local branch remains and can be removed if merged"},
      {"id": "b", "text": "Your local branch was deleted"},
      {"id": "c", "text": "The commit abc123 was lost"},
      {"id": "d", "text": "The remote is unreachable"}
    ],
    "correct": "a",
    "explanation": "After a fetch --prune, git marks upstreams that no longer exist as gone. The local branch and its commits are untouched." }
] }
```
