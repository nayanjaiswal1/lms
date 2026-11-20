#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-70
mkdir -p "$D/.orig"
if [ ! -e "$D/.seeded" ]; then
  cat > "$D/broken.yml" <<'EOF'
route:
  receiver: ops
  group_by: [alertname]
  group_wait: 30 seconds
  routes:
    - match:
        severity: critical
      receiver: oncall
    - matchers:
        - team = "payments"
      receiver: payments-team
receivers:
  - name: ops
  - name: payments-team
    webhook_configs:
      - url: localhost:5001
EOF
  cp "$D/broken.yml" "$D/.orig/broken.yml"
  touch "$D/.seeded"
fi
