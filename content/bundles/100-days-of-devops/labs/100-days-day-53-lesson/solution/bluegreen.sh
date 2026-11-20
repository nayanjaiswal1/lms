R=deploy-lab; D=/home/labuser/work/day-53
cd $D/$R
git checkout -q main; git fetch -q origin; git reset -q --hard origin/main
cat > deploy/bluegreen.sh <<'EOF'
#!/bin/bash
# Blue-green: deploy to the idle environment, check it, switch the live link atomically.
source "$(dirname "$0")/lib.sh"
cur=$(basename "$(readlink "$ROOT/live")")
if [ "$cur" = blue ]; then idle=green; else idle=blue; fi
switch() { ln -s "servers/$1" "$ROOT/live.tmp" && mv -T "$ROOT/live.tmp" "$ROOT/live"; }
if [ "$1" = rollback ]; then
  [ -n "$(current "$idle")" ] || { echo "nothing to roll back to" >&2; exit 1; }
  switch "$idle"
  exit 0
fi
deploy_to "$idle" "$1"
healthy "$idle" || { echo "$idle is unhealthy, live stays on $cur" >&2; exit 1; }
switch "$idle"
EOF
chmod +x deploy/bluegreen.sh
git add -A; git commit -qm "deploy: blue-green switch"; git push -q origin main
