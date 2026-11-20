#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-48
mkdir -p "$D/.orig"
ci-up >/dev/null
if [ ! -e "$D/.seeded" ]; then
  ci-repo matrix-lab "$D/matrix-lab" >/dev/null
  cd "$D/matrix-lab"
  cat > check.sh <<'EOF'
#!/bin/bash
# Prints the combination it runs under. Known bug: strict mode breaks under the Kolkata time zone.
echo "check tz=${TZ:-unset} mode=${MODE:-unset}"
if [ "${TZ:-}" = "Asia/Kolkata" ] && [ "${MODE:-}" = "strict" ]; then
  echo "ERROR: strict mode cannot handle a half-hour offset" >&2
  exit 1
fi
echo ok
EOF
  chmod +x check.sh
  cat > install.sh <<'EOF'
#!/bin/bash
# Pretends to download dependencies (the lab has no internet).
echo "downloading dependencies"
mkdir -p .cache/deps
while read -r name ver; do echo "$name $ver" > ".cache/deps/$name"; done < deps.lock
echo "installed $(ls .cache/deps | wc -l) packages"
EOF
  chmod +x install.sh
  printf 'alpha 1.0\nbeta 2.1\ngamma 0.9\n' > deps.lock
  printf '# matrix-lab\n' > README.md
  printf '.cache/\n' > .gitignore
  git add -A && git commit -qm "initial: check script, dependency list" && git push -q origin main
  git rev-parse HEAD > "$D/.orig/seed-sha"
  echo "Your repository is in matrix-lab/. Helpers: ci-status matrix-lab, ci-logs matrix-lab '<job name>', ci-latest matrix-lab" > "$D/README.txt"
  touch "$D/.seeded"
fi
