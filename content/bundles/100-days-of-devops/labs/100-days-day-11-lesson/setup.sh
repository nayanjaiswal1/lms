#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-11
mkdir -p "$D"
# Identity assumption for the whole git block: every commit you make is by Dev Student.
git config --global user.name "Dev Student"
git config --global user.email "student@mindforge.dev"
git config --global init.defaultBranch main
if [ ! -e "$D/.seeded" ]; then
  rm -rf "$D/legacy" "$D/answers.txt"
  git init -q -b main "$D/legacy"
  cd "$D/legacy"
  n=0
  commit() { # author, message: fixed identity and dates so hashes are reproducible
    n=$((n+1))
    export GIT_AUTHOR_NAME="$1" GIT_AUTHOR_EMAIL="$(echo "$1" | tr A-Z a-z)@example.com"
    export GIT_COMMITTER_NAME="$GIT_AUTHOR_NAME" GIT_COMMITTER_EMAIL="$GIT_AUTHOR_EMAIL"
    export GIT_AUTHOR_DATE="2024-03-01T09:0$n:00+0000" GIT_COMMITTER_DATE="2024-03-01T09:0$n:00+0000"
    git add -A
    git commit -q -m "$2"
  }
  printf '#!/bin/bash\necho "app v1"\n' > app.sh;               commit Alice "Add app skeleton"
  printf 'retries=3\n' > retry.conf;                             commit Bob "Add retry config"
  printf '#!/bin/bash\necho "[app] v1"\n' > app.sh;             commit Alice "Tune log format"
  printf 'retries=5\n' > retry.conf;                             commit Bob "Raise retry limit"
  printf '# Legacy tool\n' > README.md;                          commit Alice "Add README"
  printf '# Legacy tool\n\nRuns the app.\n' > README.md;         commit Bob "Describe the tool"
  touch "$D/.seeded"
fi
