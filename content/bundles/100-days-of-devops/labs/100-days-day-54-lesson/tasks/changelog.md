Write `release/changelog.sh` (executable), run from inside a git repository: `release/changelog.sh VERSION [FROM_TAG]`. It prints the release notes for the commits in `FROM_TAG..HEAD` (when `FROM_TAG` is empty or missing: since the highest `v*` tag, or all commits without any tag) in this exact Markdown format:

```
## VERSION

### Breaking changes
- **scope:** description (abc1234)

### Features
- description (abc1234)

### Fixes
- description (abc1234)
```

- Sections appear in that order and **only when they have entries**; one blank line between blocks, nothing after the last entry.
- Breaking = subject with `!` before the colon (or a `BREAKING CHANGE:` line in the message); features = `feat`, fixes = `fix`. Every other type (docs, chore, refactor without `!`...) is left out. A breaking commit appears only under Breaking changes.
- An entry is the description after `type(scope)!: `; with a scope it is written `**scope:** description`. The suffix is the 7 character short hash. Entries are in commit order, oldest first.

Commit and push the script.
