cd /home/labuser/work/day-65
cat > secure.yml <<'EOF'
- hosts: app
  gather_facts: false
  vars_files:
    - secrets.yml
  tasks:
    - name: Output directory exists
      ansible.builtin.file:
        path: /home/labuser/work/day-65/out
        state: directory
    - name: Database credentials file
      ansible.builtin.copy:
        content: "DB_PASSWORD={{ db_password }}\n"
        dest: /home/labuser/work/day-65/out/db.env
        mode: "0600"
      no_log: true
EOF