#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-46
mkdir -p "$D/.orig"
ci-up >/dev/null
if [ ! -e "$D/.seeded" ]; then
  ci-repo shop-api "$D/shop-api" >/dev/null
  cd "$D/shop-api"
  mkdir -p src tests
  cat > src/price.sh <<'EOF'
#!/bin/bash
# price helpers: cents in, cents out
with_tax() { echo $(( $1 * 108 / 10 )); }
EOF
  cat > tests/test_price.sh <<'EOF'
#!/bin/bash
cd "$(dirname "$0")/.." || exit 1
# shellcheck source=src/price.sh
source src/price.sh
fail=0
check() {
  got=$(with_tax "$1")
  if [ "$got" = "$2" ]; then echo "PASS with_tax $1"; else echo "FAIL with_tax $1: expected $2, got $got"; fail=1; fi
}
check 1000 1080
check 250 270
exit $fail
EOF
  printf '.PHONY: lint test build\nlint:\n\tshellcheck -S warning src/*.sh tests/*.sh\ntest:\n\tbash tests/test_price.sh\nbuild:\n\tmkdir -p dist\n\tcp src/price.sh dist/price.sh\n\techo "built from $$(git rev-parse --short HEAD)" > dist/BUILD\n' > Makefile
  printf 'dist/\n' > .gitignore
  git add -A && git commit -qm "initial: price helper, tests and Makefile" && git push -q origin main
  git rev-parse HEAD > "$D/.orig/seed-sha"
  cp -a tests "$D/.orig/tests"
  cat > "$D/README.txt" <<'EOF'
Your repository is in shop-api/ (remote: the lab Gitea, user student). Pipelines are workflow files in .gitea/workflows/.
Useful: ci-status shop-api   ci-logs shop-api [job]   ci-latest shop-api | jq
EOF
  touch "$D/.seeded"
fi
