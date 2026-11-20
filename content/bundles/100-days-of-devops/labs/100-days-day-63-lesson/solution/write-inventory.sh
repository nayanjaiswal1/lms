cd /home/labuser/work/day-63
cat > inventory.ini <<'EOF'
[web]
web1 ansible_connection=local
web2 ansible_connection=local http_port=8081

[db]
db1 ansible_connection=local

[app:children]
web
db

[all:vars]
env=lab
EOF
