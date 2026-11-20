cd /home/labuser/work/day-95
export PATH=/usr/lib/postgresql/16/bin:$PATH PGHOST=$PWD/sock PGPORT=5495 PGDATABASE=shop
cat > restore-test.sh <<'EOF2'
#!/bin/bash
# usage: restore-test.sh [BACKUP_DIR]   restores the dump into a scratch database and checks it against the manifest
dir=${1:-$(dirname "$(readlink -f "$0")")/backups}; scratch=restore_test_$$
fail() { echo "RESTORE FAILED: $1"; exit 1; }
cleanup() { dropdb --if-exists "$scratch" >/dev/null 2>&1; }
trap cleanup EXIT
[ -s "$dir/shop.dump" ] || fail "no dump"
[ -s "$dir/shop.manifest" ] || fail "no manifest"
createdb "$scratch" 2>/dev/null || fail "cannot create the scratch database"
pg_restore -d "$scratch" --exit-on-error "$dir/shop.dump" >/dev/null 2>&1 || fail "pg_restore reported errors"
while read -r table count md5; do
  got=$(psql -d "$scratch" -Atc "select count(*) || ' ' || coalesce(md5(string_agg(t::text, '|' order by id)), '') from $table t" 2>/dev/null) || fail "table $table is missing"
  [ "$got" = "$count $md5" ] || fail "table $table differs from the manifest"
done < "$dir/shop.manifest"
echo "RESTORE OK"
EOF2
chmod +x restore-test.sh