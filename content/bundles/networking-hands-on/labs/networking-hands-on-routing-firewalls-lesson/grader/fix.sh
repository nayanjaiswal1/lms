f=/home/labuser/work/rules.v4
r=$(grep -E -- '--dport 3306' $f | grep ACCEPT)
[ -n "$r" ] && ! echo "$r" | grep -vq -- '-s 10.0.0.0/24' || exit 1
grep -q -- '--dport 443 -j ACCEPT' $f && grep -q -- '--dport 22 -s 10.0.0.0/24 -j ACCEPT' $f && grep -q 'ESTABLISHED,RELATED -j ACCEPT' $f
