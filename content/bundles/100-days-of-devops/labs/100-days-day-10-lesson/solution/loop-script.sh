cat > /home/labuser/work/day-10/count-lines.sh <<'S'
#!/bin/bash
for f in "$1"/*.log; do
  [ -e "$f" ] || continue
  echo "$(basename "$f"): $(wc -l < "$f")"
done
S
chmod +x /home/labuser/work/day-10/count-lines.sh
