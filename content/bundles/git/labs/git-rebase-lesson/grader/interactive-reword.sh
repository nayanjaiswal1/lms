r=/home/labuser/work/blog
[ ! -d $r/.git/rebase-merge ] &&
[ "$(git -C $r log --reverse --format=%s main..feature/profile)" = "$(printf 'Add profile page\nAdd profile avatar')" ]
