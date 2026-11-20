cd /home/labuser/work/day-95
export PATH=/usr/lib/postgresql/16/bin:$PATH PGHOST=$PWD/sock PGPORT=5495 PGDATABASE=shop
./oops.sh >/dev/null
psql -q -c 'truncate orders'
pg_restore -d shop --data-only -t orders backups/shop.dump
