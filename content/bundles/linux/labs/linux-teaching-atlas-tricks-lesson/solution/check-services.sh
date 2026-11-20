cat > /home/labuser/work/scripts/check-services.sh <<'EOF'
#!/bin/bash
set -euo pipefail
down=0
while read -r name status; do
  [ -z "$name" ] && continue
  if [ "$status" != running ]; then
    echo "ALERT: $name is $status"
    down=$((down + 1))
  fi
done < "$1"
exit $down
EOF
chmod +x /home/labuser/work/scripts/check-services.sh
