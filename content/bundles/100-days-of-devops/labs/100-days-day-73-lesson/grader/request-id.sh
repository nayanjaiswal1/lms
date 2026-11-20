D=/home/labuser/work/day-73
S=$D/request-id.sh
[ -s "$S" ] || exit 1
run() { env -u REQUEST_ID "$@" timeout 10 bash "$S" 2>/dev/null </dev/null; }
ids=$(for i in $(seq 1 20); do env -u REQUEST_ID timeout 10 bash "$S" 2>/dev/null </dev/null; done)
[ "$(grep -cE '^[0-9a-f]{16}$' <<<"$ids")" = 20 ] || exit 1
[ "$(sort -u <<<"$ids" | wc -l)" -ge 19 ] || exit 1
[ "$(REQUEST_ID=deadbeefdeadbeef timeout 10 bash "$S" 2>/dev/null </dev/null)" = deadbeefdeadbeef ] || exit 1
[ "$(REQUEST_ID=0123456789abcdef timeout 10 bash "$S" 2>/dev/null </dev/null)" = 0123456789abcdef ] || exit 1
# an empty or malformed incoming id is never trusted or echoed
for bad in '' 'abc' 'ABCDEF0123456789' '0123456789abcdef0' 'a"}{"x":"y' '../../etc/passwd1'; do
  got=$(REQUEST_ID="$bad" timeout 10 bash "$S" 2>/dev/null </dev/null)
  grep -qE '^[0-9a-f]{16}$' <<<"$got" || exit 1
  [ "$got" != "$bad" ] || exit 1
done
exit 0
