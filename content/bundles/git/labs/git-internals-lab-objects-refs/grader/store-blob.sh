r=/home/labuser/work/vault
h=$(printf 'hello objects\n' | git -C $r hash-object --stdin)
git -C $r cat-file -e "$h" 2>/dev/null &&
[ "$(git -C $r cat-file -t "$h")" = blob ]
