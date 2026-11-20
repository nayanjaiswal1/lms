#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-67
mkdir -p "$D/target" "$D/.orig"
cat > "$D/target/metrics" <<'EOF'
# HELP shop_orders_total Orders placed.
# TYPE shop_orders_total counter
shop_orders_total{region="eu"} 1520
shop_orders_total{region="us"} 870
# HELP shop_basket_items Items in open baskets.
# TYPE shop_basket_items gauge
shop_basket_items 17
EOF
# The scrape target the lesson talks about: a static page on port 8067.
if ! curl -s -m 1 http://127.0.0.1:8067/metrics >/dev/null 2>&1; then
  setsid python3 -m http.server 8067 --bind 127.0.0.1 --directory "$D/target" >/dev/null 2>&1 </dev/null &
fi
if [ ! -e "$D/.seeded" ]; then
  cat > "$D/broken.yml" <<'EOF'
global:
  scrape_interval: 15 seconds
scrape_config:
  - job_name: web
    static_configs:
      - targets: ["localhost:8067"]
  - job_name: db
    static_configs:
      - targets: localhost:9100
EOF
  cp "$D/broken.yml" "$D/.orig/broken.yml"
  touch "$D/.seeded"
fi
