cd /home/labuser/work/day-65
rm -rf roles/webapp
ansible-galaxy role init --offline roles/webapp >/dev/null 2>&1
cat > roles/webapp/defaults/main.yml <<'EOF'
webapp_port: 8080
webapp_env: dev
webapp_conf: /home/labuser/work/day-65/out/app.conf
EOF
cat > roles/webapp/templates/app.conf.j2 <<'EOF'
port={{ webapp_port }}
env={{ webapp_env }}
EOF
cat > roles/webapp/tasks/main.yml <<'EOF'
- name: Config directory exists
  ansible.builtin.file:
    path: "{{ webapp_conf | dirname }}"
    state: directory
- name: Config is rendered
  ansible.builtin.template:
    src: app.conf.j2
    dest: "{{ webapp_conf }}"
EOF
cat > site.yml <<'EOF'
- hosts: app
  gather_facts: false
  roles:
    - webapp
EOF
