R=deploy-lab; D=/home/labuser/work/day-53
cd $D/$R
git checkout -q main; git fetch -q origin; git reset -q --hard origin/main
cat > deploy/canary.sh <<'EOF'
#!/bin/bash
# Canary release: 10, 50, 100 percent, abort when the error rate is above 2 percent.
source "$(dirname "$0")/lib.sh"
v=$1
deploy_to canary "$v"
for w in 10 50 100; do
  printf 'stable=%s\ncanary=%s\n' "$((100 - w))" "$w" > "$ROOT/weights"
  echo "canary=$w" >> "$ROOT/weights.log"
  rate=$(cat "$ROOT/metrics/error_rate_$w")
  if awk -v r="$rate" 'BEGIN { exit !(r > 2) }'; then
    printf 'stable=100\ncanary=0\n' > "$ROOT/weights"
    echo "canary=0" >> "$ROOT/weights.log"
    echo "error rate $rate at $w percent, aborted" >&2
    exit 1
  fi
done
deploy_to stable "$v"
printf 'stable=100\ncanary=0\n' > "$ROOT/weights"
echo promote >> "$ROOT/weights.log"
EOF
chmod +x deploy/canary.sh
git add -A; git commit -qm "deploy: canary release"; git push -q origin main