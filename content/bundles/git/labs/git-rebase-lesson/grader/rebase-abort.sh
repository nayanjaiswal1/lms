r=/home/labuser/work/blog
[ ! -d $r/.git/rebase-merge ] &&
[ "$(git -C $r rev-parse --abbrev-ref HEAD)" = feature/title ] &&
! git -C $r merge-base --is-ancestor main feature/title &&
[ -z "$(git -C $r status --porcelain)" ]
