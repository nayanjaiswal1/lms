cd /home/labuser/work/day-65
cat > roles/webapp/vars/main.yml <<'EOF'
webapp_env: prod
EOF
cat > site.yml <<'EOF'
- hosts: app
  gather_facts: false
  roles:
    - role: webapp
      webapp_port: 9090
EOF
