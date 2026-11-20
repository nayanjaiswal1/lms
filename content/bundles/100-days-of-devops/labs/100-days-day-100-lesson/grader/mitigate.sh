D=/home/labuser/work/day-100
export PORT=18991
errs() { grep -E ' [0-9]+$' "$D/logs/app.log" 2>/dev/null | awk '$4 >= 500 {print}'; }
cd "$D" || exit 1
cur=$(basename "$(readlink -f current)")
[ "$cur" != 1.2.0 ] || { echo "current still points at the bad release 1.2.0"; exit 1; }
[ "$(curl -sf --max-time 2 "http://127.0.0.1:$PORT/version")" != 1.2.0 ] || { echo "the running service is still 1.2.0 (switching the link is not enough, the process must be replaced)"; exit 1; }
for q in 12 20 50 3; do
  [ "$(curl -s -o /dev/null -w '%{http_code}' --max-time 2 "http://127.0.0.1:$PORT/orders?qty=$q")" = 200 ] || { echo "GET /orders?qty=$q still fails"; exit 1; }
done
[ -d releases/1.2.0 ] || { echo "keep releases/1.2.0 on disk: the post-mortem needs it"; exit 1; }
sleep 1.2
n1=$(errs | wc -l); sleep 1; n2=$(errs | wc -l)
[ "$n1" = "$n2" ] || { echo "failures are still being logged"; exit 1; }
