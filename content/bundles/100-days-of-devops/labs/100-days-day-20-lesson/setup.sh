#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-20
mkdir -p "$D"
git config --global user.name "Dev Student"
git config --global user.email "student@mindforge.dev"
git config --global init.defaultBranch main
if [ ! -e "$D/.seeded" ]; then
  rm -rf "$D/calc" "$D/vault" "$D/bisect.log"
  n=0
  commit() { # message: fixed identity and dates so hashes are reproducible
    n=$((n+1))
    export GIT_AUTHOR_NAME="Seed Bot" GIT_AUTHOR_EMAIL="seed@example.com"
    export GIT_COMMITTER_NAME="Seed Bot" GIT_COMMITTER_EMAIL="seed@example.com"
    export GIT_AUTHOR_DATE="2024-03-10T09:$(printf %02d $n):00+0000" GIT_COMMITTER_DATE="2024-03-10T09:$(printf %02d $n):00+0000"
    git add -A
    git commit -q -m "$1"
  }
  git init -q -b main "$D/calc"
  cd "$D/calc"
  printf 'add() { echo $(( $1 + $2 )); }\nsub() { echo $(( $1 - $2 )); }\nmul() { echo $(( $1 * $2 )); }\n' > calc.sh
  printf '#!/bin/bash\ncd "$(dirname "$0")" && source ./calc.sh\n[ "$(add 2 3)" = 5 ] && [ "$(sub 9 4)" = 5 ] && [ "$(mul 4 5)" = 20 ]\n' > test.sh
  chmod +x test.sh
  printf '# calc\n' > README.md
  commit "Initial calculator"
  printf 'Source calc.sh and call add, sub, mul.\n' >> README.md;        commit "Document usage"
  printf '# Changelog\n' > CHANGELOG.md;                                commit "Add changelog"
  printf '0.1.0\n' > VERSION;                                          commit "Add version file"
  printf 'add() { echo $(( $1 + $2 )); }\nsub() { echo $(( $1 - $2 )); }\nmul() { echo $(( $1 * $2 - 1 )); }\n' > calc.sh
  commit "Optimize multiply"
  printf 'mod() { echo $(( $1 %% $2 )); }\n' > extra.sh;                commit "Add modulo helper"
  printf 'Helpers live in extra.sh.\n' >> README.md;                    commit "Update docs"
  printf -- '- modulo helper\n' >> CHANGELOG.md;                        commit "Add changelog entry"
  printf 'pow() { echo $(( $1 ** $2 )); }\n' >> extra.sh;               commit "Add power helper"
  printf 'Run ./test.sh before committing.\n' >> README.md;             commit "Tidy README"
  git tag cleanup-base
  git switch -q -c cleanup
  printf 'pow() { echo $(( $1 ** $2 )) }\n' > ops.sh;                   commit "Add power function"
  printf '# wip\n' >> ops.sh;                                           commit "wip"
  printf 'pow() { echo $(( $1 ** $2 )); }\n# wip\n' > ops.sh;           commit "fix typo in power"
  printf 'mod() { echo $(( $1 %% $2 )); }\n' >> ops.sh;                 commit "Add modulo function"
  printf 'pow() { echo $(( $1 ** $2 )); }\nmod() { echo $(( $1 %% $2 )); }\n' > ops.sh
  commit "oops remove wip comment"
  git switch -q main

  git init -q -b main "$D/vault"
  cd "$D/vault"
  n=0
  printf 'port=8080\n' > app.conf;                                      commit "Init app"
  printf 'API_KEY=hunter2\n' > secrets.env
  printf '#!/bin/bash\necho deploying\n' > deploy.sh;                   commit "Add deploy config"
  printf 'API_KEY=correct-horse\n' > secrets.env;                       commit "Rotate key"
  git tag v1
  printf '# vault\n' > README.md;                                       commit "Add docs"
  touch "$D/.seeded"
fi
