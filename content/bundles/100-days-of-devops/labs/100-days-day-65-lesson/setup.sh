#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-65
mkdir -p "$D/.orig"
printf '[app]\napp1 ansible_connection=local\n' > "$D/inventory.ini"
if [ ! -e "$D/.seeded" ]; then
  pw=$(od -An -N8 -tx1 /dev/urandom | tr -d ' \n')
  printf 'db_user: appuser\ndb_password: %s\n' "$pw" > "$D/.orig/secrets.yml"
  cp "$D/.orig/secrets.yml" "$D/secrets.yml"
  touch "$D/.seeded"
fi
