#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-19
mkdir -p "$D"
git config --global user.name "Dev Student"
git config --global user.email "student@mindforge.dev"
git config --global init.defaultBranch main
if [ ! -e "$D/.seeded" ]; then
  rm -rf "$D/seed" "$D/origin.git" "$D/bob.git" "$D/fork.git" "$D/incoming" "$D/outgoing" "$D/project"
  git init -q --bare -b main "$D/origin.git"
  git init -q --bare -b main "$D/bob.git"
  git init -q --bare -b main "$D/fork.git"
  git init -q -b main "$D/seed"
  cd "$D/seed"
  n=0
  commit() { # name email message: fixed identity and dates so hashes are reproducible
    n=$((n+1))
    export GIT_AUTHOR_NAME="$1" GIT_AUTHOR_EMAIL="$2"
    export GIT_COMMITTER_NAME="$1" GIT_COMMITTER_EMAIL="$2"
    export GIT_AUTHOR_DATE="2024-03-09T09:0$n:00+0000" GIT_COMMITTER_DATE="2024-03-09T09:0$n:00+0000"
    git add -A
    git commit -q -m "$3"
  }
  printf 'Helo, world\n' > greeting.txt
  commit "Seed Bot" seed@example.com "Initial project"
  printf '# project\n' > README.md
  commit "Seed Bot" seed@example.com "Add README"
  git push -q "$D/origin.git" main
  git switch -q -c alice-license
  printf 'MIT License\n' > LICENSE
  commit "Alice Contrib" alice@example.com "Add license"
  mkdir -p "$D/incoming"
  git format-patch -1 -q -o "$D/incoming" >/dev/null
  git switch -q main
  git switch -q -c retry-logic
  printf '#!/bin/bash\nretry() { "$@" || "$@"; }\n' > retry.sh
  commit "Bob Dev" bob@example.com "Add retry helper"
  printf 'Use retry CMD to run a command twice.\n' > RETRY.md
  commit "Bob Dev" bob@example.com "Document retry helper"
  git push -q "$D/bob.git" main retry-logic
  cd "$D"
  rm -rf "$D/seed"
  git clone -q "$D/origin.git" "$D/project"
  touch "$D/.seeded"
fi
