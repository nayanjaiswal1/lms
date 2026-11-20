r=/home/labuser/work/blog
[ -d $r/.git/rebase-merge ] &&
git -C $r ls-files -u | grep -q index.md
