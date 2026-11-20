cd /home/labuser/work/day-96 || exit 1
[ -x dr-restore.sh ] || { echo "dr-restore.sh is missing or not executable"; exit 1; }
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
cp dr-restore.sh "$T/"
mkb() { # mkb DIR ts... : creates archives with different content and sha256 files
  local d=$1; shift; mkdir -p "$d" "$T/src"
  for ts in "$@"; do rm -rf "$T/src"; mkdir -p "$T/src/db"; echo "state of $ts" > "$T/src/db/rows.txt"; echo "$ts" > "$T/src/VERSION"
    tar -czf "$d/data-$ts.tar.gz" -C "$T/src" .; (cd "$d" && sha256sum "data-$ts.tar.gz" > "data-$ts.tar.gz.sha256"); done
}
mkb "$T/b1" 20260302T020000 20260303T020000 20260304T020000 20260305T020000
printf 'x' >> "$T/b1/data-20260305T020000.tar.gz"
out=$(cd "$T" && ./dr-restore.sh b1 t1 20260305T143717 2>&1); rc=$?
[ "$rc" = 0 ] || { echo "dr-restore.sh must exit 0 when a valid backup exists (exit $rc): $out"; exit 1; }
echo "$out" | grep -qx 'restored=data-20260304T020000.tar.gz' || { echo "restore the newest backup whose checksum verifies, and print restored=<file name> (the newest one here is corrupt)"; exit 1; }
want=$(python3 -c "
from datetime import datetime as d
f='%Y%m%dT%H%M%S'; print(int((d.strptime('20260305T143717',f)-d.strptime('20260304T020000',f)).total_seconds()//60))")
echo "$out" | grep -qx "rpo_minutes=$want" || { echo "print rpo_minutes=<whole minutes between the restored backup and the incident time> (expected $want)"; exit 1; }
echo "$out" | grep -qE '^rto_seconds=[0-9]+$' || { echo "print rto_seconds=<whole seconds the restore took>"; exit 1; }
[ "$(cat "$T/t1/VERSION" 2>/dev/null)" = 20260304T020000 ] && [ "$(cat "$T/t1/db/rows.txt")" = "state of 20260304T020000" ] || { echo "the restored files do not match the chosen backup"; exit 1; }
mkdir -p "$T/t2"; echo precious > "$T/t2/keep.txt"
(cd "$T" && ./dr-restore.sh b1 t2 20260305T143717 >/dev/null 2>&1) && { echo "dr-restore.sh must refuse to restore into a target that is not empty"; exit 1; }
[ "$(cat "$T/t2/keep.txt")" = precious ] && [ ! -e "$T/t2/VERSION" ] || { echo "a refused restore must not touch the target"; exit 1; }
mkb "$T/b2" 20260301T020000 20260302T020000
for f in "$T"/b2/*.tar.gz; do printf 'x' >> "$f"; done
(cd "$T" && ./dr-restore.sh b2 t3 20260303T000000 >"$T/o3" 2>&1); rc=$?
[ "$rc" = 1 ] || { echo "when no backup verifies, exit 1 (got $rc)"; exit 1; }
grep -q 'no valid backup' "$T/o3" || { echo "print: no valid backup"; exit 1; }
[ -z "$(ls -A "$T/t3" 2>/dev/null)" ] || { echo "nothing may be restored when no backup verifies"; exit 1; }
