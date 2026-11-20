cat > /home/labuser/work/day-10/health.sh <<'S'
#!/bin/bash
[ -f "$1" ] || exit 2
grep -qx 'status=ok' "$1" && exit 0
exit 1
S
chmod +x /home/labuser/work/day-10/health.sh
