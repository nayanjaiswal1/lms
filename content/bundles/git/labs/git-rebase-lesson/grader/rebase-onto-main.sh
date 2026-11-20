r=/home/labuser/work/blog
git -C $r merge-base --is-ancestor main feature/comments &&
[ "$(git -C $r rev-list --count main..feature/comments)" = 2 ] &&
[ "$(git -C $r rev-list --merges --count main..feature/comments)" = 0 ] &&
[ "$(git -C $r log feature/comments -1 --format=%s)" = "Add comment form" ] &&
[ ! -d $r/.git/rebase-merge ]
