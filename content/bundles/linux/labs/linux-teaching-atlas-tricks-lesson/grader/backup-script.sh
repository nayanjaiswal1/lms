s=/home/labuser/work/scripts/backup.sh
[ -x $s ] || exit 1
rm -rf /tmp/vb-src /tmp/vb-dest && mkdir -p /tmp/vb-src && echo beans > /tmp/vb-src/a.txt
$s /tmp/vb-src /tmp/vb-dest >/dev/null 2>&1 || exit 1
f=/tmp/vb-dest/vb-src-$(date +%Y%m%d).tar.gz
[ -f $f ] && tar -tzf $f | grep -q 'a.txt' || exit 1
$s /tmp/no-such-dir /tmp/vb-dest >/dev/null 2>&1; rc=$?
rm -rf /tmp/vb-src /tmp/vb-dest
[ $rc -eq 2 ]
