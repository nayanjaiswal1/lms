cd /home/labuser/work/day-64
cat > preview.sh <<'EOF'
#!/bin/bash
cd /home/labuser/work/day-64 && ansible-playbook -i inventory.ini site.yml --check --diff
EOF
