Write `release/next-version.sh` (executable), run from inside a git repository. It looks at the commits since the **highest** version tag (tags look like `v1.2.3`; pick by version order, `git tag --sort=-v:refname --list 'v[0-9]*'`) and prints the next version **without** the `v`:

- a commit whose subject has `!` before the colon (`feat!: ...`, `refactor(api)!: ...`) or whose message contains a line starting `BREAKING CHANGE:` makes it a **major** release;
- otherwise any `feat` commit (`feat: ...` or `feat(scope): ...`) makes it **minor**;
- otherwise any `fix` commit makes it **patch**;
- otherwise nothing is released: print nothing and exit with status 3.

Without any tag the base is `0.0.0`. A `!:` inside the *description* of a commit (not right after the type and scope) is not a breaking marker. Commit and push the script.
