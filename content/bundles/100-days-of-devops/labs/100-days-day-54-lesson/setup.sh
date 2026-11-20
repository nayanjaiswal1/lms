#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-54
mkdir -p "$D/.orig"
ci-up >/dev/null
if [ ! -e "$D/.seeded" ]; then
  ci-repo release-lab "$D/release-lab" >/dev/null
  cd "$D/release-lab"
  export GIT_AUTHOR_NAME=Seed GIT_AUTHOR_EMAIL=seed@lab.local GIT_COMMITTER_NAME=Seed GIT_COMMITTER_EMAIL=seed@lab.local
  n=0
  c() { n=$((n+1)); export GIT_AUTHOR_DATE="2026-01-0${n}T10:00:00Z" GIT_COMMITTER_DATE="2026-01-0${n}T10:00:00Z"; echo "$n $1" >> history.txt; git add -A; git commit -q -m "$1"; }
  printf '# release-lab\n' > README.md
  c "feat: initial api"
  c "fix: correct a typo in the greeting"
  git tag v1.2.0
  c "feat(search): add fuzzy matching"
  c "fix: return 404 for unknown id"
  c "docs: update the readme"
  c "refactor(api)!: rename /v1/items to /v1/things"
  mkdir -p release .gitea/workflows
  git push -q origin main
  git push -q origin v1.2.0
  git rev-parse HEAD > "$D/.orig/seed-sha"
  cat > "$D/README.txt" <<'EOF'
Repository: release-lab/. History follows the Conventional Commits style: type(scope)!: description.
The last release is the tag v1.2.0; four commits came after it. Scripts go in release/, the workflow in .gitea/workflows/.
Release API: POST /api/v1/repos/student/release-lab/releases {"tag_name","name","body"}
EOF
  touch "$D/.seeded"
fi
