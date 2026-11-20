s=/home/labuser/work/scripts/greet.sh
[ -x $s ] && head -1 $s | grep -q '^#!.*bash' && head -5 $s | grep -q 'set -euo pipefail' &&
[ "$($s Rhea)" = "Hello, Rhea! Welcome to Atlas." ] &&
[ -z "$($s 2>/dev/null)" ] && $s 2>&1 >/dev/null | grep -q Usage || exit 1
$s >/dev/null 2>&1; [ $? -eq 1 ]
