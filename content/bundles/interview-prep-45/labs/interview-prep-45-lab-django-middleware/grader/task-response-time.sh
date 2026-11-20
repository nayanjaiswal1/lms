t=$(curl -s -o /dev/null -D - http://localhost:8000/slow/ | tr -d '\r' | awk -F': ' 'tolower($1)=="x-response-time-ms"{print $2}')
if [ -z "$t" ]; then echo "X-Response-Time-Ms header missing on GET /slow/"; exit 1; fi
if ! awk "BEGIN{exit !($t >= 200)}" 2>/dev/null; then echo "X-Response-Time-Ms is '$t' for /slow/ — expected >= 200 (the view sleeps 300 ms)"; exit 1; fi
