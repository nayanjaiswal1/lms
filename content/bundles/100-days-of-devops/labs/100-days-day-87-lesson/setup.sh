#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-87
mkdir -p "$D/.orig"
if [ ! -e "$D/.seeded" ]; then
  export GIT_AUTHOR_NAME=Dev GIT_AUTHOR_EMAIL=dev@example.test GIT_COMMITTER_NAME=Dev GIT_COMMITTER_EMAIL=dev@example.test
  mkdir -p "$D/shop"; cd "$D/shop"
  git init -q -b main
  git config user.name Dev; git config user.email dev@example.test
  c() { GIT_AUTHOR_DATE="2026-01-0$1T10:00:00Z" GIT_COMMITTER_DATE="2026-01-0$1T10:00:00Z" git commit -qm "$2"; }
  printf 'def total(items):\n    return sum(items)\n' > shop.py
  git add .; c 1 "initial shop"
  # planted fake secrets are assembled at run time so no scanner flags this source file
  DBP=hunter2-Prod-pw; K1=AKIA; K2=J4Q7XN2PLB5RTM3K; S1=wJk8Zq3Lp0xVn5; S2=TbR9sYc2HdFg7MeUa1WoIu4PyK; T1=ghp_; T2=1a2B3c4D5e6F7g8H9i0JkLmNoPqRsTuVwXyZ
  cat > config.py <<EOT
AWS_ACCESS_KEY_ID = "${K1}${K2}"
AWS_SECRET_ACCESS_KEY = "${S1}${S2}"
DB_URL = "postgres://shop:${DBP}@db.internal:5432/shop"
EOT
  git add .; c 2 "add config"
  cat > deploy.sh <<EOT
#!/bin/sh
git clone https://x-access-token:${T1}${T2}@github.com/acme/shop.git
EOT
  git add .; c 3 "add deploy script"
  printf 'def total(items):\n    return round(sum(items), 2)\n' > shop.py
  git add .; c 4 "round totals"
  # blobs that carry secrets in history, so a check can prove they are really gone
  { git rev-parse HEAD~2:config.py; git rev-parse HEAD~1:deploy.sh; } > "$D/.orig/blobs.txt"
  cd "$D"; cp -a shop .orig/shop
  cat > README.txt <<'EOT'
Day 87: shop/ is a git repository with a history problem. Work inside it with
git and gitleaks. A pristine copy lives in .orig/ for the checks; leave it alone.
EOT
  touch "$D/.seeded"
fi
