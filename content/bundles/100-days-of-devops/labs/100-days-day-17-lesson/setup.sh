#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-17
mkdir -p "$D"
git config --global user.name "Dev Student"
git config --global user.email "student@mindforge.dev"
git config --global init.defaultBranch main
if [ ! -e "$D/.seeded" ]; then
  rm -rf "$D/svc"
  git init -q -b main "$D/svc"
  cd "$D/svc"
  n=0
  commit() { # message: fixed identity and dates so hashes are reproducible
    n=$((n+1))
    export GIT_AUTHOR_NAME="Seed Bot" GIT_AUTHOR_EMAIL="seed@example.com"
    export GIT_COMMITTER_NAME="Seed Bot" GIT_COMMITTER_EMAIL="seed@example.com"
    export GIT_AUTHOR_DATE="2024-03-07T09:0$n:00+0000" GIT_COMMITTER_DATE="2024-03-07T09:0$n:00+0000"
    git add -A
    git commit -q -m "$1"
  }
  printf '# svc\n' > README.md
  printf '#!/bin/bash\necho "svc running"\n' > app.sh
  commit "Initial service"
  printf '#!/bin/bash\necho start # DEBUG_TRACE\n' > legacy.sh
  commit "Add legacy script"
  touch "$D/.seeded"
fi
