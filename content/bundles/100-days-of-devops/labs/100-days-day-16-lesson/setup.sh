#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-16
mkdir -p "$D"
git config --global user.name "Dev Student"
git config --global user.email "student@mindforge.dev"
git config --global init.defaultBranch main
if [ ! -e "$D/.seeded" ]; then
  rm -rf "$D/greeter"
  git init -q -b main "$D/greeter"
  cd "$D/greeter"
  n=0
  commit() { # message: fixed identity and dates so hashes are reproducible
    n=$((n+1))
    export GIT_AUTHOR_NAME="Seed Bot" GIT_AUTHOR_EMAIL="seed@example.com"
    export GIT_COMMITTER_NAME="Seed Bot" GIT_COMMITTER_EMAIL="seed@example.com"
    export GIT_AUTHOR_DATE="2024-03-06T09:0$n:00+0000" GIT_COMMITTER_DATE="2024-03-06T09:0$n:00+0000"
    git add -A
    git commit -q -m "$1"
  }
  printf '0.1.0\n' > VERSION
  printf '#!/bin/bash\necho "usage: greeter [--shout] COMMAND"\n' > greeter.sh
  commit "Initial greeter"
  printf 'greet() { echo "Hello, $1"; }\n' >> greeter.sh;            commit "Add greet command"
  printf 'greet() { echo "Hello, $1!"; }\n' > greeter.sh;            commit "Fix greet typo"
  printf 'farewell() { echo "Bye, $1"; }\n' >> greeter.sh;           commit "Add farewell command"
  printf '#!/bin/bash\necho "usage: greeter COMMAND"\ngreet() { echo "Hello, $1!"; }\nfarewell() { echo "Bye, $1"; }\n' > greeter.sh
  commit "Remove deprecated --shout flag"
  git tag v1.0.1 "$(git log --format=%H --grep='^Fix greet typo$' -1)"
  git tag v1.2.0 "$(git log --format=%H --grep='^Add farewell command$' -1)"
  touch "$D/.seeded"
fi
