#!/bin/bash
# Starts the slow-atlas scenario. Run once: bash ~/work/start-load.sh
set -euo pipefail
w=/home/labuser/work/perf
mkdir -p $w/bin
cat > $w/bin/report-builder <<'EOF'
#!/bin/bash
# a report job stuck in a busy loop
end=$((SECONDS + 1800))
while [ $SECONDS -lt $end ]; do :; done
EOF
cat > $w/bin/cache-warmer.py <<'EOF'
import time
cache = bytearray(120 * 1024 * 1024)   # holds 120 MiB
for i in range(0, len(cache), 4096):
    cache[i] = 1
time.sleep(1800)
EOF
chmod 755 $w/bin/report-builder
nohup bash $w/bin/report-builder >/dev/null 2>&1 &
nohup python3 $w/bin/cache-warmer.py >/dev/null 2>&1 &
nohup sleep 1800 >/dev/null 2>&1 &
sleep 2
touch $w/.load-started
echo "PAGER: atlas is slow. Find out why."
