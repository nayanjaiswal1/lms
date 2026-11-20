cd /home/labuser/work/day-64
cat > site.yml <<'EOF'
- hosts: app
  gather_facts: false
  vars:
    app_port: 8080
    base: /home/labuser/work/day-64/out
  tasks:
    - name: App directory exists
      ansible.builtin.file:
        path: "{{ base }}/app"
        state: directory
    - name: Port is set
      ansible.builtin.lineinfile:
        path: "{{ base }}/app/app.conf"
        regexp: '^port='
        line: "port={{ app_port }}"
        create: true
      notify: restart app
    - name: Mode is set
      ansible.builtin.lineinfile:
        path: "{{ base }}/app/app.conf"
        regexp: '^mode='
        line: "mode=prod"
        create: true
      notify: restart app
    - name: Read the OS name
      ansible.builtin.command: uname -s
      register: result
      changed_when: false
    - name: Record the OS name
      ansible.builtin.copy:
        content: "{{ result.stdout }}"
        dest: "{{ base }}/os.txt"
  handlers:
    - name: restart app
      ansible.builtin.shell: echo restarted >> {{ base }}/restart.log
EOF