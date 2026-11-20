#!/bin/bash
R=/home/labuser/work/day-17/svc
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
cp -a "$R" "$T/c"; cd "$T/c" || exit 1
[ -x .git/hooks/pre-commit ] || exit 1
G="git -c user.name=v -c user.email=v@example.com -c core.hooksPath=$T/c/.git/hooks"
echo 'x=1 # DEBUG_TRACE' > new.sh; git add new.sh
if $G commit -q -m "feat: bad" >/dev/null 2>&1; then exit 1; fi
[ -z "$(git log --format=%s --grep='^feat: bad$')" ] || exit 1
git reset -q; rm -f new.sh
echo 'echo done' >> legacy.sh; git add legacy.sh
$G commit -q -m "fix: legacy" >/dev/null 2>&1 || exit 1
echo more >> README.md; git add README.md
$G commit -q -m "docs: readme" >/dev/null 2>&1
