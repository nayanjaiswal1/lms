D=/home/labuser/work/day-95
export PATH=/usr/lib/postgresql/16/bin:$PATH PGHOST=$D/sock PGPORT=5495 PGDATABASE=shop
pg_isready -q || { echo "PostgreSQL is not running: start it with: pg_ctl -D $D/pg -l $D/pg.log start"; exit 1; }
sum() { psql -d "$1" -Atc "select '$2 ' || count(*) || ' ' || coalesce(md5(string_agg(t::text, '|' order by id)), '') from $2 t"; }
[ -e "$D/.oops-ran" ] || { echo "run ./oops.sh (after your backup exists) so there is something to recover from"; exit 1; }
got=$(sum shop orders); want="orders $(cat "$D/.orig/orders.sum")"
[ "$got" = "$want" ] || { echo "orders is not back to its original content (expected '$want', found '$got')"; exit 1; }
n=$(psql -d shop -Atc "select count(*) from customers")
[ "$n" = 205 ] || { echo "customers has $n rows, expected 205: the 5 customers who signed up after the backup must survive (restore only orders)"; exit 1; }
first=$(psql -d shop -Atc "select count(*) || ' ' || md5(string_agg(t::text, '|' order by id)) from customers t where id <= 200")
orig=$(sed 's/^[0-9]* //' "$D/.orig/customers.sum")
[ "${first#* }" = "$orig" ] || { echo "the first 200 customers changed"; exit 1; }
