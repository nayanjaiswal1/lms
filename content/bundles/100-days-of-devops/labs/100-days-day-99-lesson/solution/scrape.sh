cd /home/labuser/work/day-99
cat > scrape.sh <<'EOF2'
#!/bin/bash
# usage: scrape.sh [METRICS_URL]  prints OK|WARNING|CRITICAL error_ratio=N.NN%  exit 0|1|2, UNKNOWN exit 3
url=${1:-http://127.0.0.1:${PORT:-18990}/metrics}
m=$(curl -sf --max-time 2 "$url") || { echo "UNKNOWN cannot read $url"; exit 3; }
req=$(echo "$m" | awk '$1 == "app_requests_total" {print $2}'); err=$(echo "$m" | awk '$1 == "app_errors_total" {print $2}')
awk -v r="${req:-0}" -v e="${err:-0}" 'BEGIN { p = (r > 0) ? 100 * e / r : 0; s = (p >= 5) ? "CRITICAL" : (p >= 1) ? "WARNING" : "OK"; printf "%s error_ratio=%.2f%%\n", s, p; exit (s == "CRITICAL") ? 2 : (s == "WARNING") ? 1 : 0 }'
EOF2
chmod +x scrape.sh