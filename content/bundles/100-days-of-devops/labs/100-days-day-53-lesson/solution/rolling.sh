R=deploy-lab; D=/home/labuser/work/day-53
cd $D/$R
git checkout -q main; git fetch -q origin; git reset -q --hard origin/main
cat > deploy/rolling.sh <<'EOF'
#!/bin/bash
# Rolling update: one server at a time, health check each, roll back and stop on failure.
source "$(dirname "$0")/lib.sh"
v=$1; shift
for s in "$@"; do
  old=$(current "$s")
  deploy_to "$s" "$v"
  if ! healthy "$s"; then
    deploy_to "$s" "$old"
    echo "rolled back $s to $old" >&2
    exit 1
  fi
done
EOF
chmod +x deploy/rolling.sh
git add -A; git commit -qm "deploy: rolling update"; git push -q origin main
