cat > /home/labuser/work/day-92/audit-perms.sh <<'EOT'
#!/bin/bash
# usage: audit-perms.sh DIR : print risky permissions found under DIR
d=${1:?usage: audit-perms.sh DIR}
cd "$d" || exit 1
{
  find . -type f -perm -0002 -printf 'WORLD-WRITABLE %P\n'
  find . -type f -perm -4000 -printf 'SETUID %P\n'
  find . -type d -perm -0002 ! -perm -1000 -printf 'WORLD-WRITABLE-DIR %P\n'
} | LC_ALL=C sort
EOT
chmod 755 /home/labuser/work/day-92/audit-perms.sh
