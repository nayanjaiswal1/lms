cd /home/labuser/work/day-96
cat > rollback.sh <<'EOF2'
#!/bin/bash
here=$(dirname "$(readlink -f "$0")"); root=${1:-./app}
cur=$(basename "$(readlink "$root/current")") || exit 1
target=; seen=0
while read -r r; do
  [ "$r" = "$cur" ] && { seen=1; continue; }
  [ "$seen" = 1 ] && "$here/health.sh" "$root/releases/$r" && { target=$r; break; }
done < <(ls "$root/releases" | sort -V -r)
[ -n "$target" ] || { echo "no healthy older release to roll back to" >&2; exit 1; }
ln -sfn "releases/$target" "$root/current.tmp" && mv -T "$root/current.tmp" "$root/current"
echo "rolled back $cur -> $target"
EOF2
chmod +x rollback.sh
