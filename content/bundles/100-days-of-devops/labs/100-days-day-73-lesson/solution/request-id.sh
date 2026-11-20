cat > /home/labuser/work/day-73/request-id.sh <<'SH'
#!/bin/bash
# prints the incoming REQUEST_ID if it is 16 lowercase hex characters, otherwise a fresh one
if [[ "${REQUEST_ID:-}" =~ ^[0-9a-f]{16}$ ]]; then
  printf '%s\n' "$REQUEST_ID"
else
  od -An -N8 -tx1 /dev/urandom | tr -d ' \n'; echo
fi
SH
chmod +x /home/labuser/work/day-73/request-id.sh
