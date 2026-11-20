#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-96
mkdir -p "$D/.orig"
if [ ! -e "$D/.seeded" ]; then
  cat > "$D/health.sh" <<'EOF2'
#!/bin/bash
# usage: health.sh RELEASE_DIR   exit 0 when the release reports itself healthy
[ "$(cat "$1/STATUS" 2>/dev/null)" = healthy ]
EOF2
  chmod +x "$D/health.sh"; cp "$D/health.sh" "$D/.orig/health.sh"
  # a release tree to practise on: v1.3 is live and broken, v1.2 is broken too, v1.1 is the one to go back to
  for r in v1.0:healthy v1.1:healthy v1.2:broken v1.3:broken; do mkdir -p "$D/app/releases/${r%%:*}"; echo "${r#*:}" > "$D/app/releases/${r%%:*}/STATUS"; done
  ln -sfn releases/v1.3 "$D/app/current"
  # nightly backups, the newest one is corrupt (the disk filled up while it was written)
  mkdir -p "$D/dr/backups" "$D/dr/src"
  cd "$D/dr/backups"
  for ts in 20260302T020000 20260303T020000 20260304T020000 20260305T020000; do
    rm -rf ../src/*; mkdir -p ../src/db; echo "rows as of $ts" > ../src/db/state.txt; echo "$ts" > ../src/VERSION
    tar -czf "data-$ts.tar.gz" -C ../src . ; sha256sum "data-$ts.tar.gz" > "data-$ts.tar.gz.sha256"
  done
  head -c 40 /dev/urandom >> data-20260305T020000.tar.gz
  rm -rf ../src
  cat > "$D/README.txt" <<'EOF2'
Day 96: rollback and disaster recovery.
  app/releases/*/STATUS   each release says healthy or broken, app/current points at the live one
  health.sh RELEASE_DIR   exits 0 for a healthy release
  dr/backups/             nightly archives data-<YYYYMMDDTHHMMSS>.tar.gz with a .sha256 file each
You write rollback.sh and dr-restore.sh here.
EOF2
  touch "$D/.seeded"
fi
