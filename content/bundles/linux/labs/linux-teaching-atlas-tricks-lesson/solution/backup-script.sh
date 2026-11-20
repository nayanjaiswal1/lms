cat > /home/labuser/work/scripts/backup.sh <<'EOF'
#!/bin/bash
set -euo pipefail
src=${1:-}
dest=${2:-}
if [ ! -d "$src" ] || [ -z "$dest" ]; then
  echo "Usage: backup.sh SRC_DIR DEST_DIR (SRC_DIR must exist)" >&2
  exit 2
fi
mkdir -p "$dest"
name=$(basename "$src")
out="$dest/$name-$(date +%Y%m%d).tar.gz"
tar -czf "$out" -C "$(dirname "$src")" "$name"
echo "$out"
EOF
chmod +x /home/labuser/work/scripts/backup.sh