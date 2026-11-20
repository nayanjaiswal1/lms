#!/bin/bash
R=/home/labuser/work/day-17/svc
g() { git -C "$R" "$@"; }
[ "$(g config --local --get core.hooksPath)" = .githooks ] || exit 1
for h in pre-commit commit-msg; do
  [ "$(g ls-tree HEAD ".githooks/$h" | cut -d' ' -f1)" = 100755 ] || exit 1
done
[ -z "$(g status --porcelain)" ] || exit 1
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
git clone -q "$R" "$T/c" >/dev/null 2>&1 || exit 1
cd "$T/c" || exit 1
G="git -c user.name=v -c user.email=v@example.com -c core.hooksPath=.githooks"
echo 'x=1 # DEBUG_TRACE' > new.sh; git add new.sh
if $G commit -q -m "feat: bad" >/dev/null 2>&1; then exit 1; fi
git reset -q; rm -f new.sh
if $G commit -q --allow-empty -m "update stuff" >/dev/null 2>&1; then exit 1; fi
$G commit -q --allow-empty -m "fix(ci): ok" >/dev/null 2>&1
