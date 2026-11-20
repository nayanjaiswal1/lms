#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-02
mkdir -p "$D/.orig"
if [ ! -s "$D/access.log" ]; then
  # random web access log: 133 lines, five client IPs with distinct request counts
  awk -v seed=$RANDOM 'BEGIN {
    srand(seed)
    n = split("203.0.113.7 198.51.100.23 192.0.2.44 203.0.113.99 198.51.100.8 192.0.2.150 203.0.113.61 198.51.100.200", pool, " ")
    for (i = n; i > 1; i--) { j = int(rand() * i) + 1; t = pool[i]; pool[i] = pool[j]; pool[j] = t }
    split("60 35 20 12 6", cnt, " ")
    ns = split("200 200 200 200 301 404 500 502 503", st, " ")
    np = split("/index.html /api/items /api/login /static/app.js /health /api/orders", pa, " ")
    for (k = 1; k <= 5; k++) for (c = 0; c < cnt[k]; c++) {
      s = st[int(rand() * ns) + 1]; b = int(rand() * 9000) + 100
      printf "%s - - [12/Oct/2026:10:%02d:%02d +0000] \"GET %s HTTP/1.1\" %d %d\n", pool[k], int(rand() * 60), int(rand() * 60), pa[int(rand() * np) + 1], s, b
    }
  }' | shuf > "$D/access.log"
fi
[ -f "$D/.orig/app.conf" ] || cp "$D/app.conf" "$D/.orig/app.conf"
