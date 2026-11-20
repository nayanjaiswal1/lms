cd /home/labuser/work/day-96
cat > dr-restore.sh <<'EOF2'
#!/bin/bash
# usage: dr-restore.sh BACKUP_DIR TARGET_DIR INCIDENT_TIME(YYYYMMDDTHHMMSS)
backups=$1; target=$2; incident=$3; start=$(date +%s)
if [ -d "$target" ] && [ -n "$(ls -A "$target")" ]; then echo "target $target is not empty" >&2; exit 2; fi
chosen=
for f in $(ls "$backups"/data-*.tar.gz | sort -r); do
  if (cd "$backups" && sha256sum -c --status "$(basename "$f").sha256" 2>/dev/null); then chosen=$f; break; fi
done
[ -n "$chosen" ] || { echo "no valid backup"; exit 1; }
mkdir -p "$target" && tar -xzf "$chosen" -C "$target" || exit 1
ts=$(basename "$chosen" .tar.gz); ts=${ts#data-}
epoch() { date -u -d "${1:0:4}-${1:4:2}-${1:6:2} ${1:9:2}:${1:11:2}:${1:13:2}" +%s; }
echo "restored=$(basename "$chosen")"
echo "rpo_minutes=$(( ($(epoch "$incident") - $(epoch "$ts")) / 60 ))"
echo "rto_seconds=$(( $(date +%s) - start ))"
EOF2
chmod +x dr-restore.sh