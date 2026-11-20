#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-14
mkdir -p "$D"
git config --global user.name "Dev Student"
git config --global user.email "student@mindforge.dev"
git config --global init.defaultBranch main
if [ ! -e "$D/.seeded" ]; then
  rm -rf "$D/config"
  git init -q -b main "$D/config"
  cd "$D/config"
  n=0
  commit() { # message: fixed identity and dates so hashes are reproducible
    n=$((n+1))
    export GIT_AUTHOR_NAME="Seed Bot" GIT_AUTHOR_EMAIL="seed@example.com"
    export GIT_COMMITTER_NAME="Seed Bot" GIT_COMMITTER_EMAIL="seed@example.com"
    export GIT_AUTHOR_DATE="2024-03-04T09:0$n:00+0000" GIT_COMMITTER_DATE="2024-03-04T09:0$n:00+0000"
    git add -A
    git commit -q -m "$1"
  }
  printf 'timeout=30\nlog=info\ncache=on\nretries=1\n' > app.conf
  printf 'http=80\nadmin=9000\n' > ports.conf
  printf 'libfoo=1.0\nlibbar=2.0\n' > deps.lock
  printf '# Config\n' > README.md
  commit "Initial config"
  git branch feature/timeout
  git branch feature/ports
  git branch feature/lock
  printf 'timeout=60\nlog=info\ncache=on\nretries=5\n' > app.conf; commit "Tune app config"
  printf 'http=8080\nadmin=9000\n' > ports.conf;                   commit "Move http port"
  printf 'libfoo=1.1\nlibbar=2.0\n' > deps.lock;                   commit "Bump libfoo"
  printf '# Config\n\nDependencies are pinned in deps.lock.\n' > README.md; commit "Document deps"
  git switch -q feature/timeout
  printf 'timeout=45\nlog=info\ncache=on\nretries=1\n' > app.conf; commit "Set timeout 45"
  git switch -q feature/ports
  printf 'http=80\nhttps=8443\nadmin=9000\n' > ports.conf;         commit "Add https listener"
  printf 'http: plain, https: TLS, admin: internal\n' > ports.md; commit "Document ports"
  git switch -q feature/lock
  printf 'libfoo=1.2\nlibbar=2.1\n' > deps.lock;                   commit "Regenerate lock"
  git switch -q main
  touch "$D/.seeded"
fi
