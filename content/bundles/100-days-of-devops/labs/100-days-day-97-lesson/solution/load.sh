cd /home/labuser/work/day-97
cat > load.sh <<'EOF2'
#!/bin/bash
cd "$(dirname "$(readlink -f "$0")")"
url=${URL:-http://127.0.0.1:18970/}; n=${N:-200}
echo concurrency,rps,p95_ms > results.csv
for c in 1 2 4 8 16; do
  out=$(ab -q -n "$n" -c "$c" "$url")
  rps=$(echo "$out" | awk '/^Requests per second/ {print $4}')
  p95=$(echo "$out" | awk '$1 == "95%" {print $2}')
  echo "$c,$rps,$p95" >> results.csv
done
EOF2
chmod +x load.sh
./load.sh
