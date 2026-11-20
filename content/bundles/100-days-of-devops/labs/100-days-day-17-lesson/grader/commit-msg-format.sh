#!/bin/bash
R=/home/labuser/work/day-17/svc
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
cp -a "$R" "$T/c"; cd "$T/c" || exit 1
[ -x .git/hooks/commit-msg ] || exit 1
G="git -c user.name=v -c user.email=v@example.com -c core.hooksPath=$T/c/.git/hooks"
for m in "feat: add login" "fix(api): handle nil" "docs: update readme" "chore: bump deps"; do
  $G commit -q --allow-empty -m "$m" >/dev/null 2>&1 || exit 1
done
for m in "update stuff" "feat add login" "feat:nospace" "wip: later" "feat: " "Fix: caps"; do
  if $G commit -q --allow-empty -m "$m" >/dev/null 2>&1; then exit 1; fi
done
