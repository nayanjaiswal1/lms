cd /home/labuser/work/day-61
cat > whoholds.sh <<'EOF'
#!/bin/bash
jq -r '.ID + " " + .Operation' /home/labuser/work/day-61/lockdemo/states/.lock.tfstate.lock.info
EOF
