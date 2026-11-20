#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-12
mkdir -p "$D"
git config --global user.name "Dev Student"
git config --global user.email "student@mindforge.dev"
git config --global init.defaultBranch main
if [ ! -e "$D/.seeded" ]; then
  rm -rf "$D/app" "$D/origin.git"
  git init -q --bare -b main "$D/origin.git"
  git init -q -b main "$D/app"
  cd "$D/app"
  n=0
  commit() { # message: fixed identity and dates so hashes are reproducible
    n=$((n+1))
    export GIT_AUTHOR_NAME="Seed Bot" GIT_AUTHOR_EMAIL="seed@example.com"
    export GIT_COMMITTER_NAME="Seed Bot" GIT_COMMITTER_EMAIL="seed@example.com"
    export GIT_AUTHOR_DATE="2024-03-02T09:0$n:00+0000" GIT_COMMITTER_DATE="2024-03-02T09:0$n:00+0000"
    git add -A
    git commit -q -m "$1"
  }
  echo "app v1" > app.txt;          commit "Add app"
  echo "GET /health" > health.txt;  commit "Add health endpoint"
  git branch hotfix/typo
  echo "# App" > README.md;          commit "Add readme"
  git switch -q -c wip-tmp
  echo "search draft" > search.txt;  commit "Start search"
  git switch -q main
  git switch -q -c experiment/old
  echo "new parser" > parser.txt;    commit "Try new parser"
  git switch -q main
  git remote add origin "$D/origin.git"
  git push -q -u origin main
  touch "$D/.seeded"
fi
