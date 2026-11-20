D=/home/labuser/work/day-95
export PATH=/usr/lib/postgresql/16/bin:$PATH PGHOST=$D/sock PGPORT=5495 PGDATABASE=shop
pg_isready -q || { echo "PostgreSQL is not running: start it with: pg_ctl -D $D/pg -l $D/pg.log start"; exit 1; }
sum() { psql -d "$1" -Atc "select '$2 ' || count(*) || ' ' || coalesce(md5(string_agg(t::text, '|' order by id)), '') from $2 t"; }
T=$(mktemp -d); trap 'dropdb --if-exists v95_t1 >/dev/null 2>&1; rm -rf "$T"' EXIT
[ -s "$D/backups/shop.dump" ] || { echo "run ./backup.sh once in this directory so that backups/shop.dump exists"; exit 1; }
[ -x "$D/backup.sh" ] || { echo "backup.sh is missing or not executable"; exit 1; }
cp "$D/backup.sh" "$T/"
(cd "$T" && ./backup.sh >/dev/null 2>&1) || { echo "backup.sh failed"; exit 1; }
[ -s "$T/backups/shop.dump" ] || { echo "backup.sh must write backups/shop.dump next to itself"; exit 1; }
pg_restore -l "$T/backups/shop.dump" >/dev/null 2>&1 || { echo "backups/shop.dump is not a custom format dump (pg_dump -Fc)"; exit 1; }
[ -s "$T/backups/shop.manifest" ] || { echo "backup.sh must also write backups/shop.manifest"; exit 1; }
dropdb --if-exists v95_t1 >/dev/null 2>&1; createdb v95_t1
pg_restore -d v95_t1 --exit-on-error "$T/backups/shop.dump" >/dev/null 2>&1 || { echo "the dump does not restore cleanly"; exit 1; }
for t in orders customers; do
  got=$(sum v95_t1 $t); want="$t $(cat "$D/.orig/$t.sum")"
  [ "$got" = "$want" ] || { echo "the dump of $t is not the healthy data (expected '$want', restored '$got'): take the backup before oops.sh runs"; exit 1; }
  grep -qx "$want" "$T/backups/shop.manifest" || { echo "shop.manifest has no line '$t <count> <md5>' that matches the data"; exit 1; }
done
[ "$(wc -l < "$T/backups/shop.manifest")" = 2 ] || { echo "shop.manifest must have exactly two lines, one per table"; exit 1; }
