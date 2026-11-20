cat > /home/labuser/work/day-06/supervise.sh <<'S'
#!/bin/bash
while true; do
  "$@" && exit 0
  echo "exited non-zero, restarting" >&2
  sleep 1
done
S
chmod +x /home/labuser/work/day-06/supervise.sh