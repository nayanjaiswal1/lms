#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-95
export PATH=/usr/lib/postgresql/16/bin:$PATH PGHOST=$D/sock PGPORT=5495
mkdir -p "$D/backups" "$D/sock" "$D/.orig"
# One PostgreSQL server in the student's own directory, on a unix socket, no root needed.
if [ ! -f "$D/pg/PG_VERSION" ]; then
  initdb -D "$D/pg" -U labuser --auth=trust -E UTF8 --locale=C.UTF-8 >/dev/null
  cat >> "$D/pg/postgresql.conf" <<CFG
port = 5495
listen_addresses = ''
unix_socket_directories = '$D/sock'
fsync = off
shared_buffers = 32MB
max_connections = 20
CFG
fi
pg_ctl -D "$D/pg" status >/dev/null 2>&1 || pg_ctl -D "$D/pg" -l "$D/pg.log" -w -t 30 start >/dev/null
if ! psql -d postgres -Atc "select 1 from pg_database where datname='shop'" | grep -q 1; then
  createdb shop
  psql -d shop -v ON_ERROR_STOP=1 -q <<'SQL'
create table customers (id int primary key, name text not null, email text not null);
insert into customers select g, 'customer ' || g, 'c' || g || '@example.com' from generate_series(1, 200) g;
create table orders (id int primary key, customer_id int not null references customers(id), total numeric(10,2) not null, status text not null);
insert into orders select g, 1 + (g * 7) % 200, ((g * 37) % 50000) / 100.0 + 1, (array['new','paid','shipped'])[1 + g % 3] from generate_series(1, 3000) g;
SQL
  for t in orders customers; do
    psql -d shop -Atc "select count(*) || ' ' || md5(string_agg(t::text, '|' order by id)) from $t t" > "$D/.orig/$t.sum"
  done
fi
if [ ! -e "$D/.seeded" ]; then
  cat > "$D/oops.sh" <<'EOF2'
#!/bin/bash
# Simulates a bad afternoon: business goes on after the backup, then somebody deletes the wrong rows.
D=$(dirname "$(readlink -f "$0")"); export PGHOST=$D/sock PGPORT=5495
[ -s "$D/backups/shop.dump" ] || { echo "No backup in backups/shop.dump. Take a backup first, then run oops.sh."; exit 1; }
psql -d shop -v ON_ERROR_STOP=1 -q <<'SQL'
insert into customers select g, 'customer ' || g, 'c' || g || '@example.com' from generate_series(201, 205) g on conflict (id) do nothing;
delete from orders where total > 100;
SQL
touch "$D/.oops-ran"
echo "Oops: orders now has $(psql -d shop -Atc 'select count(*) from orders') rows (it had 3000) and 5 new customers signed up after the backup."
EOF2
  chmod +x "$D/oops.sh"
  cat > "$D/README.txt" <<'EOF2'
Day 95: a PostgreSQL server runs in this directory (socket in ./sock, port 5495, database "shop").
Connect with:  export PGHOST=$PWD/sock PGPORT=5495 PGDATABASE=shop  and then  psql
If it is not running:  pg_ctl -D pg -l pg.log start
oops.sh is the accident, run it only when your backup exists.
EOF2
  grep -q 'day-95/sock' /home/labuser/.bashrc 2>/dev/null || echo 'export PGHOST=/home/labuser/work/day-95/sock PGPORT=5495 PGDATABASE=shop  # day 95' >> /home/labuser/.bashrc
  touch "$D/.seeded"
fi
