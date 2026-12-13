---
kind: lesson
stable_key: 100-days/revision-4/lesson
course: 100-days-of-devops
section: revision-4
section_title: 'Revision & Test 4: days 16 to 20'
section_position: 24
section_group: 'Block 2: Git (days 11 to 20)'
title: 'Revision 4: Tags, hooks, branching, patches, bisect and history surgery (days 16 to 20)'
estimated_minutes: 15
source:
  - original
---

Five days of git workflow in one page. Skim the recap, redo any lab you found slow, then take the test.

## Day 16: Tags and versions

- Lightweight tag = a name; annotated tag (`-a -m`) = an object with tagger, date and message. Use annotated tags for releases. `v1.0.1^{commit}` peels a tag to its commit.
- `-f` replaces a tag, `-d` deletes it; published tags should be treated as immutable. A plain `git push` does not send tags: name them, use `--tags` or `--follow-tags`.
- SemVer: breaking = MAJOR, feature = MINOR, fix = PATCH; compare numerically (`1.10.0 > 1.9.0`); pre-releases sort before the release. Bump the version file, commit, then tag that commit. `git describe` maps a commit back to the nearest tag.

## Day 17: Hooks

- A hook is an executable file in `.git/hooks/` named after the event; a non-zero exit aborts the operation. A missing execute bit means it is silently ignored.
- `pre-commit` inspects `git diff --cached`; `commit-msg` gets the message file as `$1`. `--no-verify` skips both.
- `.git/hooks` is never cloned. Share hooks with a tracked folder plus `git config core.hooksPath`. Client hooks are a convenience; enforcement belongs in CI or server hooks (`pre-receive`).

## Day 18: Branching strategies

- Trunk-based and GitHub flow suit continuous delivery; Git flow (`develop`, `release/*`, `hotfix/*`) suits versioned products.
- `git push -u` records the upstream; `git branch -vv` shows ahead/behind and `gone` upstreams; delete merged branches locally and with `git push origin --delete`; `git fetch --prune` cleans stale tracking refs.
- Release flow: branch from `develop`, bump the version, merge into `main` with `--no-ff`, tag, and back-merge into `develop`. Hotfixes branch from the release tag.

## Day 19: Pull requests without a host

- `format-patch` turns commits into mail files (`[PATCH n/m]`; resend as `-v2` after review); `am` applies them with the original author, `apply` only changes files; `--signoff` adds your trailer.
- `request-pull` summarises a branch on a public URL, which must already contain your tip. `git pull --no-ff URL BRANCH` merges a contributor's work and links his commits.

## Day 20: Bisect and history surgery

- `bisect` binary-searches history; `bisect run` automates it with exit codes 0 good, 1 to 127 bad, 125 skip. Save `bisect log`, then `bisect reset`.
- `revert` adds an inverse commit and is the only safe undo for shared history. `rebase -i` (`pick`, `reword`, `squash`, `fixup`, `drop`) tidies private commits; `GIT_SEQUENCE_EDITOR` scripts it.
- `filter-branch` (or `filter-repo`) rewrites all commits; remove backup refs, expire the reflog and prune to really delete data. A pushed secret must be rotated, because rewriting cannot unpublish it.
