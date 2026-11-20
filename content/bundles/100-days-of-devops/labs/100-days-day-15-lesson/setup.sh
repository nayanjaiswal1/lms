#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-15
mkdir -p "$D"
git config --global user.name "Dev Student"
git config --global user.email "student@mindforge.dev"
git config --global init.defaultBranch main
if [ ! -e "$D/.seeded" ]; then
  rm -rf "$D/vault"
  git init -q -b main "$D/vault"
  cd "$D/vault"
  n=0
  commit() { # message: fixed identity and dates so hashes are reproducible
    n=$((n+1))
    export GIT_AUTHOR_NAME="Seed Bot" GIT_AUTHOR_EMAIL="seed@example.com"
    export GIT_COMMITTER_NAME="Seed Bot" GIT_COMMITTER_EMAIL="seed@example.com"
    export GIT_AUTHOR_DATE="2024-03-05T09:0$n:00+0000" GIT_COMMITTER_DATE="2024-03-05T09:0$n:00+0000"
    git add -A
    git commit -q -m "$1"
  }
  printf 'print("vault")\n' > app.py
  printf '1.0.0\n' > VERSION
  commit "Initial vault"
  printf 'def retry(f):\n    return f()\n' >> app.py;                commit "retry skeleton"
  printf 'def retry(f, n=3):\n    return f()\n' > retry.py;         commit "fix retry loop"
  printf 'audit: enabled\n' > audit.log;                              commit "Add audit log"
  git reset -q --hard HEAD~1
  printf '# wip: caching\n' >> app.py
  printf 'scratch notes\n' > scratch.txt
  touch "$D/.seeded"
fi
