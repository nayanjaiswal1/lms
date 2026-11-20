D=/home/labuser/work/day-99
export PORT=19995
[ -x "$D/scrape.sh" ] || { echo "scrape.sh is missing or not executable"; exit 1; }
T=$(mktemp -d); mkdir -p "$T/app"; cp "$D/.orig/main.py" "$D/.orig/VERSION" "$T/app/"
trap 'kill $(jobs -p) 2>/dev/null; rm -rf "$T"' EXIT
run_case() { # run_case ERR_EVERY expected_exit expected_state expected_ratio
  ERR_EVERY=$1 python3 "$T/app/main.py" 2>/dev/null & local srv=$!
  for i in $(seq 40); do curl -sf --max-time 1 "http://127.0.0.1:$PORT/metrics" >/dev/null 2>&1 && break; sleep 0.05; done
  ab -q -n 100 -c 1 "http://127.0.0.1:$PORT/orders?qty=1" >/dev/null 2>&1
  out=$("$D/scrape.sh" 2>&1); rc=$?
  kill "$srv" 2>/dev/null; wait "$srv" 2>/dev/null
  [ "$rc" = "$2" ] || { echo "with $4 percent errors the exit status must be $2 ($3), got $rc: $out"; exit 1; }
  [ "$out" = "$3 error_ratio=$4%" ] || { echo "with $4 percent errors print exactly: $3 error_ratio=$4% (got: $out)"; exit 1; }
}
run_case 0 0 OK 0.00
run_case 50 1 WARNING 2.00
run_case 10 2 CRITICAL 10.00
out=$("$D/scrape.sh" 2>&1); rc=$?
[ "$rc" = 3 ] || { echo "when the metrics endpoint cannot be read, exit 3 and print UNKNOWN (got $rc: $out)"; exit 1; }
case "$out" in UNKNOWN*) ;; *) echo "print a line starting with UNKNOWN when the endpoint is unreachable"; exit 1;; esac
exit 0
