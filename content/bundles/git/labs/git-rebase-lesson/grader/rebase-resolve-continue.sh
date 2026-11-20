r=/home/labuser/work/blog
[ ! -d $r/.git/rebase-merge ] &&
git -C $r merge-base --is-ancestor main feature/title &&
[ "$(git -C $r rev-list --count main..feature/title)" = 1 ] &&
[ "$(git -C $r log feature/title -1 --format=%s)" = "Rename blog title" ] &&
[ "$(git -C $r show feature/title:index.md | head -1)" = "# The Dev Blog" ] &&
[ -z "$(git -C $r grep -nE '^(<<<<<<<|=======|>>>>>>>)' feature/title)" ]
