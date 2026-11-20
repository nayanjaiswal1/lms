r=/home/labuser/work/blog
[ ! -d $r/.git/rebase-merge ] &&
[ "$(git -C $r rev-list --count main..feature/profile)" = 2 ] &&
[ "$(git -C $r show --name-only --format= feature/profile)" = avatar.md ] &&
git -C $r show feature/profile~1:profile.md | grep -qx '# Profile' &&
git -C $r show feature/profile~1:profile.md | grep -qx 'bio: hello'
