cd /home/labuser/work/day-95
export PATH=/usr/lib/postgresql/16/bin:$PATH PGHOST=$PWD/sock PGPORT=5495 PGDATABASE=shop
cat > backup.sh <<'EOF2'
#!/bin/bash
set -euo pipefail
cd "$(dirname "$(readlink -f "$0")")"; mkdir -p backups
export PGDATABASE=${PGDATABASE:-shop}
pg_dump -Fc -f backups/shop.dump.tmp "$PGDATABASE" && mv backups/shop.dump.tmp backups/shop.dump
: > backups/shop.manifest.tmp
for t in orders customers; do
  psql -Atc "select '$t ' || count(*) || ' ' || md5(string_agg(t::text, '|' order by id)) from $t t" >> backups/shop.manifest.tmp
done
mv backups/shop.manifest.tmp backups/shop.manifest
EOF2
chmod +x backup.sh
./backup.sh
