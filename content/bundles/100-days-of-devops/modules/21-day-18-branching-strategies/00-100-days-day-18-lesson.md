---
kind: lesson
stable_key: 100-days/day-18/lesson
course: 100-days-of-devops
section: day-18-branching-strategies
section_title: 'Day 18: Branching strategies on a remote'
section_position: 21
section_group: 'Block 2: Git (days 11 to 20)'
title: 'Day 18: Feature, release and main branches'
estimated_minutes: 60
source:
  - original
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
