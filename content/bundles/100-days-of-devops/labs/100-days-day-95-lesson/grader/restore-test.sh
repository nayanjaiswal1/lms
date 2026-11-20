D=/home/labuser/work/day-95
export PATH=/usr/lib/postgresql/16/bin:$PATH PGHOST=$D/sock PGPORT=5495 PGDATABASE=shop
pg_isready -q || { echo "PostgreSQL is not running: start it with: pg_ctl -D $D/pg -l $D/pg.log start"; exit 1; }
sum() { psql -d "$1" -Atc "select '$2 ' || count(*) || ' ' || coalesce(md5(string_agg(t::text, '|' order by id)), '') from $2 t"; }
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
[ -x "$D/restore-test.sh" ] || { echo "restore-test.sh is missing or not executable"; exit 1; }
cp "$D/restore-test.sh" "$T/"
mk() { mkdir -p "$1"; pg_dump -Fc -f "$1/shop.dump" shop; : > "$1/shop.manifest"; for t in orders customers; do sum shop $t >> "$1/shop.manifest"; done; }
mk "$T/good"
live_before=$(sum shop orders)
(cd "$T" && ./restore-test.sh good) >"$T/out" 2>&1 || { echo "a good backup must pass: ./restore-test.sh <dir> exits 0 (output: $(tail -n1 "$T/out"))"; exit 1; }
grep -q 'RESTORE OK' "$T/out" || { echo "print RESTORE OK when the test passes"; exit 1; }
cp -r "$T/good" "$T/trunc"; head -c $(( $(stat -c%s "$T/good/shop.dump") / 2 )) "$T/good/shop.dump" > "$T/trunc/shop.dump"
cp -r "$T/good" "$T/tamper"; sed -i '1s/ [0-9]* / 1 /' "$T/tamper/shop.manifest"
cp -r "$T/good" "$T/empty"; : > "$T/empty/shop.dump"
cp -r "$T/good" "$T/nomanifest"; rm "$T/nomanifest/shop.manifest"
for bad in trunc tamper empty nomanifest; do
  (cd "$T" && ./restore-test.sh "$bad") >"$T/out" 2>&1 && { echo "a broken backup ($bad) must fail the restore test with a non-zero exit"; exit 1; }
  grep -q 'RESTORE FAILED' "$T/out" || { echo "print RESTORE FAILED for a broken backup ($bad)"; exit 1; }
done
[ "$(sum shop orders)" = "$live_before" ] || { echo "the restore test changed the live database"; exit 1; }
left=$(psql -d postgres -Atc "select count(*) from pg_database where datname not in ('postgres','template0','template1','shop')")
[ "$left" = 0 ] || { echo "the restore test left a scratch database behind: drop it when done"; exit 1; }
